export async function getDeals() {
  const res = await fetch("https://deals.wayfarer.example/v1/featured", {
    headers: { accept: "application/json" },
    next: { revalidate: 300 },
    signal: AbortSignal.timeout(3000),
  });
  if (!res.ok) return [];
  return res.json();
}
