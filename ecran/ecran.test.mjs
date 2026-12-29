// Essais de bout en bout : le vrai programme, sa vraie page, un petit serveur de mail chiffré.
// BAILIO : chemin du programme construit pour Linux. IMAGES : dossier où garder les captures (facultatif).
// MOUVEMENT=1 : tous les parcours avec les animations, comme chez la plupart des gens.
import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { after, before, describe, test } from 'node:test';
import tls from 'node:tls';
import { chromium } from 'playwright';

const BAILIO = path.resolve(process.env.BAILIO ?? 'dist/bailio'), IMAGES = process.env.IMAGES, MOUVEMENT = !!process.env.MOUVEMENT;
const racine = fs.mkdtempSync(path.join(os.tmpdir(), 'bailio-'));
const plat = (s) => s.replace(/[\u00a0\u202f]/g, ' ');
const ouverts = new Set();
let nav, smtp;

before(async () => {
  execFileSync('openssl', ['req', '-x509', '-newkey', 'rsa:2048', '-nodes', '-days', '2', '-subj', '/CN=localhost', '-addext', 'subjectAltName=DNS:localhost', '-keyout', `${racine}/cle.pem`, '-out', `${racine}/cert.pem`], { stdio: 'ignore' });
  smtp = await serveurMail();
  nav = await chromium.launch();
});
after(async () => { ouverts.forEach((p) => p.kill('SIGKILL')); await nav?.close(); smtp?.close(); });

/** Serveur d'envoi minimal : port chiffré, identifiant « sci@exemple.fr », mot de passe « bon ». */
async function serveurMail() {
  const recus = [];
  const s = tls.createServer({ key: fs.readFileSync(`${racine}/cle.pem`), cert: fs.readFileSync(`${racine}/cert.pem`) }, (c) => {
    let tampon = '', corps = null, a = [];
    c.on('error', () => {});
    c.write('220 essai\r\n');
    c.on('data', (d) => {
      tampon += d;
      for (let i; (i = tampon.indexOf('\r\n')) >= 0;) {
        const l = tampon.slice(0, i);
        tampon = tampon.slice(i + 2);
        if (corps) {
          if (l === '.') { recus.push({ a, corps: corps.join('\n') }); corps = null; a = []; c.write('250 ok\r\n'); } else corps.push(l);
        } else if (/^EHLO/.test(l)) c.write('250-essai\r\n250 AUTH PLAIN\r\n');
        else if (/^AUTH PLAIN/.test(l)) c.write(Buffer.from(l.slice(11), 'base64').toString() === '\0sci@exemple.fr\0bon' ? '235 ok\r\n' : '535 non\r\n');
        else if (/^RCPT/.test(l)) { a.push(l.match(/<(.*?)>/)[1]); c.write('250 ok\r\n'); } else if (l === 'DATA') { corps = []; c.write('354 ok\r\n'); } else if (l === 'QUIT') c.end('221 ok\r\n');
        else c.write('250 ok\r\n');
      }
    });
  });
  // 465 : le port où Bailio chiffre dès la connexion
  await new Promise((ok, non) => s.once('error', non).listen(465, 'localhost', ok));
  return { recus, close: () => s.close() };
}

