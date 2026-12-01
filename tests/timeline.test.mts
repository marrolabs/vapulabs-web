import assert from 'node:assert/strict';
import test from 'node:test';
import { DURATION, HANDOFF, type Mote, moteAt, lightAt, pixelRatio } from '../assets/js/timeline.mts';

const light = { x: 900, y: 400 };
const motes: Mote[] = Array.from({ length: 200 }, (_, i) => ({
    x0: (i * 137) % 1440, y0: (i * 89) % 880, tx: 700 + (i % 40) * 12, ty: 250 + Math.floor(i / 40) * 40,
    depth: (i % 10) / 10, seed: i * 1.7, order: i / 200, swirl: i % 2 ? 1 : -1,
}));

test('every mote reaches its exact place before the handoff', () => {
    for (const m of motes) {
        const s = moteAt(m, HANDOFF, light);
        assert.ok(Math.hypot(s.x - m.tx, s.y - m.ty) < 0.01, `off by ${Math.hypot(s.x - m.tx, s.y - m.ty)}`);
        assert.ok(Math.abs(s.scale - 1) < 1e-6 && Math.abs(s.rot) < 1e-6);
        assert.ok(s.heat < 1e-6 && s.born > 1 - 1e-6);
    }
});

test('motion has no jumps: position, scale and alpha are continuous', () => {
    const dt = 1 / 240;
    for (const m of motes) {
        let p = moteAt(m, 0, light);
        for (let t = dt; t <= DURATION; t += dt) {
            const s = moteAt(m, t, light);
            assert.ok(Math.hypot(s.x - p.x, s.y - p.y) < 24, `jump at ${t.toFixed(3)}`);
            assert.ok(Math.abs(s.scale - p.scale) < 0.05 && Math.abs(s.alpha - p.alpha) < 0.06, `pop at ${t.toFixed(3)}`);
            p = s;
        }
    }
});

test('motion is smooth: no sudden change of velocity', () => {
    const dt = 1 / 120;
    for (const m of motes) {
        let a = moteAt(m, 0, light), b = moteAt(m, dt, light);
        for (let t = 2 * dt; t <= HANDOFF; t += dt) {
            const c = moteAt(m, t, light);
            const accel = Math.hypot(c.x - 2 * b.x + a.x, c.y - 2 * b.y + a.y) / (dt * dt);
            assert.ok(accel < 16000, `accel ${accel.toFixed(0)} at ${t.toFixed(2)}`);
            a = b; b = c;
        }
    }
});

test('nothing is lit before the light, and it settles at the end', () => {
    assert.equal(lightAt(0).glow, 0);
    assert.ok(lightAt(1.9).glow > 0.8);
    const rest = lightAt(DURATION);
    assert.ok(rest.glow > 0 && rest.glow < 0.6 && rest.flare === 0 && rest.ring === 0 && rest.core === 0);
});

test('the whole sequence stays under six seconds', () => assert.ok(DURATION < 6));

test('canvas resolution is capped on large or dense screens', () => {
    assert.equal(pixelRatio(390, 1200, 3), 2);
    const r = pixelRatio(3840, 1600, 2);
    assert.ok(3840 * 1600 * r * r <= 3.6e6 && r >= 0.75 * 0.99);
    assert.equal(pixelRatio(1440, 880, 1), 1);
});
