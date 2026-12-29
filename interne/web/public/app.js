// Bailio, côté écran : l'état affiché, les gestes et leurs réponses.
import { $, IC, appel, cents, e, eur, maj, mois, decale } from './outils.js';
import { anime, bouge, chute, compte, envol, logo, ouverture, tourne } from './mouvement.js';
import { AIDE, ECRANS, FORMATS, FOURNISSEURS, NAV, NOM, ajout, coteCase, coteTaxe, defaire, envoi, fiche, fige, frise, ligneTva, mentions, papier, redaction, suppression } from './ecrans.js';

const nav = $('#nav'), main = $('#main'), dlg = $('#dlg'), corps = $('#dlgc'), avis = $('#toast');
let V, infos = {}, clic = null, avant = null, courant = null;
const S = { ec: 'annee', an: 0, filtre: 'tous', q: '', tout: false, boite: false };

const lot = (id) => V.lignes.find((l) => l.id === +id);
const reussi = () => tourne($('.marque svg', nav));

/** Agit, puis garde la vue à jour rendue par le programme. */
async function agis(nom, demande) {
  const r = await appel(nom, demande);
  V = r.vue;
  infos = { dossier: r.dossier, version: r.version };
  return r;
}

/* ── Écrans ─────────────────────────────────────────────── */

nav.innerHTML = `<i class="pil"></i><button class="marque" data-act="cle" aria-label="Bailio">${logo()}<span>Bailio</span></button>${NAV.map(([v, t]) => `<button data-act="ec" data-v="${v}">${t}</button>`).join('')}`;

function pilule() {
  const c = $('[aria-current]', nav), p = $('.pil', nav);
  Object.assign(p.style, { width: `${c.offsetWidth}px`, height: `${c.offsetHeight}px`, transform: `translate(${c.offsetLeft}px,${c.offsetTop}px)` });
}

// Arrivée sur un écran : chacun a son mouvement
function entree(sens) {
  anime(main, [{ transform: `translateY(${sens * 28}px)`, opacity: 0 }, { transform: 'none', opacity: 1 }], 300);
  const j = $('[data-j]', main);
  if (j) anime(j, [{ width: 0 }, { width: `${j.dataset.j}%` }], 900, { d: 120 });
  if (S.ec === 'mois') main.querySelectorAll('[data-n]').forEach((x) => compte(x, 0, +x.dataset.val, FORMATS[x.dataset.f], 900));
  main.querySelectorAll('.ligne>i').forEach((x, i) => anime(x, [{ transform: 'scaleY(0)' }, { transform: 'none' }], 320, { d: 180 + i * 60 }));
  main.querySelectorAll('.an tbody tr').forEach((t) => [...t.children].forEach((c, i) => i && anime(c.firstElementChild, [{ transform: 'scaleY(0)', opacity: 0 }, { transform: 'none', opacity: 1 }], 280, { d: 60 + i * 38 })));
  main.querySelectorAll('.stack tbody tr').forEach((t, i) => i < 14 && anime(t, [{ opacity: 0, transform: 'translateX(-18px)' }, { opacity: 1, transform: 'none' }], 260, { d: 60 + i * 30 }));
}

