"use client";

import {
  createContext,
  useContext,
  useState,
  useEffect,
  useCallback,
  type ReactNode,
} from "react";

interface AuthContextValue {
  token: string | null;
  userId: string | null;
  isAuthenticated: boolean;
  setToken: (token: string, userId?: string) => void;
  logout: () => void;
}

export const AUTH_TOKEN_KEY = "auth_token";
export const AUTH_USER_ID_KEY = "auth_user_id";

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({ children }: { children: ReactNode }) {
  const [token, setTokenState] = useState<string | null>(null);
  const [userId, setUserIdState] = useState<string | null>(null);

  useEffect(() => {
    const storedToken = localStorage.getItem(AUTH_TOKEN_KEY);
    const storedUserId = localStorage.getItem(AUTH_USER_ID_KEY);
    if (storedToken) {
      setTokenState(storedToken);
    }
    if (storedUserId) {
      setUserIdState(storedUserId);
    }
  }, []);

  const setToken = useCallback((newToken: string, newUserId?: string) => {
    localStorage.setItem(AUTH_TOKEN_KEY, newToken);
    setTokenState(newToken);
    if (newUserId) {
      localStorage.setItem(AUTH_USER_ID_KEY, newUserId);
      setUserIdState(newUserId);
    }
  }, []);

  const logout = useCallback(() => {
    localStorage.removeItem(AUTH_TOKEN_KEY);
    localStorage.removeItem(AUTH_USER_ID_KEY);
    setTokenState(null);
    setUserIdState(null);
  }, []);

  return (
    <AuthContext.Provider
      value={{
        token,
        userId,
        isAuthenticated: token !== null,
        setToken,
        logout,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth(): AuthContextValue {
  const ctx = useContext(AuthContext);
  if (!ctx) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return ctx;
}
