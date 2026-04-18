import { AUTH_TOKEN_KEY } from "@/hooks/use-auth";
import axios from "axios";

const client = axios.create({
    headers: {
        "Content-Type": "application/json",
    },
    withCredentials: true,
});

client.interceptors.request.use((config) => {
    if (typeof window !== "undefined") {
        const token = localStorage.getItem(AUTH_TOKEN_KEY);
        if (token) {
            config.headers.Authorization = `Bearer ${token}`;
        }
    }
    return config;
});

client.interceptors.response.use(
    (response) => response,
    (error) => {
        if (error.response) {
            const { status, data } = error.response;

            if (status === 401 && typeof window !== "undefined") {
                if (data.code === "TOKEN_EXPIRED") {
                    localStorage.removeItem(AUTH_TOKEN_KEY);
                    window.location.href = "/login?reason=session_expired";
                } else if (data.code === "MISSING_AUTHORIZATION" || data.code === "INVALID_TOKEN" || data.code === "UNEXPECTED_SIGNING_METHOD" || data.code === "INVALID_CLAIMS" || data.code === "AUTH_FAILED") {
                    localStorage.removeItem(AUTH_TOKEN_KEY);
                    window.location.href = "/login?reason=unauthorized";
                }
            }
        }
        return Promise.reject(error);
    }
);

export default client;