// Même écran, contenu changé : ce qui part glisse, ce qui reste remonte, les montants défilent
const tous = (q) => [...main.querySelectorAll(q)];
const mesure = () => ({
  r: new Set(tous('[data-r]').map((x) => x.dataset.r)),
  l: new Map(tous('.ligne[data-k]').map((x) => [x.dataset.k, { t: x.offsetTop, w: x.offsetWidth, x: x.offsetLeft, x0: x }])),
  n: new Map(tous('[data-n]').map((x) => [x.dataset.n, +x.dataset.val])),
  c: new Map(tous('[data-c]').map((x) => [x.dataset.c, [x.dataset.s, getComputedStyle(x).backgroundColor]])),
  j: $('[data-j]', main)?.dataset.j,
});
function suite(a) {
  const vus = new Set();
  tous('[data-r]').forEach((t) => a.r.has(t.dataset.r) || [...t.children].forEach((c, i) => anime(c.firstElementChild, [{ transform: 'translateX(-40px) scale(.7)', opacity: 0 }, { transform: 'none', opacity: 1 }], 360, { d: i * 35 })));
  tous('.ligne[data-k]').forEach((x) => {
    const o = a.l.get(x.dataset.k);
    vus.add(x.dataset.k);
    if (!o) anime(x, [{ opacity: 0, transform: 'translateX(-32px)' }, { opacity: 1, transform: 'none' }], 380, { d: 260 });
    else if (o.t !== x.offsetTop) anime(x, [{ transform: `translateY(${o.t - x.offsetTop}px)` }, { transform: 'none' }], 420, { d: 120 });
  });
  if (bouge()) a.l.forEach((o, k) => {
    if (vus.has(k)) return;
    const g = o.x0;
    g.classList.add('fantome');
    g.removeAttribute('data-k');
    g.inert = true;
    Object.assign(g.style, { top: `${o.t}px`, left: `${o.x}px`, width: `${o.w}px` });
    main.append(g);
    anime(g, [{ transform: 'none', opacity: 1 }, { transform: 'translateX(90px)', opacity: 0 }], 380, { f: 'both' }).then(() => g.remove());
  });
  tous('[data-n]').forEach((x) => { const o = a.n.get(x.dataset.n); if (o != null) compte(x, o, +x.dataset.val, FORMATS[x.dataset.f]); });
  tous('[data-c]').forEach((x) => {
    const o = a.c.get(x.dataset.c), fond = getComputedStyle(x).backgroundColor;
    if (o && o[0] !== x.dataset.s) anime(x, [{ transform: 'rotateX(0)', backgroundColor: o[1] }, { transform: 'rotateX(90deg)', backgroundColor: o[1], offset: .5 }, { transform: 'rotateX(90deg)', backgroundColor: fond, offset: .501 }, { transform: 'rotateX(0)' }], 620);
  });
  const j = $('[data-j]', main);
  if (j && a.j != null) anime(j, [{ width: `${a.j}%` }, { width: `${j.dataset.j}%` }], 800);
}

function rendre() {
  const f = document.activeElement?.id, cle = S.ec + S.an, meme = avant === cle, sx = meme ? $('.scroll', main)?.scrollLeft : null, a = meme && mesure();
  document.title = V.sci.nom ? `Bailio - ${V.sci.nom}` : 'Bailio';
  nav.querySelectorAll('[data-v]').forEach((b) => (b.dataset.v === S.ec ? b.setAttribute('aria-current', 'page') : b.removeAttribute('aria-current')));
  main.innerHTML = ECRANS[S.ec](V, S, infos);
  const s = $('.scroll', main);
  // En fenêtre étroite, le mois en cours arrive au bord droit
  if (s && sx == null && S.ec === 'annee' && S.an === +V.jour.slice(0, 4)) {
    const c = $('thead', s).rows[0].cells[+V.jour.slice(5, 7)];
    s.scrollLeft = c.offsetLeft + c.offsetWidth + 4 - s.clientWidth;
  } else if (s) s.scrollLeft = sx ?? 0;
  pilule();
  if (meme) suite(a);
  else {
    const i = (n) => NAV.findIndex((x) => n?.startsWith(x[0]));
    entree(i(cle) < i(avant) ? -1 : 1);
  }
  avant = cle;
  if (f && f !== 'fichier') document.getElementById(f)?.focus({ preventScroll: true });
}

function va(ec) {
  S.ec = ec;
  S.boite = false;
  if (dlg.open) dlg.close(); // sans mouvement : tant qu'elle est ouverte, l'écran derrière ne reçoit ni clic ni saisie
  scrollTo(0, 0);
  rendre();
}

/* ── Fenêtres et messages ───────────────────────────────── */

