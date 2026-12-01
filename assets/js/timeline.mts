// Línea de tiempo de la creación. Todo es función pura del tiempo: el resultado
// no depende de los cuadros por segundo y se puede probar sin navegador.

export type Point = { x: number; y: number };

export type Mote = {
    x0: number; y0: number; // lugar en el vacío
    tx: number; ty: number; // lugar definitivo en la factura
    depth: number; // 0 lejos, 1 cerca
    seed: number;
    order: number; // 0 despega primero, 1 al final
    swirl: 1 | -1;
};

export type MoteState = Point & { scale: number; rot: number; alpha: number; heat: number; born: number };

const IGNITE = 0.9;
const TAKEOFF = 1.5;
const STAGGER = 1.15;
const FLIGHT = 1.35;

export const HANDOFF = TAKEOFF + STAGGER + FLIGHT; // 4.0
export const ALIVE = HANDOFF + 0.45;
export const DURATION = HANDOFF + 1.5;

const clamp = (v: number) => (v < 0 ? 0 : v > 1 ? 1 : v);
const mix = (a: number, b: number, k: number) => a + (b - a) * k;
// Quíntica: velocidad y aceleración nulas en los extremos.
const smoother = (v: number) => { const k = clamp(v); return k * k * k * (k * (k * 6 - 15) + 10); };
const easeOut = (v: number) => 1 - Math.pow(1 - clamp(v), 3);

export const newState = (): MoteState => ({ x: 0, y: 0, scale: 1, rot: 0, alpha: 0, heat: 0, born: 0 });

/** Estado de una mota en el segundo t. `out` evita crear objetos en cada cuadro. */
export function moteAt(m: Mote, t: number, light: Point, out: MoteState = newState()): MoteState {
    const takeoff = TAKEOFF + m.order * STAGGER;
    const u = smoother((t - takeoff) / FLIGHT);

    // Deriva en el vacío; la luz la atrae un poco antes de despegar.
    const pull = 0.14 * smoother((t - IGNITE) / (TAKEOFF - IGNITE + STAGGER));
    const amp = 6 + 10 * m.depth;
    const sx = mix(m.x0 + Math.sin(t * 0.7 + m.seed) * amp, light.x, pull);
    const sy = mix(m.y0 + Math.cos(t * 0.55 + m.seed * 1.3) * amp, light.y, pull);

    // Curva alrededor de la luz hasta su lugar.
    const dx = m.tx - m.x0, dy = m.ty - m.y0;
    const cx = mix((m.x0 + m.tx) / 2, light.x, 0.55) - dy * 0.22 * m.swirl;
    const cy = mix((m.y0 + m.ty) / 2, light.y, 0.55) + dx * 0.22 * m.swirl;
    const v = 1 - u;

    out.x = v * v * sx + 2 * v * u * cx + u * u * m.tx;
    out.y = v * v * sy + 2 * v * u * cy + u * u * m.ty;
    out.scale = mix(0.7 + m.depth * 1.1, 1, u);
    out.rot = Math.sin(m.seed * 3.1) * 0.9 * v;
    out.alpha = mix((0.1 + 0.42 * m.depth) * smoother(t / 0.7), 1, smoother(u * 1.6));
    out.heat = Math.sin(Math.PI * smoother(u));
    out.born = smoother((u - 0.35) / 0.65);
    return out;
}

/** Intensidad de la luz: núcleo, resplandor, destello horizontal y radio. */
export function lightAt(t: number) {
    const rise = smoother((t - IGNITE) / 0.85);
    const settle = smoother((t - 2.2) / (HANDOFF - 2.2));
    const ring = clamp((t - IGNITE) / 1.7);
    return {
        ring: smoother(ring * 6) * Math.pow(1 - ring, 2),
        ringRadius: easeOut(ring),
        core: smoother((t - 0.55) / 0.5) * (1 - smoother((t - 1.5) / 1.2)),
        glow: rise * mix(1, 0.42, settle),
        radius: mix(0.12, 1, easeOut((t - IGNITE) / 1.6)),
        flare: smoother((t - IGNITE) / 0.6) * (1 - smoother((t - 1.7) / 1.3)),
    };
}

/** Densidad de píxeles del canvas, limitada para no saturar la GPU. */
export function pixelRatio(w: number, h: number, device: number): number {
    return Math.min(device, 2, Math.sqrt(3.5e6 / (w * h)));
}
