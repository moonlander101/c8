import client from "@/lib/api";
import { useMutation } from "@tanstack/react-query";

type LoginRequest = {
  username: string;
  password: string;
};

type LoginResponse = {
  user_id: string;
  access_token: string;
};

type TicketResponse = {
  ticket: string;
};

const BASE_URL = "http://localhost:8081";

export async function issueWebSocketTicket(signal?: AbortSignal) {
  const response = await client.post<TicketResponse>(
    BASE_URL + "/tickets/issue",
    undefined,
    { signal },
  );
  return response.data.ticket;
}

export const useLogin = function () {
  const login = async function (credentials: LoginRequest) {
    const response = await client.post<LoginResponse>(
      BASE_URL + "/login",
      credentials,
    );
    return response.data;
  };

  return useMutation({
    mutationFn: login,
  });
};