let minuterie;
function dis(t, boutons = '', non = false) {
  // Une fenêtre ouverte rend le reste inerte : le message y entre pour rester cliquable
  (dlg.open ? dlg : document.body).append(avis);
  avis.className = non ? 'non' : '';
  avis.innerHTML = `<span>${e(t)}</span>${boutons}`;
  avis.hidden = false;
  anime(avis, [{ transform: 'translate(-50%,90px)' }, { transform: 'translate(-50%,-6px)', offset: .7 }, { transform: 'translate(-50%,0)' }], 380);
  clearTimeout(minuterie);
  minuterie = setTimeout(() => { avis.hidden = true; }, boutons || non ? 10000 : 4500);
}
const defaisable = (t) => dis(t, '<button data-act="annuler">Annuler</button>');

function ouvre(titre, html, large) {
  dlg.className = large ? 'large' : '';
  corps.innerHTML = `<div class="dt"><h3 id="dlgt">${titre}</h3><button class="ic" data-act="fermer" aria-label="Fermer">${IC.croix}</button></div><div class="dc">${html}</div>`;
  if (dlg.open) return false;
  dlg.showModal();
  dlg.scrollTop = 0;
  const c = dlg.getBoundingClientRect();
  dlg.style.transformOrigin = clic ? `${clic[0] - c.left}px ${clic[1] - c.top}px` : '50% 50%';
  anime(dlg, [{ transform: 'scale(.35)', opacity: 0 }, { transform: 'none', opacity: 1 }], 300);
  return true;
}
const glisse = () => anime($('.dc', dlg), [{ opacity: 0, transform: 'translateX(24px)' }, { opacity: 1, transform: 'none' }], 240);
const ferme = () => anime(dlg, [{ transform: 'none', opacity: 1 }, { transform: 'scale(.6)', opacity: 0 }], 160, { f: 'none', e: 'ease-in' }).then(() => dlg.close());
// L'annonce de fermeture arrive en différé : si une autre fenêtre s'est ouverte entre-temps, ne rien lui retirer
dlg.addEventListener('close', () => { if (dlg.open) return; document.body.append(avis); courant = null; });

/** Montre un document. geste : 'ecrit' la feuille s'imprime, 'tampon' le paiement arrive, 1 ou -1 le mois glisse. */
function montre(titre, d, cote, geste) {
  ouvre(titre, `<div class="docu"><div class="table-papier" id="feuille">${papier(d)}</div><div class="cote" id="cote">${cote}</div></div>`, true);
  if (!bouge()) return;
  const p = $('.papier', dlg), t = $('.tampon', p), sig = $('.sig', p);
  if (geste === 1 || geste === -1) anime(p, [{ transform: `translateX(${geste * 90}px)`, opacity: 0 }, { transform: 'none', opacity: 1 }], 300);
  if (geste === 'ecrit') anime(p, [{ clipPath: 'inset(0 0 100% 0)', transform: 'translateY(-24px)' }, { clipPath: 'inset(0 0 0 0)', transform: 'none' }], 620, { e: 'steps(14)' });
  if (geste !== 'tampon') return;
  anime(sig, [{ clipPath: 'inset(-10px 100% -10px 0)' }, { clipPath: 'inset(-10px -10px -10px 0)' }], 600, { d: 150, e: 'ease-in-out' });
  const bas = (t ?? sig).getBoundingClientRect().bottom - dlg.getBoundingClientRect().bottom;
  if (bas > -24) dlg.scrollBy({ top: bas + 60, behavior: 'smooth' });
  if (!t) return;
  anime(t, [{ opacity: 0, transform: 'rotate(-20deg) scale(3)' }, { opacity: .95, transform: 'rotate(-9deg) scale(.9)', offset: .75 }, { opacity: .85, transform: 'rotate(-9deg)' }], 340, { d: 800, e: 'ease-in' });
  anime(p.parentNode, [{ transform: 'none' }, { transform: 'translate(3px,4px) rotate(.25deg)' }, { transform: 'none' }], 160, { d: 1060 });
}

