# Eidos en marrolabs.com — productos para desarrolladores

Fecha: 2026-12-08 · Rama: `feat/eidos` (sale de `feat/animacion-creacion`, PR #2)
Encargo: sesión de Eidos (repo `marrolabs/eidos`), aprobado por Nelson el 2026-12-08.

## Objetivo

Presentar Eidos, la API REST de facturación electrónica del SRI, a software houses, ERPs,
POS y SaaS de Ecuador, y captar solicitudes de acceso de pruebas. Nelson crea cada cuenta a
mano: la web solo recoge la solicitud y se la envía por correo.

## Rutas

| Ruta | Qué es |
|---|---|
| `/productos` | Se divide en dos grupos: «Para negocios» (Verith) y «Para desarrolladores» (Eidos). |
| `/productos/eidos` | Página de producto de Eidos. |
| `POST /productos/eidos/acceso` | Recibe el formulario (Datastar, igual que `/contact`). |
| `/` (sección Productos) | Debajo de Verith, una franja «Para desarrolladores» que enlaza a Eidos. |

`/productos/eidos` en español, como `/productos` y `/proyectos`. Verith conserva `/products/verith`.

## Página `/productos/eidos`

1. **Portada.** Eyebrow «Para desarrolladores · API REST». Título: «Eidos — API de facturación
   electrónica SRI». Subtítulo: emite los seis comprobantes del SRI desde tu sistema sin
   construir el motor. Botones: «Solicitar acceso de pruebas» (`#acceso`) y «Leer la
   documentación». A la derecha, la pieza distintiva (abajo).
2. **Comprobantes.** Los seis del esquema offline, más exportación y reembolsos.
3. **Diferenciales.** Firma custodiada, webhooks firmados, RIDE y correo desde el SMTP del
   cliente, fiabilidad (idempotencia, reintentos, ambiente de pruebas, OpenAPI, catálogos),
   multiempresa.
4. **Licencias.** Tabla de cinco licencias; notas: precios anuales en USD más IVA, solo cuentan
   los autorizados en producción, firma no incluida, pago por transferencia y «próximamente
   pago con tarjeta».
5. **Preguntas frecuentes.** Qué cuenta como comprobante, pruebas gratis, qué pasa al pasarse
   del cupo, la firma, cómo se paga, vencimiento.
6. **Soporte.** soporte@marrolabs.com, horario, tiempos de respuesta, disponibilidad objetivo.
7. **Formulario «Solicitar acceso de pruebas»** (`#acceso`).
8. **Enlaces.** Documentación, inicio rápido, referencia, términos, privacidad, encargo de
   tratamiento (LOPDP). No se enlaza página de estado.

### Pieza distintiva: el recorrido de un comprobante

Un panel de terminal con la petición `curl` real y, debajo, el recorrido del comprobante:
recibido → firmado → enviado al SRI → autorizado, que termina en el aviso por webhook. Al
entrar en vista, los pasos se encienden en orden una sola vez (escena `trail`, solo
`transform` y `opacity`). Sin JS o con movimiento reducido se ve el estado final. Es la
respuesta visual a «¿qué hace por mí?»: escribo una petición y el resto lo hace Eidos.

El cuerpo de la petición y los nombres de eventos los da la sesión de Eidos; si falta un dato,
se muestra solo la línea de `curl` y se enlaza la referencia. No se inventan campos.

### Tipografía y color

Los del sitio (Geist, Ysabeau, Geist Mono; rojo Marro y brasa). La página da más peso a Geist
Mono (código, cifras de la tabla, nombres de comprobantes) porque el público lee código. Sin
marca propia de Eidos: se presenta como producto de Marro Labs.

## Formulario

Campos: nombre*, empresa*, RUC*, correo*, teléfono, licencia de interés* (Pruebas, Inicio,
Profesional, Integrador, A medida), lenguaje o sistema, volumen mensual estimado, mensaje*.

- Validación en el servidor: obligatorios, correo con `net/mail` (sin nombre visible), RUC de
  13 dígitos que termina en `001`, licencia dentro de la lista, longitudes máximas. Los errores
  se muestran sin perder lo escrito, como en `/contact`.
- Envío por Resend (el mecanismo actual). Destinatario: `EIDOS_LEADS_EMAIL`; si está vacío,
  `CONTACT_EMAIL`. Nada en el código. `Reply-To`: el correo del solicitante. Asunto:
  «Eidos: solicitud de acceso de <empresa>». Todo el texto del visitante se escapa.
- Respuesta: «Solicitud recibida. Te escribimos para activar tu cuenta de pruebas».
- Sin registro automático ni claves en la web.

## Reglas

- Nada de datos bancarios, claves, correos personales ni nombres de clientes.
- Todo enlace a `docs.eidos.marrolabs.com` queda tal cual aunque aún no esté desplegado.
- Movimiento: una escena, reproducida una vez; movimiento reducido la desactiva.
- Accesible: tabla con `<th scope>`, foco visible, etiquetas en todos los campos.

## Pruebas

- Go: validación del formulario y del handler (con un emisor de correo falso), rutas nuevas
  responden 200, y el correo usa `EIDOS_LEADS_EMAIL` y cae a `CONTACT_EMAIL`.
- Navegador: escritorio y 390 px, ambos temas, sin JS, movimiento reducido, envío con error y
  con éxito.

## Fuera de alcance

Pagos en línea, registro automático, página de estado, logo de Eidos y despliegue (lo decide
Nelson).
