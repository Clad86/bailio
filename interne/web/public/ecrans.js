// Ce que montre chaque écran. Aucune règle ici : tout arrive déjà calculé dans la vue `V`.
import { COURT, IC, champ, decale, e, eur, jc, maj, mois, plat, rond } from './outils.js';
import { logo } from './mouvement.js';

export const NAV = [['annee', 'Tableau'], ['mois', 'Ce mois-ci'], ['docs', 'Documents envoyés'], ['sci', 'La SCI']];
export const BAIL = { vide: "Bail d'habitation vide", meuble: "Bail d'habitation meublé", commercial: 'Bail commercial' };
const ETAT = { paye: 'Payé', partiel: 'Payé en partie', retard: 'En retard', avenir: 'À venir' };
const TYPE = { quittance: 'Quittance', recu: 'Reçu', courrier: 'Taxe foncière' };
export const NOM = { quittance: 'la quittance', recu: 'le reçu', courrier: 'le courrier' };
const s = (n, mot) => `${n} ${mot}${n > 1 ? 's' : ''}`;

// Un montant qui défile quand il change
const nb = (cle, v, f = 'eur') => `<span data-n="${cle}" data-val="${v}" data-f="${f}">${FORMATS[f](v)}</span>`;
export const FORMATS = { eur, rond, ronde: (c) => `${rond(c)} €` };

const dernier = (c) => c.paiements.at(-1)?.date;
const dont = (t) => (t ? `, dont TVA ${eur(t)}` : '');
export const tauxDe = (P, m) => P.filter((x) => x.mois <= m).at(-1)?.taux ?? 0;
const pc = (t) => `${String(t / 100).replace('.', ',')} %`;

/** Sous un loyer en cours de saisie : sa TVA et le total à payer. */
export function ligneTva(P, m, ht) {
  const t = tauxDe(P, m);
  if (!t || !Number.isFinite(ht)) return '';
  const v = Math.round((ht * t) / 10000);
  return `TVA ${pc(t)} : <strong>${eur(v)}</strong>, total TTC ${eur(ht + v)}. Loyer et charges se saisissent hors taxes.`;
}

