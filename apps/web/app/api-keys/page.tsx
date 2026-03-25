import { apiGet } from "../../lib/api";

export default async function ApiKeysPage() {
  let rows: unknown[] = [];
  try {
    rows = (await apiGet("/v1/api-keys")) as unknown[];
  } catch {
    rows = [];
  }
  return (
    <main>
      <h1 className="text-xl font-semibold">API keys</h1>
      <p className="mt-2 text-sm text-slate-500">Plaintext keys are only shown once at creation.</p>
      <ul className="mt-4 space-y-2 text-sm">
        {(rows as { id?: string; name?: string; key_prefix?: string }[]).map((k) => (
          <li key={k.id} className="text-slate-300">
            {k.name} <span className="text-slate-500">({k.key_prefix}…)</span>
          </li>
        ))}
      </ul>
    </main>
  );
}
