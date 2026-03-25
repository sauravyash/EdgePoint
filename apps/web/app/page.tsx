import Link from "next/link";

export default function Page() {
  return (
    <main>
      <h1 className="text-2xl font-semibold text-white">EdgePoint</h1>
      <p className="mt-2 max-w-xl text-slate-400">
        API-first control plane for ephemeral regional validation. Configure{" "}
        <code className="text-slate-300">EDGEPOINT_API_KEY</code> for the web app.
      </p>
      <ul className="mt-6 list-disc space-y-2 pl-6 text-slate-300">
        <li>
          <Link href="/runs" className="text-cyan-400 hover:underline">
            View runs
          </Link>
        </li>
        <li>
          <Link href="/api-keys" className="text-cyan-400 hover:underline">
            API keys
          </Link>
        </li>
        <li>
          <Link href="/providers" className="text-cyan-400 hover:underline">
            Providers &amp; regions
          </Link>
        </li>
      </ul>
    </main>
  );
}