async function ouvreCase(id, m, geste) {
  const { document: d, fait } = await agis('document', { ligne: +id, mois: m }), l = lot(id);
  const f = (n, i, t) => `<button class="ic" data-act="case" data-l="${id}" data-m="${n}" data-g="${i === 'gauche' ? -1 : 1}" ${l.cases[n] ? '' : 'disabled'} aria-label="${t}">${IC[i]}</button>`;
  courant = { genre: 'case', ligne: l.id, mois: m, d, fait, source: fait ? { numero: d.numero } : { ligne: l.id, mois: m } };
  montre(`${f(decale(m, -1), 'gauche', 'Mois précédent')}<span>${e(l.locataire)}, ${mois(m)}</span>${f(decale(m, 1), 'droite', 'Mois suivant')}`, d, coteCase(V, l, m, d, fait), geste);
}

async function ouvreDocument(source, geste, plus = '') {
  const { document: d } = await agis('document', source), l = lot(d.ligne);
  courant = { genre: 'doc', d, fait: true, source: { numero: d.numero }, plus };
  montre(e(`${d.contenu.titre.split(' : ')[0]}, ${d.locataire}`), d, coteDoc(l), geste);
}
const coteDoc = (l) => `${fige(courant.d)}${envoi(V, l, courant.d, true)}${courant.d.annule ? '' : courant.plus}${mentions(courant.d)}${defaire(courant.d)}`;

const REFAIRE = '<button class="btn" style="margin-top:8px" data-act="retaxe">Refaire ce courrier</button>';
async function ouvreTaxe(id, an, geste, refaire) {
  const l = lot(id);
  if (l.avis[an].fait && !refaire) return ouvreDocument({ ligne: l.id, annee: +an }, geste, REFAIRE);
  const saisie = { ...l.taxes[an] };
  courant = { genre: 'taxe', ligne: l.id, annee: +an, saisie, fait: false };
  const r = await demandeTaxe();
  montre(`${e(l.locataire)}, taxe foncière ${an}`, courant.d, coteTaxe(l, an, saisie), geste);
  basTaxe(r);
}
async function demandeTaxe() {
  const c = courant, r = await agis('document', { ligne: c.ligne, annee: c.annee, saisie: c.saisie });
  Object.assign(c, { d: r.document, source: { ligne: c.ligne, annee: c.annee, saisie: { ...c.saisie } } });
  return r;
}
function basTaxe(r) {
  const l = lot(courant.ligne);
  $('#tfb').innerHTML = !r.rien ? envoi(V, l, courant.d, false)
    : l.bail === 'commercial' && !courant.saisie.clause ? '<p><strong>Rien à demander.</strong> Sans clause dans le bail, ces taxes restent à la charge de la SCI.</p>'
      : "<p class=\"sous\">Saisir les montants lus sur l'avis pour préparer le courrier.</p>";
}

/** Redessine la fenêtre ouverte après un geste. */
async function rouvre(geste) {
  const c = courant;
  if (!c || !dlg.open) return;
  if (c.genre === 'case') await ouvreCase(c.ligne, c.mois, geste);
  else if (c.genre === 'taxe') await ouvreTaxe(c.ligne, c.annee, geste);
  else if (c.genre === 'doc') await ouvreDocument(c.source, geste, c.plus);
  else if (c.genre === 'ligne') ouvreLigne(c.ligne);
}

function ouvreLigne(id) {
  const l = lot(id);
  courant = { genre: 'ligne', ligne: l.id };
  if (!ouvre(e(l.locataire), fiche(V, l), true)) glisse();
}

/* ── Gestes ─────────────────────────────────────────────── */

