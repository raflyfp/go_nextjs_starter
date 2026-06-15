import { create } from "zustand";
import { me, logout as logoutService } from "@/services/auth";

type User = {
  ID: number;
  Name: string;
  Email: string;
};

type AuthState = {
  user: User | null;
  isAuthenticated: boolean;
  loading: boolean;

  fetchMe: () => Promise<void>;
  logout: () => Promise<void>;
};

export const useAuthStore = create<AuthState>((set) => ({
  user: null,
  isAuthenticated: false,
  loading: true,

  fetchMe: async () => {
    try {
      const user = await me();

      set({
        user,
        isAuthenticated: true,
        loading: false,
      });
    } catch {
      set({
        user: null,
        isAuthenticated: false,
        loading: false,
      });
    }
  },

  logout: async () => {
    await logoutService();

    set({
      user: null,
      isAuthenticated: false,
    });
  },
}));