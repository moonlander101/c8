import client from "@/lib/api" 
import { dataTagErrorSymbol, useQuery, useQueryClient } from "@tanstack/react-query"

type Workspace = {
    id: string;
    name: string;
}

export const useFetchWorkspaces = function () {
    const BASE_URL = "http://localhost:8082"

    const fetchWorkspaces = async function () {
        return client.get<Workspace>(BASE_URL + "/workspaces");
    }

    return useQuery({
        queryKey : ["fetchWorkspaces"],
        queryFn : fetchWorkspaces
    })
}