export const ECRANS = {
  annee(V, S) {
    if (!V.lignes.length) return debut(V);
    const ms = COURT.map((_, i) => `${S.an}-${String(i + 1).padStart(2, '0')}`), ici = +V.jour.slice(0, 4);
    const recu = (l, m) => l.cases[m]?.recu ?? 0;
    const somme = (l) => ms.reduce((t, m) => t + recu(l, m), 0);
    const tvaDe = (l, m) => l.cases[m]?.recuTva ?? 0;
    const tvaAn = (l) => ms.reduce((t, m) => t + tvaDe(l, m), 0);
    const avecTva = V.lignes.some((l) => ms.some((m) => l.cases[m]?.tva));
    return `<div class="tete"><div class="pas"><button class="ic" data-act="an" data-v="-1" ${S.an <= V.anMin ? 'disabled' : ''} aria-label="Année précédente">${IC.gauche}</button><b>${S.an}</b><button class="ic" data-act="an" data-v="1" ${S.an >= V.anMax ? 'disabled' : ''} aria-label="Année suivante">${IC.droite}</button></div>
    <div class="leg"><span><i class="c-paye"></i>Payé</span><span><i class="c-paye env"></i>Quittance à envoyer</span><span><i class="c-partiel"></i>Payé en partie</span><span><i class="c-retard"></i>En retard</span><span><i class="nv"></i>Nouveau loyer</span></div></div>
    <div class="scroll" tabindex="0" role="region" aria-label="Tableau des loyers ${S.an}"><table class="an"><thead><tr><th class="nom">Location</th>${COURT.map((c) => `<th>${c}</th>`).join('')}<th>Reçu</th><th class="sep">Taxe foncière</th><th></th></tr></thead>
    <tbody>${V.lignes.map((l) => `<tr data-r="${l.id}"><th class="nom"><button class="lig" data-act="ligne" data-l="${l.id}" title="Modifier la ligne">${e(l.locataire)}<small>${e(l.bien)}</small>${IC.crayon}</button></th>${ms.map((m) => caseDe(l, m)).join('')}<td class="n"><strong>${nb(`t${l.id}`, somme(l), 'ronde')}</strong>${tvaAn(l) ? `<small class="tva">TVA ${eur(tvaAn(l))}</small>` : ''}</td><td class="sep">${S.an <= ici && l.avis[S.an] ? avisDe(l, S.an) : '<span class="vide">–</span>'}</td><td><button class="ic" data-act="suppr" data-l="${l.id}" aria-label="Supprimer la ligne ${e(l.locataire)}" title="Supprimer la ligne">${IC.corbeille}</button></td></tr>`).join('')}</tbody>
    <tfoot><tr><td class="nom">Reçu par mois</td>${ms.map((m) => `<td>${nb(`m${m}`, V.lignes.reduce((t, l) => t + recu(l, m), 0), 'rond')}</td>`).join('')}<td class="n"><strong>${nb('tt', V.lignes.reduce((t, l) => t + somme(l), 0), 'ronde')}</strong></td><td></td><td></td></tr>${avecTva ? `<tr class="tva"><td class="nom">dont TVA</td>${ms.map((m) => `<td>${nb(`v${m}`, V.lignes.reduce((t, l) => t + tvaDe(l, m), 0), 'rond')}</td>`).join('')}<td class="n">${nb('vt', V.lignes.reduce((t, l) => t + tvaAn(l), 0), 'eur')}</td><td></td><td></td></tr>` : ''}</tfoot></table></div>
    <button class="plus" data-act="ajout">+ Ajouter une ligne</button>`;
  },

  mois(V) {
    const P = V.lignes.filter((l) => l.cases[V.mois]).map((l) => [l, l.cases[V.mois]]), ok = P.filter(([, c]) => c.etat === 'paye');
    const du = P.reduce((t, [, c]) => t + c.du, 0), recu = P.reduce((t, [, c]) => t + c.recu, 0), j = du ? Math.min(100, recu / du * 100) : 0;
    const tdu = P.reduce((t, [, c]) => t + c.tva, 0), trecu = P.reduce((t, [, c]) => t + c.recuTva, 0);
    return `<h2>${maj(mois(V.mois))} : ${P.length ? `${s(ok.length, 'loyer')} payé${ok.length > 1 ? 's' : ''} sur ${P.length}` : 'aucun loyer attendu'}</h2><div class="jauge" role="img" aria-label="${eur(recu)} reçus sur ${eur(du)}"><i class="${j === 100 ? 'plein' : ''}" data-j="${j}" style="width:${j}%"></i></div><p class="sous">${nb('recu', recu)} reçus sur ${eur(du)} attendus</p>${tdu ? `<p class="sous">TVA : ${nb('trecu', trecu)} reçus sur ${eur(tdu)} attendus</p>` : ''}
    <h3>À faire</h3>${V.affaires.length ? `<div class="lignes">${V.affaires.map((a) => affaire(V, a)).join('')}</div>` : '<p class="sous">Rien à faire : tous les loyers attendus sont reçus, tous les documents sont faits.</p>'}
    ${ok.length ? `<h3>Payés ce mois-ci</h3><div class="lignes">${ok.map(([l, c]) => `<div class="ligne" data-k="ok-${l.id}"><i class="i-paye"></i><div><strong>${e(l.locataire)}</strong><span class="sous">${eur(c.recu)}, reçus le ${jc(dernier(c))}${dont(c.recuTva)}</span></div><button class="btn pt" data-act="case" data-l="${l.id}" data-m="${V.mois}">Voir</button></div>`).join('')}</div>` : ''}`;
  },

  docs(V, S) {
    const L = V.documents.filter((d) => (S.filtre === 'tous' || d.genre === S.filtre) && plat(`${d.locataire} ${d.mois ? mois(d.mois) : d.annee} ${d.numero}`).includes(plat(S.q))), vus = S.tout ? L : L.slice(0, 12);
    return `<div class="tete" style="justify-content:start"><select id="filtre" aria-label="Type de document">${[['tous', 'Tous les documents'], ['quittance', 'Quittances'], ['recu', 'Reçus'], ['courrier', 'Taxe foncière']].map(([v, t]) => `<option value="${v}" ${v === S.filtre ? 'selected' : ''}>${t}</option>`).join('')}</select><input id="q" type="search" placeholder="Locataire, mois ou numéro" aria-label="Chercher" value="${e(S.q)}"></div>
    ${L.length ? `<p class="sous">${s(L.length, 'document')}. Chacun est gardé tel qu'il a été fait.</p><div class="scroll"><table class="stack"><thead><tr><th>Fait le</th><th>Document</th><th>Locataire</th><th>Période</th><th class="n">Montant</th>${V.documents.some((d) => d.tva) ? '<th class="n">dont TVA</th>' : ''}<th>Par</th><th></th></tr></thead><tbody>${vus.map((d) => `<tr><td>${jc(d.date)}</td><td class="${d.annule ? 'barree' : ''}">${TYPE[d.genre]} ${d.numero}</td><td>${e(d.locataire)}</td><td>${d.mois ? maj(mois(d.mois)) : d.annee}</td><td class="n ${d.annule ? 'barree' : ''}">${eur(d.montant)}</td>${V.documents.some((x) => x.tva) ? `<td class="n ${d.annule ? 'barree' : ''}">${d.tva ? eur(d.tva) : '–'}</td>` : ''}<td>${d.annule ? 'Annulé' : e(d.mode)}</td><td class="n"><button class="btn pt" data-act="ouvrir" data-no="${d.numero}">Ouvrir</button></td></tr>`).join('')}</tbody></table></div>${vus.length < L.length ? `<p style="margin-top:16px"><button class="btn" data-act="tout">Afficher les ${L.length} documents</button></p>` : ''}`
    : `<p class="sous">${V.documents.length ? 'Aucun document ne correspond. Changer le type ou la recherche.' : 'Les quittances, reçus et courriers faits se retrouvent ici.'}</p>`}`;
  },

  sci(V, S, infos) {
    const b = V.envoi;
    return `<div class="reglages"><h2>La SCI, telle qu'elle paraît sur les documents</h2><div class="duo" style="margin-top:16px">${[['nom', 'Nom', 'SCI Les Tilleuls'], ['capital', 'Capital', '1 000 €'], ['siege', 'Siège', 'Rue, code postal et ville'], ['rcs', 'Numéro RCS', '900 000 000 RCS Ville'], ['ville', 'Documents faits à', 'Ville'], ['gerant', 'Signataire', 'Prénom et nom du gérant']].map(([k, t, p]) => `<label class="ch">${t}<input id="sci-${k}" data-sci="${k}" value="${e(V.sci[k])}" placeholder="${p}" autocomplete="off"></label>`).join('')}</div>
    ${reglageTva(V)}
    <h3>Signature</h3>${V.sci.signature ? `<p><img class="apercu" src="/api/signature?nom=${encodeURIComponent(V.sci.signature)}" alt="Signature actuelle"></p>` : '<p class="sous">Sans image, Bailio écrit le nom du signataire à la main. Une photo ou un scan de la vraie signature, sur fond blanc, la remplace.</p>'}
    <div class="cote-a-cote" style="margin-top:12px"><button class="btn" data-act="image">${V.sci.signature ? 'Changer' : 'Choisir'} l'image</button>${V.sci.signature ? '<button class="lien" data-act="sansimage">Retirer</button>' : ''}<input id="fichier" type="file" accept="image/png,image/jpeg" hidden></div>
    <h3 id="boite">Boîte mail d'envoi</h3>${b.pret && !S.boite ? `<p>Les documents partent de <strong>${e(b.adresse)}</strong>${b.copie ? ', avec une copie pour la SCI' : ''}.</p><div class="cote-a-cote" style="margin-top:8px"><button class="btn" data-act="boite">Changer</button><button class="lien" data-act="oublier">Oublier cette boîte</button></div>` : boite(b)}
    <h3>Sauvegarde</h3><p class="sous" style="margin-bottom:12px">Tout est dans ce dossier, à côté du programme : <button class="lien" data-act="dossier">${e(infos.dossier)}</button></p><div class="cote-a-cote"><button class="btn" data-act="copie">Copier les données sur une clé USB</button><button class="btn" data-act="reprendre">Reprendre une copie</button></div>
    <p class="sous" style="margin-top:32px">Bailio ${e(infos.version)}. <button class="lien" data-act="licences">Licences</button></p></div>`;
  },
};

function reglageTva(V) {
  const P = V.tva.periodes ?? [], dernier = P.at(-1);
  return `<h3 id="tva">TVA</h3><p class="sous" style="margin-bottom:12px">Pour les baux commerciaux, quand la SCI a choisi la TVA : loyer et charges se saisissent alors hors taxes, et la TVA s'ajoute. Un loyer d'habitation n'en porte jamais. Sans TVA, ne rien remplir.</p>
  ${P.length ? `<div class="vers-tva">${P.map((x) => `<div class="vers"><span>${x.taux ? `TVA ${pc(x.taux)}` : 'Plus de TVA'} dès ${mois(x.mois)}</span><button class="lien" data-act="otertva" data-m="${x.mois}">Retirer</button></div>`).join('')}</div>` : ''}
  <form id="ftva"><label class="ch">Numéro de TVA de la SCI<input id="vn" value="${e(V.tva.numero ?? '')}" placeholder="FR 40 900 000 000" autocomplete="off"></label><div class="duo"><label class="ch">Taux (%), 0 pour arrêter<input id="vt" inputmode="decimal" required value="${champ(dernier?.taux || 2000)}"></label><label class="ch">À partir de<select id="vm">${choix(decale(V.mois, -36), decale(V.mois, 24), decale(V.mois, 1))}</select></label></div><p class="sous" style="margin-bottom:12px">Les quittances déjà faites ne changent pas.</p><p class="faute" role="alert"></p><button class="btn">Enregistrer la TVA</button></form>`;
}

function caseDe(l, m) {
  const c = l.cases[m];
  if (!c) return '<td class="vide" title="Pas de locataire"><span>–</span></td>';
  const env = c.etat === 'paye' && !c.quittance;
  const bas = env ? 'à envoyer' : c.etat === 'paye' ? jc(dernier(c)).slice(0, 5) : c.etat === 'partiel' ? `sur ${rond(c.du)}` : c.etat === 'retard' ? 'retard' : 'à venir';
  return `<td><button class="cel c-${c.etat} ${env ? 'env' : ''} ${c.nouveau ? 'nv' : ''}" data-act="case" data-l="${l.id}" data-m="${m}" data-c="${l.id}|${m}" data-s="${c.etat}${env}${c.du}" ${c.tva ? `title="${eur(c.du)}${dont(c.tva)}"` : ''} aria-label="${e(l.locataire)}, ${mois(m)} : ${ETAT[c.etat]}, ${eur(c.recu)} sur ${eur(c.du)}${dont(c.tva)}${env ? ', quittance à envoyer' : ''}${c.nouveau ? ', nouveau loyer' : ''}">${rond(c.etat === 'partiel' ? c.recu : c.du)}<small>${bas}</small></button></td>`;
}

function avisDe(l, an) {
  const a = l.avis[an];
  return `<button class="cel ${a.fait ? 'c-envoye' : 'c-avenir'}" data-act="taxe" data-l="${l.id}" data-a="${an}" data-c="${l.id}|tf${an}" data-s="${a.fait}" aria-label="Taxe foncière ${an}, ${e(l.locataire)}${a.fait ? `, courrier fait, ${eur(a.reste)}` : ''}">${a.fait ? rond(a.reste) : 'Écrire'}<small>${a.fait ? 'fait' : 'le courrier'}</small></button>`;
}

const debut = (V) => `<div class="debut">${logo()}<h2>Bienvenue dans Bailio</h2>${V.manque.length
  ? '<p>Commencer par la SCI : son nom, son capital et son siège paraissent sur chaque quittance.</p><button class="btn p" data-act="ec" data-v="sci">Remplir « La SCI »</button><button class="btn" data-act="ajout">Ajouter une première location</button>'
  : '<p>La SCI est prête. Il reste à ajouter une location : le locataire, le bien et le loyer.</p><button class="btn p" data-act="ajout">Ajouter une première location</button>'}<p class="sous">Bailio garde tout à côté du programme. Pour changer de place : le fermer, puis déplacer ensemble le programme et le dossier « Données Bailio ».</p></div>`;

function affaire(V, a) {
  const l = V.lignes.find((x) => x.id === a.ligne), ligne = (titre, texte, act, bouton, plus) => `<div class="ligne" data-k="${a.etat}-${a.ligne}-${a.mois || a.annee}"><i class="i-${a.etat}"></i><div><strong>${e(titre)}</strong><span class="sous">${texte}</span></div><button class="btn ${a.etat === 'retard' ? 'p' : ''}" data-act="${act}" data-l="${a.ligne}" ${plus}>${bouton}</button></div>`;
  if (a.etat === 'taxe') return ligne(`Taxe foncière ${a.annee}`, `${s(a.nombre, 'courrier')} à préparer`, 'taxe', 'Écrire un courrier', `data-a="${a.annee}"`);
  const m = maj(mois(a.mois)), plus = `data-m="${a.mois}"`;
  if (a.etat === 'retard') return ligne(a.locataire, `${m} en retard : ${eur(a.du)}, attendu le ${l.echeance === 1 ? '1er' : l.echeance}${dont(a.tva)}`, 'case', 'Enregistrer le paiement', plus);
  if (a.etat === 'partiel') return ligne(a.locataire, `${m} : il manque ${eur(a.du - a.recu)} sur ${eur(a.du)}${dont(a.tva)}`, 'case', 'Enregistrer le solde', plus);
  return ligne(a.locataire, `${m} payé le ${jc(dernier(l.cases[a.mois]))}, quittance à envoyer${dont(a.tva)}`, 'case', 'Voir la quittance', plus);
}

/* Boîte mail */
export const FOURNISSEURS = [
  ['gmail', 'Gmail', 'smtp.gmail.com', 465, ['gmail.com']], ['orange', 'Orange', 'smtp.orange.fr', 465, ['orange.fr', 'wanadoo.fr']], ['free', 'Free', 'smtp.free.fr', 465, ['free.fr']],
  ['sfr', 'SFR', 'smtp.sfr.fr', 465, ['sfr.fr', 'neuf.fr']], ['laposte', 'La Poste', 'smtp.laposte.net', 465, ['laposte.net']], ['yahoo', 'Yahoo', 'smtp.mail.yahoo.com', 465, ['yahoo.fr', 'yahoo.com']],
  ['icloud', 'iCloud', 'smtp.mail.me.com', 587, ['icloud.com', 'me.com']], ['ovh', 'OVH', 'ssl0.ovh.net', 465, []], ['autre', 'Autre', '', 465, []],
];
export const AIDE = {
  gmail: "Gmail demande un « mot de passe d'application » : compte Google, Sécurité, Validation en deux étapes, Mots de passe des applications.",
  yahoo: "Yahoo demande un « mot de passe d'application », à créer dans la sécurité du compte.",
  icloud: "Apple demande un « mot de passe pour application », à créer dans la sécurité du compte Apple.",
  outlook: "Outlook.com, Hotmail et Live n'acceptent plus l'envoi depuis une application comme Bailio. Choisir une autre boîte, ou récupérer les PDF et les joindre soi-même.",
};
const boite = (b) => {
  const f = b.serveur ? FOURNISSEURS.find((x) => x[2] === b.serveur)?.[0] ?? 'autre' : 'gmail';
  return `<p class="sous" style="margin-bottom:12px">À régler une seule fois pour envoyer les documents depuis Bailio. Le mot de passe est chiffré par Windows, pour cet ordinateur seulement.</p><form id="fboite"><div class="duo"><label class="ch">Adresse de la SCI<input id="ba" type="email" required value="${e(b.adresse)}" autocomplete="off"></label><label class="ch">Fournisseur<select id="bf">${FOURNISSEURS.map((x) => `<option value="${x[0]}" ${x[0] === f ? 'selected' : ''}>${x[1]}</option>`).join('')}</select></label></div>
  <div class="duo" id="bplus" ${f === 'autre' ? '' : 'hidden'}><label class="ch">Serveur d'envoi (SMTP)<input id="bs" value="${e(b.serveur)}" placeholder="smtp.exemple.fr" autocomplete="off"></label><label class="ch">Port<input id="bp" inputmode="numeric" value="${b.port || 465}"></label><label class="ch">Identifiant, s'il n'est pas l'adresse<input id="bi" value="${e(b.identifiant === b.adresse ? '' : b.identifiant)}" autocomplete="off"></label></div>
  <p class="regle" id="baide" ${AIDE[f] ? '' : 'hidden'}>${AIDE[f] ?? ''}</p><label class="ch">Mot de passe<input id="bm" type="password" ${b.pret ? 'placeholder="Inchangé"' : 'required'} autocomplete="new-password"></label><label class="coche"><input id="bc" type="checkbox" ${b.copie ? 'checked' : ''}>Recevoir une copie de chaque envoi</label><p class="faute" role="alert"></p><button class="btn p">Envoyer un essai et enregistrer</button></form>`;
};

/* Le papier, à partir du même contenu que le PDF */
const texte = (p) => `<p>${p.map((m) => (m.gras ? `<strong>${e(m.t)}</strong>` : e(m.t))).join('')}</p>`;
export function papier(d) {
  const c = d.contenu, lignes = (l) => l.map((x, i) => (i ? e(x) : `<strong>${e(x)}</strong>`)).join('<br>');
  return `<article class="papier"><div class="exp">${lignes(c.expediteur)}</div><div class="dest">${lignes(c.destinataire)}</div><h4>${e(c.titre)}</h4><p>${e(c.reference)}</p>${c.avant.map(texte).join('')}
  <table>${c.tableau.map((r) => `<tr class="${r.total ? 'tot' : ''}"><td>${e(r.libelle)}</td><td class="n">${e(r.valeur)}</td></tr>`).join('')}</table>${(c.apres ?? []).map(texte).join('')}
  <div class="sign"><p>${e(c.lieu)}<br>${e(c.signataire)}<span class="sig">${c.signature ? `<img src="/api/signature?nom=${encodeURIComponent(c.signature)}" alt="Signature">` : e(c.gerant)}</span></p>${c.tampon ? `<div class="tampon ${c.tampon.partiel ? 'par' : ''}">${e(c.tampon.texte)}<small>${e(c.tampon.date)}</small></div>` : ''}</div>${d.annule ? '<div class="brou barre">Annulé</div>' : c.brouillon ? '<div class="brou">Pas encore payé</div>' : ''}${c.pied ? `<p class="pied">${e(c.pied)}</p>` : ''}</article>`;
}

/* À droite d'un document */
export const mentions = (d) => `<details><summary>${d.contenu.mentions.length} mentions vérifiées</summary><ul class="ment">${d.contenu.mentions.map((m) => `<li>${e(m)}</li>`).join('')}</ul></details>`;

export function fige(d) {
  const x = d.envois?.at(-1);
  const t = d.annule ? `Annulé le ${jc(d.annule)}. Ce document ne compte plus, il reste ici pour mémoire.`
    : `${x ? `Envoyé le ${jc(x.date)}${x.a ? ` à ${e(x.a)}` : ''}` : `PDF récupéré le ${jc(d.date)}`}. Ce document est figé : changer le loyer ou le locataire ne le modifie pas.`;
  return `<p class="fige">${IC.cadenas}<span>${t}</span></p>`;
}

export function envoi(V, l, d, fait) {
  if (!fait && V.manque.length) return `<h4>Envoyer ${NOM[d.genre]}</h4><p class="regle">Il manque ${e(V.manque.join(', '))}, à remplir une seule fois.</p><button class="btn p" data-act="ec" data-v="sci">Remplir « La SCI »</button>`;
  const mail = l && l.mail && l.accord, deja = d.envois?.length;
  return `${fait ? '' : `<h4>Envoyer ${NOM[d.genre]}</h4>`}<div class="pile">${d.annule || !l ? '' : mail ? `<button class="btn ${deja ? '' : 'p'}" data-act="rediger">${deja ? 'Envoyer à nouveau' : `Envoyer à ${e(l.mail)}`}</button>`
    : `<form id="fmail"><p class="sous" style="margin-bottom:8px">Avec le mail du locataire, Bailio l'envoie directement.</p><label class="ch">Mail du locataire<input id="mm" type="email" required value="${e(l.mail)}" placeholder="nom@exemple.fr"></label><label class="coche"><input id="ma" type="checkbox" required>Le locataire accepte de recevoir ses documents par mail</label><p class="faute" role="alert"></p><button class="btn">Enregistrer le mail</button></form>`}
  <button class="btn ${mail || fait ? '' : 'p'}" data-act="pdf">Récupérer le PDF</button>${fait ? '' : "<p class=\"sous\">Le PDF va dans Téléchargements, à joindre à un mail ou à imprimer.</p>"}</div>`;
}

export const defaire = (d) => (d.annule ? '' : `<button class="lien" data-act="annulerdoc">Fait par erreur ? Annuler ${NOM[d.genre]}</button>`);

export function redaction(V, l, d) {
  if (!V.envoi.pret) return '<h4>Envoi par mail</h4><p class="regle">La boîte mail de la SCI n\'est pas encore réglée. C\'est à faire une seule fois.</p><div class="pile"><button class="btn p" data-act="versboite">Régler la boîte mail</button><button class="btn" data-act="retour">Retour</button></div>';
  const m = d.mois ? mois(d.mois) : '', q = d.genre === 'courrier', nom = d.genre === 'recu' ? 'le reçu de paiement partiel' : 'la quittance de loyer';
  const objet = q ? d.contenu.titre.split(' : ')[0] : `${maj(nom.slice(3))} ${/^[ao]/.test(m) ? "d'" : 'de '}${m}`;
  const corps = q ? `Bonjour,\n\nVeuillez trouver ci-joint le courrier concernant la ${objet[0].toLowerCase()}${objet.slice(1)}.` : `Bonjour,\n\nVeuillez trouver ci-joint ${nom} ${/^[ao]/.test(m) ? "d'" : 'de '}${m}, pour un montant de ${eur(d.montant)}${d.tva ? `, dont ${eur(d.tva)} de TVA` : ''}.`;
  return `<form id="fenvoi"><h4>Relire et envoyer</h4><p class="sous" style="margin-bottom:12px">À ${e(l.mail)}, avec le PDF joint.</p><label class="ch">Objet<input id="eo" required maxlength="200" value="${e(objet)}"></label><label class="ch">Message<textarea id="et" required>${e(`${corps}\n\nCordialement,\n${V.sci.gerant}\n${V.sci.nom}`)}</textarea></label><p class="faute" role="alert"></p><div class="pile"><button class="btn p">Envoyer maintenant</button><button class="btn" type="button" data-act="retour">Retour</button></div></form>`;
}

export function coteCase(V, l, m, d, fait) {
  const c = l.cases[m], reste = c.du - c.recu, q = c.quittance;
  return `${q ? fige(d) + envoi(V, l, d, true) : `<span class="etat c-${c.etat}">${ETAT[c.etat]}</span>`}
  ${!q && reste > 0 ? `<form id="fp"><h4>${c.recu ? 'Enregistrer le solde' : 'Enregistrer le paiement'}</h4><label class="ch">Montant reçu<input id="fm" inputmode="decimal" required value="${champ(reste)}"></label>${c.tva ? `<p class="sous" style="margin-bottom:12px">Dû pour le mois : ${eur(c.du)} TTC, dont TVA ${eur(c.tva)}.</p>` : ''}<div class="duo"><label class="ch">Reçu le<input id="fd" type="date" required max="${V.jour}" value="${V.jour}"></label><label class="ch">Moyen<select id="fv">${V.moyens.map((x) => `<option>${x}</option>`).join('')}</select></label></div><p class="faute" role="alert"></p><button class="btn ${c.recu ? '' : 'p'}">Enregistrer</button></form>` : ''}
  ${!q && c.recu ? (fait ? `<h4>Reçu ${d.numero}</h4>${fige(d)}` : '') + envoi(V, l, d, fait) : ''}
  ${c.paiements.length ? `<h4>Paiements</h4>${c.paiements.map((p) => `<div class="vers"><span>${jc(p.date)}, ${e(p.moyen)}</span><strong class="n">${eur(p.montant)}${c.tva ? `<small class="tva">TVA ${eur(Math.round((p.montant * c.tva) / c.du))}</small>` : ''}</strong>${q ? '' : `<button class="ic" data-act="oter" data-i="${p.id}" aria-label="Supprimer ce paiement" title="Supprimer ce paiement">${IC.corbeille}</button>`}</div>`).join('')}` : ''}${d.contenu.brouillon ? '' : mentions(d)}${fait ? defaire(d) : ''}`;
}

export function coteTaxe(l, an, t) {
  const com = l.bail === 'commercial', ch = (k, lab, v) => `<label class="ch">${lab}<input data-tf="${k}" inputmode="decimal" value="${v}"></label>`;
  return `<p class="regle">${com ? "Bail commercial : la taxe foncière et les ordures ménagères se demandent seulement si le bail l'écrit." : "Bail d'habitation : la taxe foncière reste à la charge de la SCI. Seule la taxe d'ordures ménagères peut être demandée, sans les frais de gestion."}</p>
  ${com ? `<label class="coche"><input type="checkbox" data-tf="clause" ${t.clause ? 'checked' : ''}>Le bail met ces taxes à la charge du locataire</label><label class="coche"><input type="checkbox" data-tf="clauseFrais" ${t.clauseFrais ? 'checked' : ''}>Le bail y ajoute les frais de gestion</label>` : ''}
  <h4>Montants de l'avis ${an}</h4><div class="duo">${com ? ch('fonciere', 'Taxe foncière', champ(t.fonciere)) : ''}${ch('ordures', 'Ordures ménagères', champ(t.ordures))}${com ? ch('frais', 'Frais de gestion', champ(t.frais)) : ''}${ch('part', 'Part du bien (%)', champ(t.part))}${ch('mois', "Mois d'occupation", t.mois)}${ch('verse', l.taux.length ? 'Déjà versé (TTC)' : 'Déjà versé', champ(t.verse))}<label class="ch">À payer avant<input type="date" data-tf="avant" value="${t.avant}"></label></div><p class="faute" id="tff" role="alert"></p><div id="tfb"></div>`;
}

