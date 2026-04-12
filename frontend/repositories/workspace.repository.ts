import client from "@/lib/api" 
import { useMutation, useQuery } from "@tanstack/react-query"
import { Workspace } from "@/types/workspace"

const BASE_URL = "http://localhost:8082"

export type { Workspace }

export const useFetchWorkspaces = function () {
    const fetchWorkspaces = async function () {
        const response = await client.get<Workspace[]>(BASE_URL + "/workspaces");
        return response.data;
    }

    return useQuery({
        queryKey : ["fetchWorkspaces"],
        queryFn : fetchWorkspaces
    })
}

export const useFetchUserWorkspaces = function (userId: string | null) {
    const fetchUserWorkspaces = async function () {
        if (!userId) throw new Error("User ID is required");
        const response = await client.get<Workspace[]>(BASE_URL + "/workspaces/user", {
            params: { user_id: userId }
        });
        return response.data;
    }

    return useQuery({
        queryKey : ["fetchUserWorkspaces", userId],
        queryFn : fetchUserWorkspaces,
        enabled: !!userId,
    })
}

export const useCreateWorkspace = function () {
    const createWorkspace = async function (data: FormData) {
        const response = await client.post(BASE_URL + "/workspaces", data, {
            headers: {
                "Content-Type": "multipart/form-data",
            },
        });
        return response.data;
    };

    return useMutation({
        mutationFn: createWorkspace,
    });
}