async function lance(nom, { exemple = true, dossier, largeur = 1320, hauteur = 860, fichier = '', ...page } = {}) {
  const base = path.join(racine, nom), donnees = dossier ?? path.join(base, 'Données Bailio'), tel = path.join(base, 'Téléchargements'), adresse = path.join(base, 'adresse');
  fs.mkdirSync(base, { recursive: true });
  const p = spawn(BAILIO, ['-donnees', donnees, '-adresse', adresse, '-jour', '2026-12-28', ...(exemple ? ['-exemple'] : [])], { env: { ...process.env, BAILIO_TELECHARGEMENTS: tel, BAILIO_FICHIER: fichier, SSL_CERT_FILE: `${racine}/cert.pem` }, stdio: 'inherit' });
  ouverts.add(p);
  for (let i = 0; !fs.existsSync(adresse); i++) { assert.ok(i < 200, 'Bailio ne démarre pas'); await new Promise((f) => setTimeout(f, 25)); }
  const url = fs.readFileSync(adresse, 'utf8'), ctx = await nav.newContext({ viewport: { width: largeur, height: hauteur }, locale: 'fr-FR', reducedMotion: MOUVEMENT ? 'no-preference' : 'reduce', ...page }), w = await ctx.newPage(), fautes = [];
  w.setDefaultTimeout(6000);
  w.on('pageerror', (e) => fautes.push(e.message));
  w.on('console', (m) => { if (m.type() === 'error' && !/422/.test(m.text())) fautes.push(m.text()); });
  // Journal des gestes et des demandes, montré quand un essai échoue
  await w.addInitScript(() => {
    const j = window.journal = [], note = (...x) => { j.push([Math.round(performance.now()), ...x].join(' ')); if (j.length > 30) j.shift(); }, f = window.fetch;
    for (const k of ['pointerdown', 'pointerup', 'click', 'submit', 'invalid', 'close']) document.addEventListener(k, (e) => note(k, e.target.tagName, e.target.id || e.target.dataset?.act || '', e.clientX ?? '', e.clientY ?? ''), true);
    window.fetch = (...a) => { note('demande', a[0]); return f(...a).finally(() => note('réponse', a[0])); };
  });
  await w.goto(url);
  await w.waitForSelector('main h2, .an');
  const t = {
    w, donnees, tel, url,
    clic: (s) => w.locator(s).first().click(),
    dit: (s, r) => t.quand(([s, r]) => new RegExp(r).test(document.querySelector(s)?.innerText.replace(/[\u00a0\u202f]/g, ' ')), [s, r.source]),
    voit: (texte) => t.quand((x) => document.body.innerText.replace(/[\u00a0\u202f]/g, ' ').includes(x), texte),
    // Sans `waitForFunction`, qui évalue du texte : la page l'interdit
    quand: async (f, x) => {
      for (const fin = Date.now() + 6000; !(await w.evaluate(f, x));) {
        if (Date.now() > fin) assert.fail(`« ${x} » n'apparaît pas :\n${plat(await w.evaluate(() => (document.querySelector('dialog[open]') ?? document.body).innerText)).slice(-1200)}\nJournal :\n${(await w.evaluate(() => window.journal)).join('\n')}`);
        await new Promise((r) => setTimeout(r, 40));
      }
    },
    json: () => JSON.parse(fs.readFileSync(path.join(donnees, 'bailio.json'), 'utf8')),
    image: async (n) => {
      // Une fois les mouvements finis : le tampon qui tombe dépasse un instant
      await t.quand(() => !document.getAnimations().some((x) => x.playState === 'running' && x.effect.getComputedTiming().endTime !== Infinity), 'mouvements finis');
      const large = await w.evaluate(() => Math.max(document.documentElement.scrollWidth - innerWidth, document.querySelector('dialog').scrollWidth - document.querySelector('dialog').clientWidth));
      assert.ok(large <= 0, `${nom} ${n} : déborde de ${large} px`);
      if (IMAGES) await w.screenshot({ path: path.join(IMAGES, `${nom}-${n}.png`) });
    },
    async fin() { assert.deepEqual(fautes, []); await ctx.close(); p.kill('SIGINT'); },
  };
  return t;
}
const regleBoite = async (t, mot = 'bon') => {
  await t.w.fill('#ba', 'sci@exemple.fr');
  await t.w.selectOption('#bf', 'autre');
  await t.w.fill('#bs', 'localhost');
  await t.w.fill('#bm', mot);
  await t.clic('#fboite .btn');
};