/* Fiche d'une ligne */
export const choix = (a, b, sel) => { let h = ''; for (let m = a; m <= b; m = decale(m, 1)) h += `<option value="${m}" ${m === sel ? 'selected' : ''}>${maj(mois(m))}</option>`; return h; };
const champs = (l) => `<label class="ch">Locataire<input id="il" required value="${e(l.locataire)}" placeholder="Mme Prénom Nom" autocomplete="off"></label><div class="duo"><label class="ch">Bien<input id="ib" required value="${e(l.bien)}" placeholder="Appartement T2" autocomplete="off"></label><label class="ch">Bail<select id="it">${Object.entries(BAIL).map(([k, v]) => `<option value="${k}" ${k === l.bail ? 'selected' : ''}>${v}</option>`).join('')}</select></label></div><label class="ch">Adresse du bien<input id="ia" required value="${e(l.adresse)}" placeholder="Rue, code postal et ville" autocomplete="off"></label><label class="ch">Mail (facultatif)<input id="im" type="email" value="${e(l.mail)}" autocomplete="off"></label><label class="coche"><input id="ix" type="checkbox" ${l.accord ? 'checked' : ''}>Accepte de recevoir ses documents par mail</label><label class="ch">Loyer attendu le (jour du mois)<input id="ie" type="number" min="1" max="28" required value="${l.echeance}"></label>`;

