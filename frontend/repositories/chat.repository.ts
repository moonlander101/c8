import client from "@/lib/api"
import { infiniteQueryOptions, useInfiniteQuery, useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import axios from "axios"
import type { Category, Message, Channel, ChannelType, ReactionId, ReactionUsersResponse } from "@/types/chat"
import type { ApiError } from "@/types/api"

const BASE_URL = "http://localhost:8080"

const MEDIA_URL_STALE_TIME = 4 * 60 * 1000

export type { ApiError }

function throwApiError(err: unknown): never {
  if (axios.isAxiosError(err) && err.response?.data) {
    throw err.response.data as ApiError
  }
  throw err
}

const retryUnlessApiError = (failureCount: number, error: unknown) => {
  if (typeof error === "object" && error !== null && "code" in error) return false
  return failureCount < 3
}

interface CreateCategoryInput {
  serverId: string
  name: string
  icon: string
}

export const useCreateCategory = function () {
  const queryClient = useQueryClient()

  const createCategory = async function (input: CreateCategoryInput): Promise<Category> {
    try {
      const response = await client.post<Category>(BASE_URL + "/categories", {
        server_id: input.serverId,
        name: input.name,
        icon: input.icon,
      })
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useMutation({
    mutationFn: createCategory,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["fetchCategories"] })
    },
  })
}

interface CreateChannelInput {
  serverId: string
  categoryId: string
  name: string
  type: ChannelType
}

export const useCreateChannel = function () {
  const queryClient = useQueryClient()

  const createChannel = async function (input: CreateChannelInput): Promise<Channel> {
    try {
      const response = await client.post<Channel>(BASE_URL + "/channels", {
        server_id: input.serverId,
        category_id: input.categoryId,
        name: input.name,
        type: input.type,
      })
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useMutation({
    mutationFn: createChannel,
    onSuccess: (_channel, input) => {
      queryClient.invalidateQueries({ queryKey: ["fetchCategories", input.serverId] })
    },
  })
}

export const useFetchCategories = function (serverId: string | null) {
  const fetchCategories = async function () {
    if (!serverId) throw new Error("Server ID is required")
    try {
      const response = await client.get<Category[]>(BASE_URL + "/categories", {
        params: { server_id: serverId },
      })
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useQuery({
    queryKey: ["fetchCategories", serverId],
    queryFn: fetchCategories,
    enabled: !!serverId,
    retry: retryUnlessApiError,
  })
}

export type CachedMessage = Message & {
  source?: "websocket"
}

export interface MessagesResponse {
  messages: CachedMessage[]
  total_count: number
  page: number
}

export const messageQueryKeys = {
  all: ["fetchMessages"] as const,
  list: (
    serverId: string | null,
    categoryId: string | null,
    channelId: string | null,
    page: number,
    count: number,
  ) => ["fetchMessages", serverId, categoryId, channelId, page, count] as const,
}

export const reactionQueryKeys = {
  all: ["messageReactions"] as const,
  detail: (messageId: string, reactionId: ReactionId) =>
    ["messageReactions", messageId, reactionId] as const,
}

async function fetchReactionUsers(
  messageId: string,
  reactionId: ReactionId,
  cursor: string | null,
): Promise<ReactionUsersResponse> {
  try {
    const response = await client.get<ReactionUsersResponse>(
      `${BASE_URL}/messages/${encodeURIComponent(messageId)}/reactions/${encodeURIComponent(reactionId)}`,
      {
        params: {
          limit: 20,
          ...(cursor ? { cursor } : {}),
        },
      },
    )
    return response.data
  } catch (err) {
    throwApiError(err)
  }
}

export function reactionUsersQueryOptions(messageId: string, reactionId: ReactionId) {
  return infiniteQueryOptions({
    queryKey: reactionQueryKeys.detail(messageId, reactionId),
    queryFn: ({ pageParam }) => fetchReactionUsers(messageId, reactionId, pageParam),
    initialPageParam: null as string | null,
    getNextPageParam: (lastPage) => lastPage.next_cursor ?? undefined,
    staleTime: 15_000,
  })
}

export function useReactionUsers(messageId: string, reactionId: ReactionId, enabled: boolean) {
  return useInfiniteQuery({
    ...reactionUsersQueryOptions(messageId, reactionId),
    enabled,
  })
}

export const useFetchMessages = function (
  serverId: string | null,
  categoryId: string | null,
  channelId: string | null,
  page: number = 1,
  count: number = 50,
) {
  const fetchMessages = async function (): Promise<MessagesResponse> {
    if (!serverId || !categoryId || !channelId) throw new Error("server_id, category_id, and channel_id are required")
    try {
      const response = await client.get<MessagesResponse>(BASE_URL + "/messages", {
        params: {
          server_id: serverId,
          category_id: categoryId,
          channel_id: channelId,
          page,
          count,
        },
      })
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useQuery({
    queryKey: messageQueryKeys.list(serverId, categoryId, channelId, page, count),
    queryFn: fetchMessages,
    enabled: !!serverId && !!categoryId && !!channelId,
    retry: retryUnlessApiError,
  })
}

export const useMediaUrl = function (mediaId: string | null) {
  const fetchMediaUrl = async function (mediaId: string): Promise<string> {
    try {
      const response = await client.get<{ url: string }>(`${BASE_URL}/media/${mediaId}`)
      return response.data.url
    } catch (err) {
      throwApiError(err)
    }
  }

  return useQuery({
    queryKey: ["mediaUrl", mediaId],
    queryFn: () => fetchMediaUrl(mediaId as string),
    enabled: !!mediaId,
    staleTime: MEDIA_URL_STALE_TIME,
    retry: retryUnlessApiError,
  })
}

interface UploadMediaInput {
  file: File
  serverId: string
  channelId: string
}

interface UploadMediaResponse {
  media_id: string
}

export const useUploadMedia = function () {
  const uploadMedia = async function (input: UploadMediaInput): Promise<UploadMediaResponse> {
    const formData = new FormData()
    formData.append("file", input.file)
    formData.append("server_id", input.serverId)
    formData.append("channel_id", input.channelId)

    try {
      const response = await client.post<UploadMediaResponse>(BASE_URL + "/media", formData, {
        headers: {
          "Content-Type": "multipart/form-data",
        },
      })
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useMutation({
    mutationFn: uploadMedia,
  })
}
