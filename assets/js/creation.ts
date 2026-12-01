// Hero «Del caos al orden»: cada mota es un carácter real de la factura del DOM.
// La animación corre una vez y el bucle se detiene por completo al terminar.
import { createStage, LIVE, STATIC, type Palette } from './stage.mts';
import { ALIVE, DURATION, HANDOFF, type Mote, lightAt, moteAt, newState, pixelRatio } from './timeline.mts';

type Glyph = Mote & { frame: boolean; dim: number; cell: number; px: number; color: number[] };
type Speck = { x: number; y: number; ox: number; oy: number; vx: number; vy: number; r: number; a: number };

const ATLAS = 1024;
const CELL = 64;
const WAIT = 0.5; // segundos de vacío antes de esperar a la factura
const DOT = 0; // la primera celda es el punto de luz

const hero = document.getElementById('creation');
const canvas = hero?.querySelector<HTMLCanvasElement>('canvas');
const card = hero?.querySelector<HTMLElement>('[data-card]');
const still = window.matchMedia('(prefers-reduced-motion: reduce)');

if (hero && canvas && card) {
    hero.classList.add('is-live');
    const stage = still.matches ? null : createStage(canvas);
    if (stage) start(hero, canvas, card, stage);
    else hero.classList.add('is-lit', 'is-formed', 'is-alive');
}