const GESTES = {
  ec: (b) => va(b.v),
  cle: reussi,
  an(b) { S.an += +b.v; rendre(); },
  tout() { S.tout = true; rendre(); },
  fermer: ferme,
  case: (b) => ouvreCase(b.l, b.m, b.g ? +b.g : 'ecrit'),
  taxe: (b) => ouvreTaxe(b.l, b.a, 'ecrit'),
  retaxe: () => ouvreTaxe(courant.d.ligne, courant.d.annee, 'ecrit', true),
  ouvrir: (b) => ouvreDocument({ numero: b.no }, 'ecrit'),
  ligne: (b) => ouvreLigne(b.l),
  ajout() { courant = null; ouvre('Ajouter une ligne', ajout(V)); },
  suppr(b) { courant = null; if (!ouvre('Supprimer la ligne', suppression(V, lot(b.l)))) glisse(); },
  async supprok(b) {
    const l = lot(b.l);
    await agis('ligne/supprimer', { id: l.id });
    dlg.close();
    await anime($(`[data-r="${l.id}"]`, main), [{ transform: 'none', opacity: 1 }, { transform: 'translateX(120px)', opacity: 0 }], 320, { f: 'both', e: 'ease-in' });
    rendre();
    defaisable(`Ligne ${l.locataire} supprimée`);
  },
  async oter(b) { await agis('paiement/supprimer', { id: +b.i }); await rouvre(); rendre(); defaisable('Paiement supprimé'); },
  async oterl(b) { await agis('loyer/retirer', { ligne: courant.ligne, mois: b.m }); await rouvre(); rendre(); defaisable('Loyer retiré'); },
  async otertva(b) { await agis('tva/retirer', { mois: b.m }); rendre(); defaisable('TVA retirée'); },
  async annuler() { await agis('annuler', {}); avis.hidden = true; await rouvre(); rendre(); },
  rediger() { $('#cote').innerHTML = redaction(V, lot(courant.d.ligne), courant.d); $('#et')?.focus(); },
  retour: () => rouvre(),
  versboite() { va('sci'); S.boite = true; rendre(); $('#boite').scrollIntoView({ behavior: bouge() ? 'smooth' : 'auto' }); $('#ba')?.focus({ preventScroll: true }); },
  async pdf() {
    const { fichier } = await agis('document/pdf', courant.source), p = $('.papier', dlg);
    rendre();
    chute(p, dlg);
    if (!courant.fait) {
      if (courant.genre === 'case') await ouvreCase(courant.ligne, courant.mois);
      else await ouvreDocument({ ligne: courant.ligne, annee: courant.annee }, undefined, REFAIRE);
    }
    dis(`${fichier} est dans Téléchargements`, '<button data-act="fichier">Ouvrir</button><button data-act="place">Voir le dossier</button>');
  },
  annulerdoc() {
    const d = courant.d;
    $('#cote').innerHTML = `<h4>Annuler ${NOM[d.genre]} ?</h4><p>${d.genre === 'courrier' ? 'Le courrier' : maj(NOM[d.genre])} ${d.numero} restera dans « Documents envoyés », barré${d.genre === 'quittance' ? 'e. Le paiement pourra être corrigé, et une nouvelle quittance faite' : ''}.</p>${d.envois?.length ? '<p class="regle" style="margin-top:12px">Le locataire l\'a déjà reçu : le prévenir.</p>' : ''}<div class="pile" style="margin-top:16px"><button class="btn rouge p" data-act="annulerok">Annuler ce document</button><button class="btn" data-act="retour">Le garder</button></div>`;
  },
  async annulerok() { await agis('document/annuler', { numero: courant.d.numero }); await rouvre(); rendre(); defaisable('Document annulé'); },
  fichier: () => agis('ouvrir', { quoi: 'fichier' }),
  place: () => agis('ouvrir', { quoi: 'place' }),
  async licences() { ouvre('Licences', `<pre class="licences">${e(await (await fetch('/licences.txt')).text())}</pre>`, true); },
  dossier: () => agis('ouvrir', { quoi: 'donnees' }),
  image: () => $('#fichier').click(),
  async sansimage() { await agis('signature', { image: '' }); rendre(); dis('Signature retirée des prochains documents'); },
  boite() { S.boite = true; rendre(); },
  async oublier() { await agis('boite/oublier', {}); rendre(); dis('Boîte mail oubliée, mot de passe effacé'); },
  async copie() {
    dis('Copie en cours', logo());
    tourne($('svg', avis), 0, Infinity);
    const { fichier } = await agis('sauvegarde', {});
    if (fichier) dis(`Données copiées dans ${fichier}`, '<button data-act="place">Voir le dossier</button>');
    else avis.hidden = true;
  },
  reprendre() {
    courant = null;
    ouvre('Reprendre une copie', '<p>Les données actuelles sont remplacées par celles de la copie choisie.</p><p style="margin-block:12px">Elles sont d\'abord mises de côté dans le dossier « Sauvegardes », pour pouvoir revenir en arrière.</p><div class="pile"><button class="btn p" data-act="reprendreok">Choisir la copie</button><button class="btn" data-act="fermer">Garder les données actuelles</button></div>');
  },
  async reprendreok() {
    const { fichier, garde } = await agis('restauration', {});
    if (!fichier) return;
    dlg.close();
    S.an = +V.jour.slice(0, 4);
    rendre();
    dis(`Données reprises de ${fichier}. Les précédentes sont dans ${garde}.`);
  },
};