describe('Bailio', { concurrency: 4 }, () => {
  test('loyer en retard : paiement, relecture, envoi par mail', async () => {
    const t = await lance('envoi');
    await t.image('01-tableau');
    await t.dit('[data-c="4|2026-12"]', /1 025\s+retard/);
    await t.clic('[data-c="4|2026-12"]');
    await t.voit('Pas encore payé');
    await t.image('02-retard');
    await t.w.fill('#fm', '2000');
    await t.clic('#fp .btn');
    await t.voit('compris entre 0,01 € et 1 025,00 €');
    await t.w.fill('#fm', '1 025,00');
    await t.clic('#fp .btn');
    await t.voit('Reçu le 28 décembre 2026, par virement');
    await t.image('03-paye');
    assert.match(await t.w.getAttribute('[data-c="4|2026-12"]', 'class'), /c-paye.*env/);
    await t.clic('dialog [data-act=rediger]');
    await t.voit("n'est pas encore réglée");
    await t.clic('[data-act=versboite]');
    assert.equal(await t.w.evaluate(() => document.activeElement.id), 'ba', 'le premier champ est prêt à recevoir la saisie');
    await regleBoite(t, 'faux');
    await t.voit("refuse l'identifiant ou le mot de passe");
    await t.image('04-boite');
    await regleBoite(t);
    await t.voit('Les documents partent de sci@exemple.fr');
    assert.ok(!fs.readFileSync(path.join(t.donnees, 'bailio.json'), 'utf8').includes('"bon"'), 'mot de passe en clair');
    await t.clic('nav [data-v=annee]');
    await t.clic('[data-c="4|2026-12"]');
    await t.clic('dialog [data-act=rediger]');
    await t.image('05-relire');
    assert.match(plat(await t.w.inputValue('#et')), /la quittance de loyer de décembre 2026, pour un montant de 1 025,00 €/);
    await t.w.fill('#eo', 'Votre quittance');
    await t.w.dblclick('#fenvoi .btn.p');
    await t.voit('Envoyé à famille.petit@exemple.fr');
    const m = smtp.recus.filter((x) => x.a.includes('famille.petit@exemple.fr'));
    assert.equal(m.length, 1, 'un double clic envoie une seule fois');
    assert.deepEqual(m[0].a, ['famille.petit@exemple.fr', 'sci@exemple.fr']);
    assert.match(m[0].corps, /Subject: Votre quittance/);
    assert.match(m[0].corps, /Quittance-2026-12-Petit\.pdf/);
    assert.match(m[0].corps, /JVBERi0/);
    const d = t.json().documents.at(-1);
    assert.deepEqual([d.numero, d.mode, d.envois], ['Q-2026-12-4', 'Mail', [{ date: '2026-12-28', a: 'famille.petit@exemple.fr' }]]);
    assert.ok(fs.readFileSync(path.join(t.donnees, 'Documents/2026/Q-2026-12-4.pdf')).subarray(0, 5).equals(Buffer.from('%PDF-')));
    await t.clic('[data-c="4|2026-12"]');
    await t.voit('Envoyé le 28/12/2026 à famille.petit@exemple.fr');
    await t.image('06-fige');
    await t.fin();
  });

  test('reçu partiel sans mail : PDF, mail ajouté, solde puis quittance', async () => {
    const t = await lance('partiel');
    await t.clic('[data-c="2|2026-12"]');
    await t.voit('Reçu de paiement partiel');
    await t.voit('Reste à payer');
    await t.image('01-recu');
    await t.clic('dialog [data-act=pdf]');
    await t.voit('Recu-2026-12-Ines-Garnier.pdf est dans Téléchargements');
    assert.ok(fs.existsSync(path.join(t.tel, 'Recu-2026-12-Ines-Garnier.pdf')));
    await t.w.fill('#mm', 'ines@exemple.fr');
    await t.w.check('#ma');
    await t.clic('#fmail .btn');
    await t.voit('Envoyer à ines@exemple.fr');
    await t.clic('#fp .btn');
    await t.voit('Quittance de loyer');
    await t.voit('Cette quittance annule les reçus');
    await t.clic('dialog [data-act=pdf]');
    await t.voit('Quittance-2026-12-Ines-Garnier.pdf est dans Téléchargements');
    assert.equal(await t.w.locator('dialog [data-act=oter]').count(), 0, 'plus de correction une fois la quittance faite');
    // Erreur : la quittance s'annule, le paiement se corrige, et « Annuler » répare un geste de trop
    await t.clic('[data-act=annulerdoc]');
    await t.image('02-annuler');
    await t.clic('[data-act=annulerok]');
    await t.voit('Document annulé');
    await t.w.locator('dialog [data-act=oter]').nth(1).click();
    await t.voit('Paiement supprimé');
    assert.equal(t.json().paiements.filter((p) => p.ligne === 2 && p.mois === '2026-12').length, 1);
    await t.clic('#toast [data-act=annuler]');
    await t.voit('Quittance de loyer');
    assert.equal(t.json().paiements.filter((p) => p.ligne === 2 && p.mois === '2026-12').length, 2);
    await t.fin();
  });

  test('TVA réglée dans la SCI : lignes sur la quittance, le tableau et la saisie', async () => {
    const t = await lance('tva'), avant = JSON.stringify(t.json().documents);
    await t.clic('nav [data-v=sci]');
    await t.clic('#ftva .btn');
    await t.voit('Le numéro de TVA manque');
    await t.w.fill('#vn', 'FR 40 900 000 000');
    await t.w.selectOption('#vm', '2026-12');
    await t.clic('#ftva .btn');
    await t.voit('TVA 20 % dès décembre 2026');
    await t.image('01-reglage');
    await t.clic('nav [data-v=annee]');
    // La quittance de décembre du local était faite : elle ne change pas. L'habitation n'a pas de TVA.
    assert.equal(JSON.stringify(t.json().documents), avant);
    await t.clic('[data-c="4|2026-12"]');
    assert.ok(!plat(await t.w.locator('.papier').innerText()).includes('TVA'));
    await t.clic('dialog [data-act=fermer]');
    // Novembre 2026 fait, janvier 2027 à venir
    await t.clic('[data-act=an][data-v="1"]');
    await t.clic('[data-c="3|2027-01"]');
    await t.dit('.papier', /Total hors taxes\s+1 240,00 €\s+TVA 20 %\s+248,00 €\s+Total TTC pour janvier 2027\s+1 488,00 €/);
    await t.voit('Dû pour le mois : 1 488,00 € TTC, dont TVA 248,00 €');
    await t.voit('TVA intracommunautaire : FR40900000000');
    await t.image('02-brouillon');
    await t.clic('#fp .btn');
    await t.voit('Quittance de loyer');
    await t.voit('TVA 248,00 €');
    await t.image('03-quittance');
    await t.clic('dialog [data-act=pdf]');
    await t.voit('est dans Téléchargements');
    await t.clic('dialog [data-act=fermer]');
    await t.dit('.an tfoot tr.tva', /dont TVA\s+248/);
    await t.image('04-tableau');
    await t.clic('[data-r="3"] .lig');
    await t.dit('#ltva', /TVA 20 % : 248,00 €, total TTC 1 488,00 €/);
    await t.w.fill('#lh', '1200');
    await t.dit('#ltva', /258,00 €, total TTC 1 548,00 €/);
    await t.image('05-loyer');
    await t.clic('dialog [data-act=fermer]');
    await t.clic('nav [data-v=docs]');
    await t.voit('dont TVA');
    await t.image('06-documents');
    await t.clic('nav [data-v=mois]');
    await t.image('07-mois');
    await t.clic('nav [data-v=annee]');
    await t.clic('.plus');
    await t.w.selectOption('#it', 'commercial');
    await t.w.fill('#ih', '500');
    await t.dit('#atva', /TVA 20 % : 100,00 €, total TTC 600,00 €/);
    await t.clic('dialog [data-act=fermer]');
    // En fenêtre étroite, rien ne déborde avec les montants de TVA
    await t.w.setViewportSize({ width: 412, height: 915 });
    for (const [n, v] of [['08', 'annee'], ['09', 'sci'], ['10', 'docs'], ['11', 'mois']]) { await t.clic(`nav [data-v=${v}]`); await t.image(`${n}-etroit`); }
    await t.clic('nav [data-v=annee]');
    await t.clic('[data-c="3|2027-01"]');
    await t.image('12-etroit-quittance');
    await t.fin();
  });

  test('un nouveau loyer ne touche pas les quittances faites', async () => {
    const t = await lance('loyer'), avant = JSON.stringify(t.json().documents);
    await t.clic('[data-r="1"] .lig');
    await t.voit('18 quittances figées');
    await t.w.fill('#lh', 'abc');
    await t.clic('#fl .btn');
    await t.voit("n'est pas un montant");
    await t.w.fill('#lh', '725');
    await t.dit('#fr .neuf', /785,00 €\s*dès janvier 2027/);
    await t.image('01-loyer');
    assert.equal(await t.w.locator('#lm option').first().getAttribute('value'), '2026-12');
    await t.clic('#fl .btn');
    await t.voit('785,00 € dès janvier 2027');
    await t.clic('dialog [data-act=fermer]');
    assert.equal(JSON.stringify(t.json().documents), avant);
    await t.clic('[data-c="1|2026-11"]');
    await t.dit('.papier .tot', /772,00 €/);
    await t.clic('dialog [data-g="1"]');
    await t.voit('M. Karim Lefort, décembre 2026');
    await t.clic('dialog [data-act=fermer]');
    await t.clic('[data-act=an][data-v="1"]');
    await t.dit('[data-c="1|2027-01"]', /785/);
    await t.image('02-2027');
    await t.clic('[data-r="1"] .lig');
    await t.clic('[data-act=oterl]');
    await t.voit('Loyer retiré');
    await t.clic('#toast [data-act=annuler]');
    await t.quand(() => document.querySelector('#toast').hidden, 'retour en arrière fait');
    assert.equal(t.json().lignes[0].loyers.length, 3);
    await t.fin();
  });

  test('ajouter, supprimer, remettre une ligne', async () => {
    const t = await lance('lignes');
    await t.clic('.plus');
    await t.w.fill('#il', 'Mme <b>Léa</b> Morel');
    await t.w.fill('#ib', 'Garage');
    await t.w.fill('#ia', '14 rue des Tilleuls, 38999 Saint-Aubry');
    await t.w.fill('#ih', '85');
    await t.image('01-ajout');
    await t.clic('#fi .btn');
    await t.voit('Mme <b>Léa</b> Morel');
    assert.equal(await t.w.locator('[data-r]').count(), 5);
    await t.image('02-ajoutee');
    await t.clic('[data-r="3"] [data-act=suppr]');
    await t.voit('Le locataire est parti ?');
    await t.image('03-supprimer');
    await t.clic('[data-act=supprok]');
    await t.voit("Ligne Le Fournil d'Anna supprimée");
    assert.equal(await t.w.locator('[data-r]').count(), 4);
    await t.clic('nav [data-v=docs]');
    await t.w.fill('#q', 'fournil');
    await t.voit('25 documents');
    await t.clic('#toast [data-act=annuler]');
    await t.clic('nav [data-v=annee]');
    await t.quand((n) => document.querySelectorAll('[data-r]').length === n, 5);
    await t.clic('[data-r="4"] .lig');
    await t.w.selectOption('#if', '2026-11');
    await t.clic('#fi .btn');
    await t.voit('Fiche de M. et Mme Petit enregistrée');
    assert.equal(await t.w.locator('[data-c="4|2026-12"]').count(), 0);
    await t.fin();
  });

  test('taxe foncière : ce que la loi permet, selon le bail', async () => {
    const t = await lance('taxe');
    await t.clic('[data-c="1|tf2026"]');
    await t.voit('la taxe foncière reste à la charge de la SCI');
    assert.equal(await t.w.locator('[data-tf=fonciere],[data-tf=frais]').count(), 0);
    await t.dit('.papier .tot', /148,00 €/);
    await t.image('01-habitation');
    await t.clic('dialog [data-act=fermer]');
    await t.clic('[data-c="3|tf2026"]');
    await t.dit('.papier .tot', /443,00 €/);
    await t.w.fill('[data-tf=verse]', '1300,50');
    await t.voit('342,50 €');
    await t.w.fill('[data-tf=verse]', 'x');
    await t.voit('Un montant ne se lit pas');
    await t.w.fill('[data-tf=verse]', '1300');
    await t.w.uncheck('[data-tf=clause]');
    await t.voit('Rien à demander.');
    assert.equal(await t.w.locator('dialog [data-act=pdf]').count(), 0);
    await t.w.check('[data-tf=clause]');
    await t.voit('343,00 €');
    await t.image('02-commerce');
    await t.clic('dialog [data-act=pdf]');
    await t.voit('Taxe-fonciere-2026-Le-Fournil-d-Anna.pdf est dans Téléchargements');
    await t.voit('Refaire ce courrier');
    await t.clic('dialog [data-act=fermer]');
    await t.dit('[data-c="3|tf2026"]', /343\s+fait/);
    await t.fin();
  });

  test('premier lancement, SCI, signature, sauvegarde et reprise', async () => {
    const t = await lance('debut', { exemple: false });
    await t.voit('Bienvenue dans Bailio');
    await t.image('01-debut');
    await t.clic('.debut [data-act=ajout]');
    await t.w.fill('#il', 'M. Paul Durand');
    await t.w.fill('#ib', 'Studio');
    await t.w.fill('#ia', '1 rue Neuve, 38999 Saint-Aubry');
    await t.w.fill('#ih', '400');
    await t.w.fill('#ic', '20,50');
    await t.clic('#fi .btn');
    await t.clic('.cel.c-retard');
    await t.clic('#fp .btn');
    await t.voit('Il manque le nom, le capital');
    await t.clic('dialog [data-v=sci]');
    for (const [k, v] of Object.entries({ nom: 'SCI du Lac', capital: '500 €', siege: '1 rue Neuve, 38999 Saint-Aubry', rcs: '900 000 001 RCS Saint-Aubry', ville: 'Saint-Aubry', gerant: 'Alix Martin' })) await t.w.fill(`#sci-${k}`, v);
    await t.w.press('#sci-gerant', 'Tab');
    await t.voit('Enregistré');
    for (let i = 0; t.json().sci.gerant !== 'Alix Martin'; i++) { assert.ok(i < 100, 'signataire enregistré'); await t.w.waitForTimeout(40); }
    await t.w.waitForTimeout(300);
    const png = await t.w.screenshot({ clip: { x: 0, y: 0, width: 200, height: 60 } });
    await t.w.setInputFiles('#fichier', { name: 'faux.png', mimeType: 'image/png', buffer: Buffer.from('pas une image') });
    await t.voit('doit être une image PNG ou JPEG');
    await t.w.setInputFiles('#fichier', { name: 'signature.png', mimeType: 'image/png', buffer: png });
    await t.voit('Signature enregistrée');
    await t.image('02-sci');
    await t.clic('[data-act=licences]');
    await t.voit('SIL OPEN FONT LICENSE');
    await t.clic('dialog [data-act=fermer]');
    await t.quand(() => !document.querySelector('dialog').open, 'fenêtre fermée');
    await t.clic('[data-act=copie]');
    await t.voit('Données copiées dans');
    await t.clic('nav [data-v=annee]');
    await t.clic('.cel.c-paye');
    await t.voit('420,50 €');
    await t.quand(() => document.querySelector('.sig img')?.naturalWidth > 0, 'image de signature');
    await t.clic('dialog [data-act=pdf]');
    await t.voit('Quittance-2026-12-Paul-Durand.pdf est dans Téléchargements');
    await t.fin();

    // La copie se reprend dans une installation neuve
    const n = await lance('reprise', { exemple: false, fichier: path.join(t.tel, 'Bailio-sauvegarde-2026-12-28.zip') });
    await n.clic('nav [data-v=sci]');
    await n.clic('[data-act=reprendre]');
    await n.clic('[data-act=reprendreok]');
    await n.voit('Données reprises de');
    assert.equal(await n.w.inputValue('#sci-nom'), 'SCI du Lac');
    assert.equal(n.json().lignes[0].locataire, 'M. Paul Durand');
    await n.fin();
  });

  test('ce mois-ci et documents', async () => {
    const t = await lance('mois');
    await t.clic('nav [data-v=mois]');
    await t.voit('Décembre 2026 : 2 loyers payés sur 4');
    await t.voit('Décembre 2026 en retard : 1 025,00 €, attendu le 5');
    await t.voit('4 courriers à préparer');
    await t.image('01-mois');
    await t.clic('nav [data-v=docs]');
    await t.voit('79 documents');
    await t.image('02-documents');
    await t.clic('[data-act=tout]');
    assert.equal(await t.w.locator('.stack tbody tr').count(), 79);
    await t.w.selectOption('#filtre', 'courrier');
    await t.voit('1 document');
    await t.clic('[data-act=ouvrir]');
    await t.voit('Taxe foncière 2025');
    await t.fin();
  });

  for (const [nom, o] of [['etroit', { largeur: 412, hauteur: 915 }], ['nuit', { colorScheme: 'dark' }], ['anime', { reducedMotion: 'no-preference' }]]) {
    test(`présentation : ${nom}`, async () => {
      const bouge = MOUVEMENT || nom === 'anime';
      const t = await lance(nom, o);
      if (nom === 'anime') { await t.w.waitForTimeout(700); if (IMAGES) await t.w.screenshot({ path: path.join(IMAGES, 'anime-00-ouverture.png') }); await t.w.waitForSelector('.splash', { state: 'detached' }); await t.w.waitForTimeout(900); }
      await t.image('01-tableau');
      await t.clic('[data-c="4|2026-12"]');
      await t.w.waitForTimeout(700);
      await t.clic('#fp .btn');
      await t.voit('par virement');
      await t.w.waitForTimeout(bouge ? 1400 : 50);
      await t.image('02-paye');
      await t.clic('dialog [data-act=pdf]');
      await t.voit('est dans Téléchargements');
      await t.w.waitForTimeout(bouge ? 1000 : 50);
      await t.clic('dialog [data-act=fermer]');
      await t.clic('[data-r="1"] .lig');
      await t.w.waitForTimeout(350);
      await t.image('03-fiche');
      await t.clic('dialog [data-act=fermer]');
      for (const v of ['mois', 'docs', 'sci']) { await t.clic(`nav [data-v=${v}]`); await t.w.waitForTimeout(bouge ? 1100 : 50); await t.image(`04-${v}`); }
      assert.equal(await t.w.locator('.vol,.fantome,.splash').count(), 0);
      await t.fin();
    });
  }

  // Ce qui ne finit jamais (fenêtre de Windows, programme lent, animation gelée) ne rend pas les boutons sourds
  const repond = async (t) => { for (const v of ['mois', 'annee']) { await t.clic(`nav [data-v=${v}]`); await t.quand((n) => document.querySelector('nav [aria-current]').dataset.v === n, v); } };
  const PAYE = 'main button.c-paye';

  test('clics : Windows ne rend pas la main', async () => {
    const t = await lance('sourd-windows');
    let copies = 0;
    await t.w.route('**/api/sauvegarde', () => { copies++; });
    await t.w.route('**/api/ouvrir', () => {});
    await t.clic('nav [data-v=sci]');
    await t.w.locator('[data-act=copie]').dblclick();
    await repond(t);
    await t.clic('nav [data-v=sci]');
    await t.w.waitForTimeout(1000);
    await t.clic('[data-act=copie]');
    await t.voit('déjà ouverte');
    assert.equal(copies, 1);
    await t.clic('nav [data-v=annee]');
    await t.clic(PAYE);
    await t.clic('dialog [data-act=pdf]');
    await t.clic('#toast [data-act=fichier]');
    await t.clic('dialog [data-act=fermer]');
    await repond(t);
    await t.fin();
  });

  test('clics : pendant un enregistrement lent, le clic suivant passe après', async () => {
    const t = await lance('lent');
    let n = 0;
    await t.clic('[data-r="3"] [data-act=suppr]');
    await t.clic('[data-act=supprok]');
    await t.voit('supprimée');
    await t.w.route('**/api/annuler', async (r) => { n++; await new Promise((f) => setTimeout(f, 600)); await r.continue(); });
    await t.w.locator('#toast [data-act=annuler]').dblclick();
    await t.clic('nav [data-v=docs]');
    await t.quand(() => document.querySelector('nav [aria-current]').dataset.v === 'docs');
    await t.clic('nav [data-v=annee]');
    assert.equal(await t.w.locator('[data-r]').count(), 4);
    assert.equal(n, 1);
    await t.fin();
  });

  test('clics : une fenêtre rouverte aussitôt garde ses gestes', async () => {
    const t = await lance('rouverte');
    await t.clic('[data-r="3"] [data-act=ligne]');
    await t.quand(() => document.querySelector('dialog').open);
    // La fermeture et l'ouverture suivante dans le même instant : l'annonce de fermeture arrive après
    await t.w.evaluate(() => {
      const d = document.querySelector('dialog');
      d.close();
      document.querySelector('[data-r="4"] [data-act=ligne]').click();
    });
    await t.w.waitForTimeout(200);
    await t.w.selectOption('#if', '2026-11');
    await t.clic('#fi .btn');
    await t.voit('Fiche de M. et Mme Petit enregistrée');
    await t.fin();
  });

  test('clics : une animation ne finit pas', async () => {
    const t = await lance('sourd-animation', { reducedMotion: 'no-preference' });
    await t.w.waitForSelector('.splash', { state: 'detached' });
    await t.w.evaluate(() => { const v = Element.prototype.animate; Element.prototype.animate = function (...a) { const x = v.apply(this, a); x.pause(); return x; }; });
    await t.clic(PAYE);
    await t.w.locator('dialog [data-act=fermer]').click({ force: true });
    await t.quand(() => !document.querySelector('dialog').open);
    await t.quand(() => { document.querySelector('nav [data-v=mois]').click(); return document.querySelector('nav [aria-current]').dataset.v === 'mois'; });
    await t.fin();
  });

  test('clics : le programme ne répond pas, un seul geste part', async () => {
    const t = await lance('sourd-programme');
    let n = 0;
    await t.w.clock.install();
    await t.w.route('**/api/paiement', () => { n++; });
    await t.clic('[data-c="4|2026-12"]');
    await t.w.locator('#fp .btn').dblclick({ force: true });
    await t.w.waitForTimeout(1100);
    await t.clic('dialog [data-act=fermer]');
    await t.voit('Un instant');
    assert.equal(n, 1);
    await t.w.clock.fastForward(31000);
    await t.voit("n'a pas répondu à temps");
    await t.clic('dialog [data-act=fermer]');
    await t.quand(() => !document.querySelector('dialog').open);
    await repond(t);
    await t.fin();
  });

  test('fermé aux autres : clé, origine, second lancement', async () => {
    const t = await lance('ferme'), u = new URL(t.url);
    for (const [but, r] of Object.entries({
      'sans clé': fetch(u.origin), 'mauvaise clé': fetch(`${u.origin}/?cle=x`), 'autre site': fetch(`${u.origin}/api/vue`, { headers: { Origin: 'https://exemple.com', Cookie: `bailio=${u.searchParams.get('cle')}` } }),
    })) assert.equal((await r).status, 403, but);
    const p = spawn(BAILIO, ['-donnees', t.donnees, '-adresse', path.join(racine, 'x')]);
    let dit = '';
    p.stderr.on('data', (d) => { dit += d; });
    assert.equal(await new Promise((f) => p.on('close', f)), 1);
    assert.match(dit, /déjà ouvert/);
    await t.fin();
  });
});
