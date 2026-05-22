"use client";

import { createContext, useContext } from "react";
import type { MeResponse } from "@/types";

interface AuthContextType {
  user: MeResponse | null;
  isLoading: boolean;
  logout: () => void;
}

export const AuthContext = createContext<AuthContextType>({
  user: null,
  isLoading: true,
  logout: () => {},
});

export function useAuth() {
  return useContext(AuthContext);
}
