// Utilitaires de coordonnées et de formatage (degrés / minutes décimales).

/** Ramène un écart de longitude dans [-180, 180]. */
export function wrapDelta(deg) {
  let d = deg % 360;
  if (d > 180) d -= 360;
  if (d < -180) d += 360;
  return d;
}

/** Ramène une longitude dans [-180, 180]. */
export function normLon(lon) {
  return wrapDelta(lon);
}

/** Degrés + minutes décimales + hémisphère -> degrés décimaux signés (null si invalide). */
export function dmToDeg(d, m, negative) {
  if (!Number.isFinite(d) || d < 0) return null;
  const min = Number.isFinite(m) ? m : 0;
  if (min < 0 || min >= 60) return null;
  const v = d + min / 60;
  return negative ? -v : v;
}

/** Degrés décimaux signés -> { d, m, neg } (minutes arrondies au 1/1000). */
export function degToDm(deg) {
  const neg = deg < 0;
  const abs = Math.abs(deg);
  let d = Math.floor(abs);
  let m = Math.round((abs - d) * 60 * 1000) / 1000;
  if (m >= 60) { d += 1; m = 0; }
  return { d, m, neg };
}

function fmtDm(deg, width, pos, neg) {
  const { d, m, neg: isNeg } = degToDm(deg);
  return `${String(d).padStart(width, '0')}°${m.toFixed(2).padStart(5, '0')}' ${isNeg ? neg : pos}`;
}

export const fmtLat = (deg) => fmtDm(deg, 2, 'N', 'S');
export const fmtLon = (deg) => fmtDm(deg, 3, 'E', 'W');
export const fmtPos = (p) => `${fmtLat(p.lat)}  ${fmtLon(p.lon)}`;
export const fmtCap = (deg) => `${deg.toFixed(1).padStart(5, '0')}°`;
export const fmtNm = (nm) => `${nm.toLocaleString('fr-FR', { minimumFractionDigits: 1, maximumFractionDigits: 1 })} Mn`;
export const fmtKm = (km) => `${km.toLocaleString('fr-FR', { maximumFractionDigits: 0 })} km`;