function start(root: HTMLElement, cv: HTMLCanvasElement, target: HTMLElement, stage: NonNullable<ReturnType<typeof createStage>>) {
    let W = 0, H = 0, quality = 1, copyRight = 0;
    let glyphs: Glyph[] = [], specks: Speck[] = [];
    let state = new Float32Array(0);
    const light = { x: 0, y: 0 }, scratch = newState();
    let frame = 0, clock = 0, last = 0, visible = true, seen = false, done = false, shown = '';
    let slow = 0, sampled = 0, guard = 0;
    const pointer = { x: -1e4, y: -1e4 };

    const rand = (i: number) => { const s = Math.sin(i * 127.1 + 11.7) * 43758.5453; return s - Math.floor(s); };

    function fit() {
        const box = cv.getBoundingClientRect();
        W = box.width; H = box.height;
        stage.resize(W, H, pixelRatio(W, H, window.devicePixelRatio || 1) * quality);
    }

    /** Lee la factura una sola vez y prepara el atlas y los datos de la GPU. */
    function build() {
        const root$ = getComputedStyle(root);
        const rgb = (name: string) => root$.getPropertyValue(name).split(',').map((v) => Number(v) / 255);
        const palette: Palette = {
            red: rgb('--red-rgb'), halo: rgb('--halo-rgb'), lit: rgb('--light-rgb'), cold: rgb('--cold-rgb'), hot: rgb('--hot-rgb'),
            dark: document.documentElement.dataset.theme !== 'light',
        };
        const brasa = rgb('--brasa-rgb');

        const box = cv.getBoundingClientRect(), c = target.getBoundingClientRect();
        const copy = root.querySelector('[data-copy]')!.getBoundingClientRect();
        light.x = c.left - box.left + c.width / 2;
        light.y = c.top - box.top + c.height * 0.46;
        // Con el texto encima (móvil) el destello puede ocupar todo el ancho.
        copyRight = copy.right - box.left < light.x ? copy.right - box.left : -W;

        const atlas = document.createElement('canvas');
        atlas.width = atlas.height = ATLAS;
        const a = atlas.getContext('2d')!;
        const cols = ATLAS / CELL;
        const cells = new Map<string, number>();
        const dot = a.createRadialGradient(CELL / 2, CELL / 2, 0, CELL / 2, CELL / 2, CELL / 2);
        dot.addColorStop(0, '#fff'); dot.addColorStop(0.25, 'rgba(255,255,255,.6)'); dot.addColorStop(1, 'rgba(255,255,255,0)');
        a.fillStyle = dot;
        a.fillRect(0, 0, CELL, CELL);
        a.textAlign = 'center';
        a.textBaseline = 'middle';
        a.fillStyle = '#fff';

        /** Celda del atlas para un carácter, dibujado siempre a la misma altura. */
        const cell = (ch: string, weight: string, family: string): number => {
            const key = ch + weight + family;
            let at = cells.get(key);
            if (at === undefined) {
                at = cells.size + 1;
                cells.set(key, at);
                a.font = `${weight} ${CELL / 1.8}px ${family}`;
                a.fillText(ch, (at % cols + 0.5) * CELL, (Math.floor(at / cols) + 0.5) * CELL);
            }
            return at;
        };

        const styles = new Map<Element, { weight: string; family: string; px: number; color: number[] }>();
        const range = document.createRange();
        const walker = document.createTreeWalker(target, NodeFilter.SHOW_TEXT);
        const top = c.top - box.top, left = c.left - box.left;
        glyphs = [];
        let i = 0;
        for (let n = walker.nextNode(); n; n = walker.nextNode()) {
            const el = n.parentElement!, text = n.nodeValue!;
            if (!text.trim() || el.closest('[data-still]')) continue;
            let st = styles.get(el);
            if (!st) {
                const s = getComputedStyle(el);
                const name = [...el.classList].find((k) => /^text-fg/.test(k)) ?? 'text-fg';
                st = { weight: s.fontWeight, family: s.fontFamily, px: parseFloat(s.fontSize), color: rgb(`--${name.slice(5)}-rgb`) };
                styles.set(el, st);
            }
            for (let k = 0; k < text.length; k++) {
                if (!text[k].trim()) continue;
                range.setStart(n, k);
                range.setEnd(n, k + 1);
                const r = range.getBoundingClientRect();
                const ty = r.top - box.top + r.height / 2;
                i++;
                glyphs.push({
                    x0: rand(i + 300) * W, y0: rand(i + 600) * H, tx: r.left - box.left + r.width / 2, ty,
                    depth: rand(i), seed: rand(i + 900) * 40, swirl: rand(i + 1500) > 0.5 ? 1 : -1,
                    order: Math.min(1, ((ty - top) / c.height) * 0.72 + rand(i + 1200) * 0.28),
                    frame: false, dim: 1, cell: cell(text[k], st.weight, st.family), px: st.px, color: st.color,
                });
            }
        }

        // Caracteres que se vuelven el borde de la factura.
        const mono = [...styles.values()].find((s) => /Mono/.test(s.family))!;
        const edge = 2 * (c.width + c.height), extra = W < 640 ? 90 : 220;
        for (let k = 0; k < extra; k++) {
            const at = (k / extra) * edge;
            const [tx, ty] = at < c.width ? [left + at, top]
                : at < c.width + c.height ? [left + c.width, top + at - c.width]
                : at < 2 * c.width + c.height ? [left + c.width - (at - c.width - c.height), top + c.height]
                : [left, top + c.height - (at - 2 * c.width - c.height)];
            glyphs.push({
                x0: rand(k + 5300) * W, y0: rand(k + 5600) * H, tx, ty, depth: rand(k + 5900) * 0.8, seed: rand(k + 6200) * 40,
                order: rand(k + 6500) * 0.7, swirl: rand(k + 6800) > 0.5 ? 1 : -1, frame: true, dim: 1,
                cell: cell('0123456789$%.,'[Math.floor(rand(k + 5000) * 14)], mono.weight, mono.family), px: mono.px, color: brasa,
            });
        }

        // Detrás del texto se atenúan, para no estorbar la lectura.
        for (const m of glyphs) {
            const x = m.x0 + box.left, y = m.y0 + box.top;
            if (x > copy.left - 30 && x < copy.right + 20 && y > copy.top - 30 && y < copy.bottom + 30) m.dim = 0.3;
        }
        glyphs.sort((p, q) => p.depth - q.depth);

        specks = Array.from({ length: W < 640 ? 26 : 64 }, (_, k) => {
            const ang = rand(k + 2000) * Math.PI * 2, far = 0.62 + rand(k + 2300) * 0.5;
            return {
                x: light.x + Math.cos(ang) * c.width * far * 0.78, y: light.y + Math.sin(ang) * c.height * far * 0.72,
                ox: 0, oy: 0, vx: 0, vy: 0, r: 2 + rand(k + 2600) * 5, a: 0.25 + rand(k + 2900) * 0.6,
            };
        });

        const n = glyphs.length + specks.length;
        const data = new Float32Array(n * STATIC), uv = CELL / ATLAS;
        for (let k = 0; k < n; k++) {
            const m = glyphs[k], id = m ? m.cell : DOT;
            data.set([(id % cols) * uv, Math.floor(id / cols) * uv, uv, uv, m ? m.px * 1.8 : specks[k - glyphs.length].r * 2, ...(m ? m.color : palette.lit), m ? 0 : 1], k * STATIC);
        }
        state = new Float32Array(n * LIVE);
        stage.load(atlas, data, palette);
    }

    function draw(t: number) {
        // Al terminar, el texto real sustituye a las motas sin salto.
        const fade = t <= HANDOFF ? 1 : Math.max(0, 1 - (t - HANDOFF) / 0.4);
        const edgeFade = Math.min(1, Math.max(0, (HANDOFF - t) / 0.55));
        let o = 0;
        for (let i = 0; i < glyphs.length; i++, o += LIVE) {
            const m = glyphs[i], s = scratch;
            if (fade === 0) { state[o + 4] = 0; continue; }
            moteAt(m, t, light, s);
            state[o] = s.x; state[o + 1] = s.y; state[o + 2] = s.scale; state[o + 3] = s.rot;
            state[o + 4] = s.alpha * fade * (m.dim + (1 - m.dim) * s.born) * (m.frame ? edgeFade : 1);
            state[o + 5] = s.heat; state[o + 6] = s.born;
        }
        // Polvo de luz que queda alrededor de lo creado.
        const born = Math.min(1, Math.max(0, (t - 2.6) / 1.8)), e = 1 - Math.pow(1 - born, 3);
        for (let i = 0; i < specks.length; i++, o += LIVE) {
            const p = specks[i];
            state[o] = light.x + (p.x - light.x) * e + p.ox;
            state[o + 1] = light.y + (p.y - light.y) * e + p.oy;
            state[o + 2] = 1; state[o + 3] = 0; state[o + 4] = p.a * born * 0.75;
        }
        const l = lightAt(t);
        stage.draw({
            x: light.x, y: light.y, glow: l.glow, core: l.core, flare: l.flare, ring: l.ring,
            reach: Math.max(420, Math.min(W * 0.5, 720)) * l.radius,
            flareW: Math.min(W * 0.7, Math.max(light.x - copyRight + 40, 260)) * l.flare,
            ringR: l.ringRadius * Math.min(W, 1100) * 0.42,
        }, state, 0);
    }

    /** El polvo se aparta del cursor y vuelve. Devuelve si aún se mueve. */
    function settle(dt: number): boolean {
        let moving = false;
        for (const p of specks) {
            const dx = p.x + p.ox - pointer.x, dy = p.y + p.oy - pointer.y, d = Math.hypot(dx, dy);
            if (d < 110 && d > 0.01) {
                const f = (1 - d / 110) * 1500 * dt;
                p.vx += (dx / d) * f;
                p.vy += (dy / d) * f;
            }
            const damp = Math.exp(-7 * dt);
            p.vx = (p.vx - p.ox * 46 * dt) * damp;
            p.vy = (p.vy - p.oy * 46 * dt) * damp;
            p.ox += p.vx * dt;
            p.oy += p.vy * dt;
            if (Math.abs(p.vx) + Math.abs(p.vy) > 0.8) moving = true;
        }
        return moving;
    }

    /** Solo toca el DOM cuando cambia de acto. */
    function marks(t: number) {
        const now = (t > 1.1 ? 'is-lit ' : '') + (t >= HANDOFF - 0.05 ? 'is-formed ' : '') + (t >= ALIVE ? 'is-alive ' : '') + (done ? 'is-done' : '');
        if (now === shown) return;
        shown = now;
        for (const k of ['is-lit', 'is-formed', 'is-alive', 'is-done']) root.classList.toggle(k, now.includes(k));
    }

    function finish() {
        clock = DURATION;
        done = true;
        marks(clock);
        draw(clock);
    }

    /** Si el equipo no sigue el ritmo: menos resolución; si no basta, el final. */
    function watch(ms: number) {
        if (clock < 0.15) return;
        sampled++;
        if (ms > 30) slow++;
        if (sampled < 24) return;
        if (slow > 16) {
            if (quality > 0.5) { quality *= 0.7; fit(); }
            else if (slow > 20) finish();
        }
        sampled = slow = 0;
    }

    function tick(now: number) {
        frame = 0;
        const ms = last ? now - last : 16;
        last = now;
        const dt = Math.min(ms, 50) / 1000;
        if (done) {
            const moving = settle(dt);
            draw(DURATION);
            if (moving) wake(); else last = 0;
            return;
        }
        clock += dt;
        // En móvil la factura queda más abajo: el vacío espera a que se vea.
        if (!seen && clock >= WAIT) {
            clock = WAIT;
            last = 0;
            draw(clock);
            return;
        }
        watch(ms);
        if (done) return;
        if (clock >= DURATION) { finish(); last = 0; return; }
        marks(clock);
        draw(clock);
        wake();
    }

    /** Seguro: si el navegador deja de entregar cuadros, la factura se completa. */
    function arm() {
        clearTimeout(guard);
        guard = window.setTimeout(() => {
            if (done || !seen) return;
            if (!visible || document.hidden) { arm(); return; }
            pause();
            finish();
        }, (DURATION + 5) * 1000);
    }

    function wake() {
        if (!frame && W && visible && !document.hidden) frame = requestAnimationFrame(tick);
    }

    function pause() {
        if (frame) cancelAnimationFrame(frame);
        frame = 0;
        last = 0;
    }

    root.querySelector('[data-replay]')?.addEventListener('click', () => {
        pause();
        done = false;
        clock = sampled = slow = 0;
        marks(0);
        arm();
        wake();
    });

    new IntersectionObserver(([e]) => {
        visible = e.isIntersecting;
        if (!visible) pause(); else if (!done) wake();
    }).observe(root);

    new IntersectionObserver(([e], io) => {
        if (!e.isIntersecting) return;
        seen = true;
        io.disconnect();
        arm();
        wake();
    }, { threshold: 0.4 }).observe(target);

    document.addEventListener('visibilitychange', () => {
        if (document.hidden) pause(); else if (!done) wake();
    });

    still.addEventListener('change', () => { if (still.matches) { pause(); finish(); } });
    cv.addEventListener('webglcontextlost', () => { pause(); done = true; marks(DURATION); cv.hidden = true; });

    let resized = 0;
    new ResizeObserver(() => {
        if (!W) return;
        clearTimeout(resized);
        resized = window.setTimeout(() => {
            const box = cv.getBoundingClientRect();
            if (Math.abs(box.width - W) < 1 && Math.abs(box.height - H) < 1) return;
            fit(); build(); draw(clock);
        }, 120);
    }).observe(root);

    new MutationObserver(() => { if (W) { build(); draw(clock); } })
        .observe(document.documentElement, { attributes: true, attributeFilter: ['data-theme'] });

    if (window.matchMedia('(hover: hover)').matches) {
        root.addEventListener('pointermove', (e) => {
            if (!done) return;
            const box = cv.getBoundingClientRect();
            pointer.x = e.clientX - box.left;
            pointer.y = e.clientY - box.top;
            wake();
        }, { passive: true });
        root.addEventListener('pointerleave', () => { pointer.x = pointer.y = -1e4; if (done) wake(); });
    }

    // Se mide con la fuente definitiva (máximo 1,2 s) y en un hueco libre del hilo.
    const fonts = Promise.all(['600 16px Ysabeau', '400 16px Geist', '400 16px "Geist Mono"'].map((f) => document.fonts.load(f)));
    const idle = window.requestIdleCallback ?? ((cb: () => void) => setTimeout(cb, 60));
    Promise.race([fonts, new Promise((r) => setTimeout(r, 1200))])
        .then(() => idle(() => { fit(); build(); wake(); }, { timeout: 500 }));
}
