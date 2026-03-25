import { apiGet } from "../../lib/api";

export default async function ProvidersPage() {
  let providers: unknown[] = [];
  let regions: unknown[] = [];
  try {
    providers = (await apiGet("/v1/providers")) as unknown[];
    regions = (await apiGet("/v1/regions")) as unknown[];
  } catch {
    /* ignore */
  }
  return (
    <main>
      <h1 className="text-xl font-semibold">Providers &amp; regions</h1>
      <h2 className="mt-6 text-sm font-medium text-slate-400">Providers</h2>
      <pre className="mt-2 rounded bg-slate-900 p-3 text-xs">{JSON.stringify(providers, null, 2)}</pre>
      <h2 className="mt-6 text-sm font-medium text-slate-400">Regions</h2>
      <pre className="mt-2 rounded bg-slate-900 p-3 text-xs">{JSON.stringify(regions, null, 2)}</pre>
    </main>
  );
}