export function frise(l, nv) {
  const P = [...l.loyers.filter((x) => x.mois !== nv?.mois), ...(nv ? [{ ...nv, neuf: true }] : [])].sort((a, b) => a.mois.localeCompare(b.mois));
  const avec = (x, i) => { const ht = (x.loyer || 0) + (x.charges || 0), t = tauxDe(l.taux, P[i + 1] ? decale(P[i + 1].mois, -1) : '9999'), v = Math.round((ht * t) / 10000); return `<strong>${eur(ht + v)}</strong>${t ? `<small class="tva">dont TVA ${eur(v)}</small>` : ''}`; };
  return P.map((x, i) => `<div class="${x.neuf ? 'neuf' : ''}" style="flex:${x.quittances || 6} 1 0">${avec(x, i)}dès ${mois(x.mois)}<br>${x.neuf ? 'nouveau loyer' : x.quittances ? `${s(x.quittances, 'quittance')} figée${x.quittances > 1 ? 's' : ''}` : x.retirable ? `<button class="lien" data-act="oterl" data-m="${x.mois}">Retirer</button>` : 'aucune quittance'}</div>`).join('');
}

export function fiche(V, l) {
  const suivant = decale(V.mois, 1), m = l.libre > suivant ? l.libre : suivant, x = l.loyers.filter((y) => y.mois <= m).at(-1) ?? l.loyers[0], loin = decale(m, 24);
  const fin = [l.libre > l.depuis ? decale(l.libre, -1) : l.depuis, l.fin && l.fin > loin ? l.fin : loin];
  return `<div class="fiche"><div><h4>Loyer dans le temps</h4><div class="frise" id="fr">${frise(l)}</div>
  <form id="fl"><div class="duo"><label class="ch">Nouveau loyer hors charges<input id="lh" inputmode="decimal" required value="${champ(x.loyer)}"></label><label class="ch">Charges<input id="lc" inputmode="decimal" required value="${champ(x.charges)}"></label></div><p class="sous" id="ltva" style="margin-bottom:12px">${ligneTva(l.taux, m, x.loyer + x.charges)}</p><label class="ch">À partir de<select id="lm">${choix(l.libre, loin, m)}</select></label><p class="sous" style="margin-bottom:12px">${l.libre > l.depuis ? `Le choix commence en ${mois(l.libre)} : les mois d'avant ont déjà leur quittance.` : 'Aucune quittance faite : le premier loyer peut encore se corriger.'}</p><p class="faute" role="alert"></p><button class="btn p">Enregistrer ce loyer</button></form></div>
  <div><h4>Locataire et bien</h4><form id="fi">${champs(l)}<label class="ch">Dernier mois de location<select id="if"><option value="">Toujours en place</option>${choix(fin[0], fin[1], l.fin)}</select></label><p class="faute" role="alert"></p><button class="btn">Enregistrer la fiche</button></form>
  <div class="zone"><button class="btn rouge" data-act="suppr" data-l="${l.id}">Supprimer la ligne</button></div></div></div>`;
}

export const ajout = (V) => `<form id="fi">${champs({ locataire: '', bien: '', adresse: '', mail: '', bail: 'vide', echeance: 5 })}<div class="duo"><label class="ch">Loyer hors charges<input id="ih" inputmode="decimal" required></label><label class="ch">Charges<input id="ic" inputmode="decimal" value="0" required></label></div><p class="sous" id="atva" style="margin-bottom:12px"></p><label class="ch">Premier mois à suivre dans Bailio<select id="ip">${choix(decale(V.mois, -36), decale(V.mois, 12), V.mois)}</select></label><p class="faute" role="alert"></p><button class="btn p" style="width:100%">Ajouter la ligne</button></form>`;

export function suppression(V, l) {
  const n = Object.values(l.cases).filter((c) => c.recu).length, q = V.documents.filter((d) => d.ligne === l.id).length;
  return `<p><strong>${e(l.locataire)}</strong>, ${e(l.bien)}</p><p style="margin-block:12px">${n ? `Ses paiements (${s(n, 'mois').replace('moiss', 'mois')}) disparaissent du tableau, toutes années comprises.` : 'Aucun paiement enregistré sur cette ligne.'}${q ? ` Ses documents (${q}) restent dans « Documents envoyés ».` : ''}</p>${n ? '<p class="regle">Le locataire est parti ? Indiquer plutôt son dernier mois : la ligne et son historique restent.</p>' : ''}<div class="pile"><button class="btn rouge p" data-act="supprok" data-l="${l.id}">Supprimer la ligne</button>${n ? `<button class="btn" data-act="ligne" data-l="${l.id}">Indiquer son dernier mois</button>` : ''}<button class="btn" data-act="fermer">Garder la ligne</button></div>`;
}
