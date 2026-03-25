import Link from "next/link";
import { apiGet } from "../../../lib/api";

type RunResp = {
  run?: { id?: string; status?: string; job_type?: string; created_at?: string };
  targets?: { id?: string; region_id?: string; status?: string }[];
};

export default async function RunDetailPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  let data: RunResp = {};
  let events: unknown[] = [];
  let logs: unknown[] = [];
  let arts: unknown[] = [];
  try {
    data = (await apiGet(`/v1/runs/${id}`)) as RunResp;
    events = (await apiGet(`/v1/runs/${id}/events`)) as unknown[];
    logs = (await apiGet(`/v1/runs/${id}/logs?limit=500`)) as unknown[];
    arts = (await apiGet(`/v1/runs/${id}/artifacts`)) as unknown[];
  } catch {
    /* ignore */
  }
  const run = data.run;
  return (
    <main>
      <Link href="/runs" className="text-sm text-cyan-400 hover:underline">
        ← Runs
      </Link>
      <h1 className="mt-4 text-xl font-semibold">Run {id.slice(0, 8)}…</h1>
      <dl className="mt-4 grid gap-2 text-sm text-slate-300">
        <dt className="text-slate-500">Status</dt>
        <dd>{run?.status}</dd>
        <dt className="text-slate-500">Job</dt>
        <dd>{run?.job_type}</dd>
      </dl>
      <h2 className="mt-8 text-lg font-medium">Targets</h2>
      <ul className="mt-2 text-sm text-slate-400">
        {(data.targets || []).map((t) => (
          <li key={t.id}>
            {t.region_id} — {t.status}
          </li>
        ))}
      </ul>
      <h2 className="mt-8 text-lg font-medium">Events</h2>
      <pre className="mt-2 max-h-48 overflow-auto rounded bg-slate-900 p-3 text-xs">
        {JSON.stringify(events, null, 2)}
      </pre>
      <h2 className="mt-8 text-lg font-medium">Logs</h2>
      <pre className="mt-2 max-h-64 overflow-auto rounded bg-slate-900 p-3 text-xs">
        {JSON.stringify(logs, null, 2)}
      </pre>
      <h2 className="mt-8 text-lg font-medium">Artifacts</h2>
      <pre className="mt-2 max-h-48 overflow-auto rounded bg-slate-900 p-3 text-xs">
        {JSON.stringify(arts, null, 2)}
      </pre>
    </main>
  );
}