const lireLigne = () => ({ locataire: $('#il').value, bien: $('#ib').value, adresse: $('#ia').value, bail: $('#it').value, mail: $('#im').value, accord: $('#ix').checked, echeance: +$('#ie').value });
const somme = (id) => {
  const c = cents($(id).value);
  if (Number.isNaN(c)) throw new Error(`« ${$(id).value} » n'est pas un montant. Exemple : 1025,50.`);
  return c;
};

const FORMULAIRES = {
  async ftva() {
    const x = { numero: $('#vn').value, taux: somme('#vt'), mois: $('#vm').value };
    await agis('tva', x);
    rendre();
    dis(x.taux ? `TVA enregistrée dès ${mois(x.mois)}` : `Plus de TVA dès ${mois(x.mois)}`);
  },
  async fp() {
    await agis('paiement', { ligne: courant.ligne, mois: courant.mois, montant: somme('#fm'), date: $('#fd').value, moyen: $('#fv').value });
    avis.hidden = true;
    rendre();
    await ouvreCase(courant.ligne, courant.mois, 'tampon');
    reussi();
  },
  async fmail() {
    const { id, locataire, bien, adresse, bail, echeance, fin } = lot(courant.d.ligne);
    await agis('ligne', { id, locataire, bien, adresse, bail, echeance, fin, mail: $('#mm').value, accord: true });
    if (courant.genre === 'taxe') basTaxe({}); else await rouvre();
  },
  async fl() {
    const l = lot(courant.ligne), x = { ligne: l.id, mois: $('#lm').value, loyer: somme('#lh'), charges: somme('#lc') };
    await agis('loyer', x);
    rendre();
    ouvreLigne(l.id);
    dis(`${l.locataire} : ${eur(x.loyer + x.charges)} dès ${mois(x.mois)}`);
  },
  async fi() {
    const v = lireLigne();
    if (courant) {
      await agis('ligne', { ...v, id: courant.ligne, fin: $('#if').value });
      dlg.close();
      rendre();
      dis(`Fiche de ${v.locataire} enregistrée`);
      return;
    }
    const depuis = $('#ip').value;
    await agis('ligne', { ...v, depuis, loyer: somme('#ih'), charges: somme('#ic') });
    dlg.close();
    S.ec = 'annee';
    S.an = Math.max(S.an, +depuis.slice(0, 4));
    rendre();
    dis(`Ligne ${v.locataire} ajoutée dès ${mois(depuis)}`);
  },
  async fenvoi(f) {
    const b = $('.btn.p', f);
    b.textContent = 'Envoi en cours';
    try {
      const { a } = await agis('document/mail', { ...courant.source, objet: $('#eo').value, texte: $('#et').value }), no = courant.d.numero;
      envol($('.papier', dlg), $('[data-v=docs]', nav), $('.marque svg', nav));
      dlg.close();
      rendre();
      dis(`Envoyé à ${a}`, `<button data-act="ouvrir" data-no="${no}">Ouvrir</button>`);
    } finally { b.textContent = 'Envoyer maintenant'; }
  },
  async fboite(f) {
    const b = $('.btn.p', f), x = FOURNISSEURS.find((y) => y[0] === $('#bf').value), autre = x[0] === 'autre', adresse = $('#ba').value.trim();
    b.textContent = "Envoi de l'essai";
    try {
      await agis('boite', { adresse, serveur: autre ? $('#bs').value : x[2], port: autre ? +$('#bp').value : x[3], identifiant: autre ? $('#bi').value : adresse, motDePasse: $('#bm').value, copie: $('#bc').checked });
      S.boite = false;
      rendre();
      reussi();
      dis(`Boîte prête : un message d'essai est arrivé à ${adresse}`);
    } finally { b.textContent = 'Envoyer un essai et enregistrer'; }
  },
};

