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

export const useLogin = function () {
  const BASE_URL = "http://localhost:8081";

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
