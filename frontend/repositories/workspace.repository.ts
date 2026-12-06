import client from "@/lib/api"
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"
import axios from "axios"
import { Workspace, WorkspaceDetails, WorkspaceProvisioning } from "@/types/workspace"
import type { ApiError } from "@/types/api"

const BASE_URL = "http://localhost:8082"

export type { Workspace }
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

export const useFetchWorkspaces = function () {
  const fetchWorkspaces = async function () {
    try {
      const response = await client.get<Workspace[]>(BASE_URL + "/workspaces")
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useQuery({
    queryKey: ["fetchWorkspaces"],
    queryFn: fetchWorkspaces,
    retry: retryUnlessApiError,
  })
}

export const useFetchUserWorkspaces = function (userId: string | null) {
  const fetchUserWorkspaces = async function () {
    if (!userId) throw new Error("User ID is required")
    try {
      const response = await client.get<Workspace[]>(BASE_URL + "/workspaces/user", {
        params: { user_id: userId },
      })
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useQuery({
    queryKey: ["fetchUserWorkspaces", userId],
    queryFn: fetchUserWorkspaces,
    enabled: !!userId,
    retry: retryUnlessApiError,
  })
}

export const useCreateWorkspace = function () {
  const createWorkspace = async function (data: FormData) {
    try {
      const response = await client.post<WorkspaceProvisioning & { status_url: string }>(BASE_URL + "/workspaces", data, {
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
    mutationFn: createWorkspace,
    retry: false,
  })
}

function provisioningStatusUnavailable(error: unknown) {
  const status = axios.isAxiosError(error) ? error.response?.status : undefined
  return status !== undefined && status >= 400 && status < 500 && status !== 408 && status !== 429
}

export function useWorkspaceProvisioning(workspaceID: string | null) {
  const query = useQuery({
    queryKey: ["workspaceProvisioning", workspaceID],
    enabled: Boolean(workspaceID),
    queryFn: async ({ signal }) => {
      const response = await client.get<WorkspaceProvisioning>(
        BASE_URL + "/workspaces/" + encodeURIComponent(workspaceID ?? "") + "/provisioning",
        { signal },
      )
      return response.data
    },
    retry: false,
    refetchInterval: ({ state }) => {
      if (provisioningStatusUnavailable(state.error)) return false
      return !state.data || state.data.provisioning_status === "pending" ? 2000 : false
    },
  })
  return { ...query, statusUnavailable: provisioningStatusUnavailable(query.error) }
}

export const useFetchWorkspaceDetails = function (workspaceId: string | null) {
  const fetchWorkspaceDetails = async function () {
    if (!workspaceId) throw new Error("Workspace ID is required")
    try {
      const response = await client.get<WorkspaceDetails>(BASE_URL + "/workspaces/" + workspaceId + "/details")
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useQuery({
    queryKey: ["fetchWorkspaceDetails", workspaceId],
    queryFn: fetchWorkspaceDetails,
    enabled: !!workspaceId,
    retry: retryUnlessApiError,
  })
}

export const useJoinWorkspace = function () {
  const queryClient = useQueryClient()

  const joinWorkspace = async function (workspaceId: string) {
    try {
      const response = await client.post(BASE_URL + "/workspaces/join/" + workspaceId)
      return response.data
    } catch (err) {
      throwApiError(err)
    }
  }

  return useMutation({
    mutationFn: joinWorkspace,
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ["fetchUserWorkspaces"] })
    },
  })
}

export function useUpdateWorkspaceSettings(workspaceId: string) {
  const queryClient = useQueryClient()

  return useMutation({
    mutationFn: async (data: FormData) => {
      try {
        const response = await client.patch<{ workspace: Workspace; banner_ref: string }>(
          BASE_URL + "/workspaces/" + encodeURIComponent(workspaceId) + "/settings",
          data,
          { headers: { "Content-Type": "multipart/form-data" } },
        )
        return response.data
      } catch (err) {
        throwApiError(err)
      }
    },
    onSuccess: async ({ workspace, banner_ref }) => {
      const memberListKey = ["fetchUserWorkspaces", workspace.owner_id]
      const detailsKey = ["fetchWorkspaceDetails", workspace.id]
      await Promise.all([
        queryClient.cancelQueries({ queryKey: memberListKey }),
        queryClient.cancelQueries({ queryKey: detailsKey }),
      ])
      queryClient.setQueryData<Workspace[]>(memberListKey, (current) =>
        current?.map((item) => item.id === workspace.id ? workspace : item),
      )
      queryClient.setQueryData<WorkspaceDetails>(detailsKey, { id: workspace.id, banner_ref })
      if (!banner_ref && workspace.metadata.banner_id) {
        void queryClient.invalidateQueries({ queryKey: detailsKey })
      }
      void queryClient.invalidateQueries({ queryKey: memberListKey })
      void queryClient.invalidateQueries({ queryKey: ["fetchWorkspaces"] })
    },
  })
}
