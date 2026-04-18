import client from "@/lib/api"
import { useQuery } from "@tanstack/react-query"
import axios from "axios"
import { Category } from "@/types/chat"
import type { ApiError } from "@/types/api"

const BASE_URL = "http://localhost:8080"

export type { Category }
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