/* ── Écoute ─────────────────────────────────────────────── */

// Un geste à la fois : un double clic n'envoie pas deux mails. Ce que Windows fait (choisir un fichier, ouvrir un
// document) a sa propre file : tant qu'il ne rend pas la main, le reste de Bailio continue de répondre.
const WINDOWS = { copie: 'choix', reprendreok: 'choix', fichier: 'ouvrir', place: 'ouvrir', dossier: 'ouvrir' };
const ATTENTES = { choix: 'La fenêtre de Windows pour choisir le fichier est déjà ouverte.', ouvrir: "Windows n'a pas fini d'ouvrir le fichier précédent.", geste: "Un instant : le geste précédent n'est pas fini." };
const enCours = new Map();
async function tente(f, form, file = 'geste') {
  if (enCours.has(file)) {
    // Un double clic reste muet ; une vraie attente se dit
    if (performance.now() - enCours.get(file) > 1000) dis(ATTENTES[file]);
    return;
  }
  enCours.set(file, performance.now());
  const faute = form && $('.faute', form), boutons = form ? [...form.querySelectorAll('button')] : [];
  if (faute) faute.textContent = '';
  boutons.forEach((b) => { b.disabled = true; });
  try { await f(); } catch (err) {
    if (faute?.isConnected) { faute.textContent = err.message; faute.scrollIntoView({ block: 'nearest' }); } else dis(err.message, '', true);
  } finally {
    enCours.delete(file);
    if (file === 'geste') queueMicrotask(reprends);
    boutons.forEach((b) => { b.disabled = false; });
  }
}

// Un clic fait pendant un geste passe juste après lui, si son bouton est toujours là. Le même bouton ne repart pas.
let presse = null, suivant = null;
async function clique(b) {
  const file = WINDOWS[b.dataset.act];
  if (!file && enCours.has('geste') && b !== presse) suivant = { b, t: performance.now() };
  if (!file && !enCours.has('geste')) presse = b;
  await tente(async () => GESTES[b.dataset.act](b.dataset), undefined, file);
}
function reprends() {
  const s = suivant;
  presse = suivant = null;
  if (s && s.b.isConnected && !s.b.disabled && (!dlg.open || dlg.contains(s.b)) && performance.now() - s.t < 5000) clique(s.b);
}

document.addEventListener('click', (ev) => {
  if (ev.target === dlg) return void ferme();
  const b = ev.target.closest('[data-act]');
  if (!b) return;
  clic = ev.clientX ? [ev.clientX, ev.clientY] : null;
  clique(b);
});

document.addEventListener('submit', (ev) => {
  ev.preventDefault();
  tente(() => FORMULAIRES[ev.target.id](ev.target), ev.target);
});

