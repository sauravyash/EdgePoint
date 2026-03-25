const base = process.env.EDGEPOINT_INTERNAL_API_URL || "http://localhost:8080";
const key = process.env.EDGEPOINT_API_KEY || "";

export async function apiGet(path: string) {
  const r = await fetch(`${base}${path}`, {
    headers: { Authorization: `Bearer ${key}` },
    cache: "no-store",
  });
  if (!r.ok) throw new Error(`${path} ${r.status}`);
  return r.json();
}
