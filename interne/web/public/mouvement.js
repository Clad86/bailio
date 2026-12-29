// Mouvements de Bailio. Tout passe par anime() : si Windows demande moins d'animations, rien ne bouge.
const calme = matchMedia('(prefers-reduced-motion:reduce)');
export const bouge = () => !calme.matches;
const reglage = () => document.documentElement.style.setProperty('--k', bouge() ? 1 : 0);
calme.addEventListener('change', reglage);
reglage();

export function anime(el, etapes, ms, { d = 0, e = 'cubic-bezier(.2,.8,.2,1)', f = 'backwards', n = 1 } = {}) {
  if (!el || !bouge()) return Promise.resolve();
  const fin = el.animate(etapes, { duration: ms, delay: d, easing: e, fill: f, iterations: n }).finished.catch(() => {});
  // Une fenêtre réduite ou cachée peut geler l'animation : la suite n'attend jamais plus que sa durée
  return n === Infinity ? fin : Promise.race([fin, new Promise((ok) => setTimeout(ok, d + ms * n + 400))]);
}

// Logo : la clé sort de derrière la maison, tourne, et la serrure s'éclaire
export const logo = (classe = '') => `<svg class="lg ${classe}" viewBox="0 0 64 64" aria-hidden="true"><rect class="l0" width="64" height="64" rx="14" fill="#27348b"/><g class="l3" fill="none" stroke="#ffe27a" stroke-width="6" stroke-linecap="round" stroke-linejoin="round"><path class="l4" d="M48 38v8M56 38v6"/><path d="M34 38h22"/></g><g class="l1"><path d="M10 31L23 18l13 13v15H10z" fill="#fff" stroke="#fff" stroke-width="3" stroke-linejoin="round"/><circle class="l2" cx="23" cy="35" r="5" fill="#27348b"/></g></svg>`;

export function tourne(svg, d = 0, n) {
  if (!svg) return;
  const b = '#27348b', j = '#ffe27a';
  anime(svg.querySelector('.l4'), [{ transform: 'scaleY(1)' }, { transform: 'scaleY(-1)' }, { transform: 'scaleY(1)' }], n ? 1100 : 620, { d, n, e: 'ease-in-out' });
  anime(svg.querySelector('.l2'), [{ fill: b }, { fill: j, transform: 'scale(1.35)', offset: .12 }, { fill: j, transform: 'scale(1.2)', offset: .72 }, { fill: b }], n ? 1100 : 900, { d: n ? d : d + 200, n, e: 'ease-in-out' });
}

function naissance(svg) {
  const q = (c) => svg.querySelector(c);
  anime(q('.l0'), [{ transform: 'scale(.5)', opacity: 0 }, { transform: 'none', opacity: 1 }], 320);
  anime(q('.l1'), [{ transform: 'translateY(-34px)', opacity: 0 }, { transform: 'translateY(0) scaleY(.86)', opacity: 1, offset: .6 }, { transform: 'translateY(-3px)', offset: .8 }, { transform: 'none' }], 560, { d: 180, e: 'ease-in' });
  anime(q('.l3'), [{ transform: 'translateX(-24px)', opacity: 0 }, { opacity: 1, offset: .2 }, { transform: 'none', opacity: 1 }], 380, { d: 720 });
  tourne(svg, 1150);
}

/** Ouverture : le logo se construit au centre, puis prend sa place dans le menu. Un clic la passe. */
export async function ouverture(place, ensuite) {
  if (!bouge()) return;
  const s = document.createElement('div');
  s.className = 'splash';
  s.innerHTML = `${logo('gros')}<b>${[...'Bailio'].map((c) => `<i>${c}</i>`).join('')}</b>`;
  document.body.append(s);
  const g = s.firstElementChild, fini = () => { s.remove(); place.style.visibility = ''; };
  place.style.visibility = 'hidden';
  s.onclick = fini;
  naissance(g);
  s.querySelectorAll('i').forEach((c, j) => anime(c, [{ opacity: 0, transform: 'translateX(-14px)' }, { opacity: 1, transform: 'none' }], 240, { d: 900 + j * 55 }));
  await anime(s, [{ opacity: 1 }, { opacity: 1 }], 2150);
  if (!s.isConnected) return;
  const a = g.getBoundingClientRect(), b = place.getBoundingClientRect(), fond = getComputedStyle(s).backgroundColor;
  anime(s.querySelector('b'), [{ opacity: 1 }, { opacity: 0 }], 180, { f: 'both' });
  anime(s, [{ backgroundColor: fond }, { backgroundColor: 'transparent' }], 420, { d: 120, f: 'both' });
  setTimeout(() => s.isConnected && ensuite(), 200);
  await anime(g, [{ transform: 'none' }, { transform: `translate(${b.left - a.left}px,${b.top - a.top}px) scale(${b.width / a.width})` }], 560, { f: 'both', e: 'cubic-bezier(.6,0,.2,1)' });
  fini();
}

/** Un montant défile jusqu'à sa nouvelle valeur. */
export function compte(el, de, a, ecris, ms = 700) {
  if (!bouge() || de === a) return;
  const t0 = performance.now();
  const pas = (t) => {
    const x = Math.min(1, (t - t0) / ms), y = 1 - (1 - x) ** 3;
    el.textContent = ecris(x < 1 ? Math.round((de + (a - de) * y) / 100) * 100 : a);
    if (x < 1 && el.isConnected) requestAnimationFrame(pas);
  };
  pas(t0);
}

function feuille(p, h, y) {
  const a = p.getBoundingClientRect(), c = p.cloneNode(true);
  c.classList.add('vol');
  c.setAttribute('aria-hidden', 'true');
  Object.assign(c.style, { left: `${a.left}px`, top: `${y}px`, width: `${a.width}px`, height: `${h}px` });
  return [a, c];
}

/** Envoi : la feuille se plie et file dans « Documents envoyés ». */
export function envol(p, but, svg) {
  if (!p || !bouge()) return;
  const r0 = p.getBoundingClientRect(), h = Math.min(r0.height, innerHeight - 40), y = Math.max(20, r0.top), [a, c] = feuille(p, h, y);
  document.body.append(c);
  const r = but.getBoundingClientRect(), x = r.left + r.width / 2 - a.left - a.width / 2, z = r.top + r.height / 2 - y - h / 2;
  anime(c, [{ transform: 'none' }, { transform: 'scale(.7,.24)', offset: .35 }, { transform: 'scale(.7,.24) translateY(-12px)', offset: .45 }, { transform: `translate(${x}px,${z}px) scale(.12,.04)`, opacity: .7 }], 980, { e: 'cubic-bezier(.5,0,.3,1)', f: 'both' })
    .then(() => { c.remove(); anime(but, [{ transform: 'scale(1)' }, { transform: 'scale(1.12)' }, { transform: 'scale(1)' }], 320); tourne(svg); });
}

/** PDF : une copie de la feuille tombe vers le bas de l'écran. */
export function chute(p, dans) {
  if (!p || !bouge()) return;
  const r0 = p.getBoundingClientRect(), h = Math.min(r0.height, innerHeight * .7), y = Math.max(20, r0.top), [a, c] = feuille(p, h, y);
  dans.append(c);
  anime(c, [{ transform: 'none' }, { transform: 'scale(.45) translateY(-20px)', offset: .35 }, { transform: `translate(${innerWidth / 2 - a.left - a.width / 2}px,${innerHeight - y - h / 2}px) scale(.06)`, opacity: .5 }], 800, { e: 'cubic-bezier(.5,0,.6,1)', f: 'both' }).then(() => c.remove());
}
