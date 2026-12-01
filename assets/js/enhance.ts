// Mejoras progresivas de la home: aparición al hacer scroll, enlace activo
// del menú y la consola animada del hero. Sin JS todo queda visible.

const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;

function setupReveal(): void {
    const items = document.querySelectorAll<HTMLElement>('.reveal');
    if (!('IntersectionObserver' in window) || reduceMotion) {
        items.forEach((el) => el.classList.add('is-visible'));
        return;
    }
    const io = new IntersectionObserver(
        (entries) => {
            entries.forEach((entry) => {
                if (entry.isIntersecting) {
                    entry.target.classList.add('is-visible');
                    io.unobserve(entry.target);
                }
            });
        },
        { rootMargin: '0px 0px -10% 0px', threshold: 0.1 },
    );
    items.forEach((el) => io.observe(el));
}

function setupActiveNav(): void {
    const links = document.querySelectorAll<HTMLAnchorElement>('[data-nav]');
    if (links.length === 0 || !('IntersectionObserver' in window)) return;

    const setActive = (id: string | null) => {
        links.forEach((link) => {
            const active = link.dataset.nav === id;
            link.classList.toggle('text-marro-red', active);
            if (active) link.setAttribute('aria-current', 'true');
            else link.removeAttribute('aria-current');
        });
    };

    const sections = Array.from(links)
        .map((link) => document.getElementById(link.dataset.nav ?? ''))
        .filter((el): el is HTMLElement => el !== null);

    const io = new IntersectionObserver(
        (entries) => {
            entries.forEach((entry) => {
                if (entry.isIntersecting) setActive(entry.target.id);
            });
        },
        { rootMargin: '-45% 0px -50% 0px' },
    );
    sections.forEach((s) => io.observe(s));
}

function setupConsole(): void {
    const root = document.getElementById('sri-console');
    if (!root) return;
    const lines = Array.from(root.querySelectorAll<HTMLElement>('.console-line'));
    if (reduceMotion) {
        lines.forEach((l) => l.classList.add('on'));
        return;
    }

    let timers: number[] = [];
    const play = () => {
        timers.forEach(clearTimeout);
        timers = [];
        lines.forEach((l) => l.classList.remove('on'));
        let t = 400;
        lines.forEach((line, i) => {
            // Pausa más larga antes de la respuesta del SRI para crear expectativa.
            t += i === 5 ? 1400 : i === 0 ? 0 : 650;
            timers.push(window.setTimeout(() => line.classList.add('on'), t));
        });
        timers.push(window.setTimeout(play, t + 6000));
    };

    // Solo anima cuando la consola está a la vista.
    const io = new IntersectionObserver((entries) => {
        if (entries.some((e) => e.isIntersecting)) {
            play();
            io.disconnect();
        }
    });
    io.observe(root);
}

// Marca el enlace del menú que corresponde a la página actual.
function setupActivePage(): void {
    document.querySelectorAll<HTMLAnchorElement>('[data-page]').forEach((link) => {
        if (window.location.pathname.startsWith(link.dataset.page ?? '\0')) {
            link.classList.add('text-marro-red');
            link.setAttribute('aria-current', 'page');
        }
    });
}

document.addEventListener('DOMContentLoaded', () => {
    setupActivePage();
    setupReveal();
    setupActiveNav();
    setupConsole();
});
