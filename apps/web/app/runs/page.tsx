import Link from "next/link";
import { apiGet } from "../../lib/api";

export default async function RunsPage() {
  let rows: unknown[] = [];
  try {
    rows = (await apiGet("/v1/runs?limit=50")) as unknown[];
  } catch {
    rows = [];
  }
  return (
    <main>
      <h1 className="text-xl font-semibold">Runs</h1>
      <ul className="mt-4 space-y-2">
        {(rows as { id?: string; status?: string }[]).map((r) => (
          <li key={r.id}>
            <Link href={`/runs/${r.id}`} className="text-cyan-400 hover:underline">
              {r.id?.slice(0, 8)}…
            </Link>{" "}
            <span className="text-slate-500">{r.status}</span>
          </li>
        ))}
      </ul>
    </main>
  );
}