let attente, tour = 0;
document.addEventListener('input', (ev) => {
  const t = ev.target, faute = t.form && $('.faute', t.form);
  if (faute) faute.textContent = '';
  if (t.id === 'q') {
    S.q = t.value;
    S.tout = false;
    const p = t.selectionStart;
    rendre();
    $('#q').setSelectionRange(p, p);
  }
  if (['lh', 'lc', 'lm'].includes(t.id)) $('#fr').innerHTML = frise(lot(courant.ligne), { mois: $('#lm').value, loyer: cents($('#lh').value), charges: cents($('#lc').value) });
  if (['lh', 'lc', 'lm'].includes(t.id)) $('#ltva').innerHTML = ligneTva(lot(courant.ligne).taux, $('#lm').value, cents($('#lh').value) + cents($('#lc').value));
  if (['ih', 'ic', 'ip', 'it'].includes(t.id) && $('#atva')) $('#atva').innerHTML = ligneTva($('#it').value === 'commercial' ? V.tva.periodes ?? [] : [], $('#ip').value, cents($('#ih').value) + cents($('#ic').value || '0'));
  if (t.id === 'ba') {
    const d = t.value.split('@')[1]?.toLowerCase() ?? '', x = FOURNISSEURS.find((y) => y[4].includes(d));
    if (x) $('#bf').value = x[0];
    aideBoite(/^(outlook|hotmail|live|msn)\./.test(d) ? 'outlook' : '');
  }
  if (t.dataset.tf) {
    const k = t.dataset.tf, c = courant;
    c.saisie[k] = t.type === 'checkbox' ? t.checked : t.type === 'date' ? t.value : k === 'mois' ? +t.value : cents(t.value || '0');
    clearTimeout(attente);
    const n = ++tour;
    attente = setTimeout(async () => {
      try {
        for (const x of ['fonciere', 'ordures', 'frais', 'part', 'verse', 'mois']) if (!Number.isInteger(c.saisie[x])) throw new Error('Un montant ne se lit pas. Exemple : 1025,50.');
        const r = await demandeTaxe();
        if (n !== tour || courant !== c) return;
        await agis('taxe', { ligne: c.ligne, annee: c.annee, saisie: c.saisie });
        $('#tff').textContent = '';
        $('#feuille').innerHTML = papier(c.d);
        basTaxe(r);
        anime($('#feuille .tot'), [{ backgroundColor: '#ffe27a' }, { backgroundColor: 'transparent' }], 700);
      } catch (err) {
        if (n === tour && courant === c) { $('#tff').textContent = err.message; $('#tfb').innerHTML = ''; }
      }
    }, 180);
  }
});

function aideBoite(cle) {
  const f = $('#bf').value, t = AIDE[cle || f];
  $('#bplus').hidden = f !== 'autre';
  $('#baide').hidden = !t;
  $('#baide').textContent = t ?? '';
}

// Un enregistrement à la fois, le dernier état de la fiche en dernier
let sci = null, sciEnCours = false;
async function gardeSci(x) {
  sci = x;
  if (sciEnCours) return;
  sciEnCours = true;
  try {
    while (sci) { const y = sci; sci = null; await agis('sci', y); }
    document.title = V.sci.nom ? `Bailio - ${V.sci.nom}` : 'Bailio';
    dis('Enregistré');
  } catch (err) { dis(err.message, '', true); } finally { sciEnCours = false; }
}

document.addEventListener('change', (ev) => {
  const t = ev.target;
  if (t.id === 'filtre') { S.filtre = t.value; S.tout = false; rendre(); }
  if (t.id === 'bf') aideBoite();
  if (t.dataset.sci) {
    // Sans redessiner : la saisie continue dans le champ suivant
    gardeSci(Object.fromEntries([...main.querySelectorAll('[data-sci]')].map((i) => [i.dataset.sci, i.value])));
  }
  if (t.id === 'fichier' && t.files[0]) {
    tente(async () => {
      const b = new Uint8Array(await t.files[0].arrayBuffer());
      let s = '';
      for (let i = 0; i < b.length; i += 8192) s += String.fromCharCode(...b.subarray(i, i + 8192));
      await agis('signature', { image: btoa(s) });
      rendre();
      dis('Signature enregistrée pour les prochains documents');
    });
  }
});

addEventListener('resize', pilule);
// Le jour change, ou la fenêtre revient devant : remettre les retards à jour
addEventListener('focus', () => { if (V && !dlg.open && !enCours.size) appel('vue').then((r) => { if (r.vue.jour !== V.jour) { V = r.vue; rendre(); } }, () => {}); });

try {
  await agis('vue');
  S.an = +V.jour.slice(0, 4);
  rendre();
  ouverture($('.marque svg', nav), () => entree(1));
  new EventSource('/api/presence');
} catch (err) { main.textContent = err.message; }
