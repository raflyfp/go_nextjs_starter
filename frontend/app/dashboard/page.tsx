"use client";

import { useEffect } from "react";
import { useRouter } from "next/navigation";
import { useAuthStore } from "@/stores/auth-store";

export default function DashboardPage() {
  const router = useRouter();

  const {
    user,
    isAuthenticated,
    loading,
    fetchMe,
    logout,
  } = useAuthStore();

  useEffect(() => {
    fetchMe();
  }, [fetchMe]);

  useEffect(() => {
    if (!loading && !isAuthenticated) {
      router.replace("/login");
    }
  }, [loading, isAuthenticated, router]);

  async function handleLogout() {
    await logout();

    router.replace("/login");
  }

  if (loading) {
    return (
      <main className="flex min-h-screen items-center justify-center">
        <p>Loading...</p>
      </main>
    );
  }

  if (!user) {
    return null;
  }

  return (
    <main className="min-h-screen bg-zinc-50 dark:bg-black p-6">
      <div className="mx-auto max-w-4xl">

        {/* Header */}
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-3xl font-bold">
              Dashboard
            </h1>

            <p className="mt-2 text-zinc-500">
              Selamat datang kembali 👋
            </p>
          </div>

          <button
            onClick={handleLogout}
            className="rounded-lg border px-4 py-2 transition hover:bg-zinc-100 dark:hover:bg-zinc-900"
          >
            Logout
          </button>
        </div>

        {/* Profile Card */}
        <div className="mt-8 rounded-2xl border bg-white p-6 shadow-sm dark:bg-zinc-900 dark:border-zinc-800">

          <h2 className="text-xl font-semibold">
            Halo, {user.Name} 👋
          </h2>

          <div className="mt-6 space-y-3">
            <div>
              <p className="text-sm text-zinc-500">
                Email
              </p>

              <p className="font-medium">
                {user.Email}
              </p>
            </div>

            <div>
              <p className="text-sm text-zinc-500">
                User ID
              </p>

              <p className="font-medium">
                {user.ID}
              </p>
            </div>
          </div>
        </div>

      </div>
    </main>
  );
}