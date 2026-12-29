// Écriture des sommes et des dates, et dialogue avec le programme. Les sommes sont toujours en centimes.
export const $ = (s, d = document) => d.querySelector(s);
export const e = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => `&#${c.charCodeAt(0)};`);

const euros = new Intl.NumberFormat('fr-FR', { style: 'currency', currency: 'EUR' });
export const eur = (c) => euros.format(c / 100);
export const rond = (c) => Math.round(c / 100).toLocaleString('fr-FR');
export const champ = (c) => (c / 100).toFixed(2).replace('.', ',').replace(',00', '');

/** « 1 025,50 » en centimes ; NaN si ce n'est pas une somme. */
export function cents(v) {
  const t = String(v).replace(/[\s€]/g, '').replace(',', '.');
  return /^\d{1,9}(\.\d{1,2})?$/.test(t) ? Math.round(parseFloat(t) * 100) : NaN;
}

const MOIS = ['janvier', 'février', 'mars', 'avril', 'mai', 'juin', 'juillet', 'août', 'septembre', 'octobre', 'novembre', 'décembre'];
export const COURT = ['janv.', 'févr.', 'mars', 'avr.', 'mai', 'juin', 'juil.', 'août', 'sept.', 'oct.', 'nov.', 'déc.'];
export const mois = (m) => `${MOIS[+m.slice(5) - 1]} ${m.slice(0, 4)}`;
export const maj = (s) => s[0].toUpperCase() + s.slice(1);
export const de = (s) => (/^[aoéè]/i.test(s) ? "d'" : 'de ') + s;
export const jc = (d) => d.split('-').reverse().join('/');
export function decale(m, n) {
  const t = +m.slice(0, 4) * 12 + +m.slice(5) - 1 + n;
  return `${Math.floor(t / 12)}-${String(t % 12 + 1).padStart(2, '0')}`;
}
export const plat = (s) => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();

// Attente la plus longue, en millisecondes. Un envoi de mail est arrêté par le programme après une minute ;
// le choix d'un fichier dure le temps qu'il faut.
const LIMITE = 30000, LIMITES = { 'document/mail': 90000, boite: 90000, sauvegarde: 0, restauration: 0 };

/** Demande quelque chose au programme. Un refus devient une erreur, avec sa raison en français. */
export async function appel(nom, corps) {
  const arret = new AbortController(), limite = LIMITES[nom] ?? LIMITE, minuterie = limite && setTimeout(() => arret.abort(), limite);
  let rep, r;
  try {
    rep = await fetch(`/api/${nom}`, { signal: arret.signal, ...(corps === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(corps) }) });
    r = await rep.json();
  } catch {
    throw new Error(arret.signal.aborted ? "Bailio n'a pas répondu à temps. Vérifier si le geste est fait avant de recommencer." : 'Bailio ne répond plus. Le fermer, puis l\'ouvrir à nouveau.');
  } finally { clearTimeout(minuterie); }
  if (!rep.ok) throw new Error(r.erreur || 'Le geste a échoué.');
  return r;
}

const trace = (d) => `<svg class="tr" viewBox="0 0 24 24" aria-hidden="true"><path d="${d}"/></svg>`;
export const IC = {
  crayon: trace('M4 20l1-5L16 4l4 4L9 19z'),
  corbeille: trace('M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v5M14 11v5'),
  cadenas: trace('M5 11h14v9H5zM8 11V8a4 4 0 0 1 8 0v3'),
  gauche: trace('M15 5l-7 7 7 7'),
  droite: trace('M9 5l7 7-7 7'),
  croix: trace('M6 6l12 12M18 6L6 18'),
};
