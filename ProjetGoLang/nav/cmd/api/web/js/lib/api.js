// Petit client HTTP partagé par tous les onglets.
export async function getJSON(url) {
  const res = await fetch(url);
  let data = null;
  try { data = await res.json(); } catch { /* corps vide ou non JSON */ }
  if (!res.ok) {
    throw new Error(data?.error ?? `Erreur HTTP ${res.status}`);
  }
  return data;
}

export async function postJSON(url, body) {
  const res = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  });
  let data = null;
  try { data = await res.json(); } catch { /* corps vide ou non JSON */ }
  if (!res.ok) {
    throw new Error(data?.error ?? `Erreur HTTP ${res.status}`);
  }
  return data;
}
