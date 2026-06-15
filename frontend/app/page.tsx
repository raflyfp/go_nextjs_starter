"use client";

import Image from "next/image";
import { useEffect, useState } from "react";
import { pingBackend } from "@/services/api";

export default function Home() {
  const [connected, setConnected] = useState<boolean | null>(null);

  useEffect(() => {
    pingBackend()
      .then(() => setConnected(true))
      .catch(() => setConnected(false));
  }, []);

  return (
    <div className="flex flex-col flex-1 items-center justify-center bg-zinc-50 font-sans dark:bg-black">
      <main className="flex flex-1 w-full max-w-3xl flex-col items-center justify-between py-32 px-16 bg-white dark:bg-black sm:items-start">

        {/* Logo */}
        <div className="flex items-center gap-4">
          <Image
            className="dark:invert"
            src="/next.svg"
            alt="Next.js logo"
            width={100}
            height={20}
            priority
          />

          <span className="text-zinc-400 text-xl font-light">+</span>

          <Image
            src="/go.svg"
            alt="Go logo"
            width={80}
            height={32}
            priority
          />
        </div>

        {/* Hero */}
        <div className="flex flex-col items-center gap-6 text-center sm:items-start sm:text-left">
          <div>
            <span className="rounded-full border border-zinc-200 px-3 py-1 text-sm text-zinc-500 dark:border-zinc-700 dark:text-zinc-400">
              Golang + Next.js Starter
            </span>
          </div>

          <h1 className="max-w-xl text-3xl font-semibold leading-10 tracking-tight text-black dark:text-zinc-50">
            Build modern fullstack applications with Pure Go and Next.js.
          </h1>

          <p className="max-w-md text-lg leading-8 text-zinc-600 dark:text-zinc-400">
            Starter pack untuk project pribadi maupun portfolio dengan
            Pure Go (<code>net/http</code>) dan Next.js App Router.
          </p>

          {/* Backend Status */}
          <div className="flex items-center gap-2 rounded-full border border-zinc-200 px-4 py-2 dark:border-zinc-700">
            <span
              className={`h-2.5 w-2.5 rounded-full ${
                connected === null
                  ? "bg-yellow-500"
                  : connected
                  ? "bg-green-500"
                  : "bg-red-500"
              }`}
            />

            <span className="text-sm text-zinc-700 dark:text-zinc-300">
              Backend Status:{" "}
              {connected === null
                ? "Checking..."
                : connected
                ? "Connected"
                : "Disconnected"}
            </span>
          </div>
        </div>

        {/* Buttons */}
        <div className="flex flex-col gap-4 text-base font-medium sm:flex-row">
          <a
            className="flex h-12 w-full items-center justify-center rounded-full bg-foreground px-5 text-background transition-colors hover:bg-[#383838] dark:hover:bg-[#ccc] md:w-[170px]"
            href="/dashboard"
          >
            Get Started
          </a>

          <a
            className="flex h-12 w-full items-center justify-center rounded-full border border-solid border-black/[.08] px-5 transition-colors hover:border-transparent hover:bg-black/[.04] dark:border-white/[.145] dark:hover:bg-[#1a1a1a] md:w-[170px]"
            href="https://github.com/USERNAME/golang-nextjs-starter"
            target="_blank"
            rel="noopener noreferrer"
          >
            View GitHub
          </a>
        </div>

        {/* Features */}
        <div className="grid w-full gap-4 sm:grid-cols-2">
          {[
            "Pure Go net/http",
            "Next.js App Router",
            "JWT Authentication",
            "PostgreSQL Ready",
          ].map((feature) => (
            <div
              key={feature}
              className="rounded-2xl border border-zinc-200 p-4 dark:border-zinc-800"
            >
              <h3 className="font-medium text-black dark:text-zinc-50">
                {feature}
              </h3>

              <p className="mt-2 text-sm text-zinc-600 dark:text-zinc-400">
                Included in this starter pack.
              </p>
            </div>
          ))}
        </div>
      </main>
    </div>
  );
}