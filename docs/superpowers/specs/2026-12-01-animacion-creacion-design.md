# Del caos al orden: animación de la creación

**Aprobado por Nelson el 2026-12-01.** Alude a la creación divina como luz que ordena el vacío, aplicada a cómo
Marro Labs crea software. Tono corporativo: sin figuras religiosas ni versículos, sin violencia ni historia personal.

## Secciones

| Sección | Momento | Animación |
|---|---|---|
| Hero | Hágase la luz | Caracteres sueltos se ordenan en una factura autorizada |
| Verith | La luz revela | Barrido de luz: del plano de líneas a la captura real |
| Servicios | Separación | Un bloque se divide en cuatro tarjetas |
| IA | Aliento | Un pulso enciende los patrones |
| Proyectos | Lo creado | La segunda captura emerge de la primera |
| Proceso | Los días de la obra | Línea de luz ligada al scroll |
| Filosofía, FAQ | Descanso | Sin animación |
| Contacto | El toque | Dos puntos de luz que se unen al enviar con éxito |

## Sistema visual

- Color, rojo que se calienta hasta ser luz: vacío `#0B0708`, rojo `#D41F1F`, brasa `#FF5A47`,
  incandescente `#FFB199`, luz `#FFF1E8`, alba `#F6F3F4`. Texto con contraste mínimo 4,5:1.
- Tipografía: Ysabeau (titulares), Geist (texto), Geist Mono (datos). Alojadas en el propio sitio.
- Se retiran las manchas del fondo, los puntos que parpadean, la consola y las rayas de las etiquetas.

## Hero

Cada partícula es un carácter de la factura del DOM. Línea de tiempo pura (`timeline.ts`): vacío, luz, forma, vida.
Corre una vez (menos de 6 s), se detiene y ofrece «Ver de nuevo». El titular no espera a la animación.

- Se pausa fuera de pantalla y con la pestaña oculta. Sin JS o con movimiento reducido: factura ya formada.
- Si el equipo no mantiene el ritmo, baja la resolución y, en último caso, salta al final.

## Orden

1. Hero, color y tipografía: validar con Nelson. 2. Plan y resto de secciones. Nada se publica sin su visto bueno.
