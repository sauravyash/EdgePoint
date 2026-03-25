import type { Metadata } from "next";
import "./globals.css";

export const metadata: Metadata = {
  title: "EdgePoint",
  description: "Edge validation control plane",
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body className="min-h-screen p-6">
        <nav className="mb-8 flex gap-4 text-sm text-slate-400">
          <a href="/runs" className="hover:text-white">
            Runs
          </a>
          <a href="/api-keys" className="hover:text-white">
            API keys
          </a>
          <a href="/providers" className="hover:text-white">
            Providers
          </a>
        </nav>
        {children}
      </body>
    </html>
  );
}
