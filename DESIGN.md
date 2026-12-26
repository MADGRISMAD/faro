# Diseño de Faro

Hay tres superficies y no se mezclan:

- **Portada** (`frontend/src/routes/+page.svelte`): el mundo de la mascota, descrito aquí.
- **Panel** (`/dashboard`, acceso y asistente): el mismo mundo de la portada, en claro. Ver «Panel» al final.
- **Blog público de los clientes**: claro y neutro; el diseño es del cliente.

## Portada

**Tesis.** La mascota atiende el mostrador: está recargada sobre el campo donde pegas la dirección de tu sitio. Habla en primera persona («Yo escribo», «Leo tu sitio»). Elegida por Manuel el 2026-12-26 sobre su diseño rosa y blanco de octubre (seed:a6d5369d72d515a7).

**Color.** Planos enteros, sin degradados: rosa `#e01a54` (portada y cierre), rosa hondo `#a90d3b` (sombra del campo, texto secundario sobre palo), rosa palo `#ffc6d7`, tinta `#2a0d1a`, blanco. El rosa es un poco más oscuro que el contorno de la mascota para que ella se despegue del fondo y el texto blanco se lea (4.7:1).

**Letra.** Nunito Variable, redonda como la mascota. Títulos a peso 1000, interlineado .86–.9; texto a 600–800.

**Forma.** Píldoras para lo que se toca, esquinas de 2–2.5rem para fotos y bloques. Separadores de 3px.

**Mascota.** Tres poses en `frontend/static/portada`: `cruzado` (siempre apoyada en el campo), `asombro` (ante los artículos), `saluda` (de pie sobre el borde de una sección). No flota suelta ni se usa de adorno. Los originales son chicos (400–760 px); si aparecen más grandes, cambiarlos.

**Movimiento.** La mascota sube desde atrás del campo al cargar y se ladea al escribir. En «Mira todo lo que publiqué» los artículos cruzan la pantalla con el scroll (CSS `view-timeline`). Sin soporte, con movimiento reducido o en pantallas angostas se ven en cuadrícula o tira horizontal.

**Contenido.** Solo artículos reales con su enlace y fecha. Hyperion y Caresia se presentan como negocios de la casa, no como clientes. Las fotos son de ambiente y se dice. Sin cifras de visitas inventadas.

**No.** Antetítulos, pasos numerados, tarjetas con icono, degradados.

## Panel

Todo está en `frontend/src/lib/panel.css`, colgado de `html:has(.panel)`: así lo heredan los diálogos y el menú del celular, y el blog público no se entera. Los componentes de shadcn se visten desde ahí por `data-slot`; no se editan sus archivos, porque el blog también los usa.

- **Barra lateral rosa** con la mascota apoyada en una hoja que dice su estado real (escribiendo, próximo artículo, en pausa).
- **`Mostrador.svelte`**: acceso, alta del sitio, lectura, fallo y asistente. Pantalla rosa, hoja blanca, mascota apoyada en ella; se asombra con los errores.
- **Sin tarjetas por reflejo.** Listas con líneas de 3 px (`.filas`), fichas de nombre, contenido y acción (`.ficha`). Un solo bloque de color por pantalla (`.turno`, `.listo`) para lo que toca hacer.
- **Cifras en una frase** en Inicio; en Analytics, en línea y sin caja.
- **Estados:** publicado rosa, borrador blanco con orilla rosa, planeado palo, escribiendo tinta. Los errores van en tinta, para no confundirse con el rosa de marca.
- **Calendario:** cuadrícula en escritorio; en celular, solo los días que tienen algo.
- **Enlaces sobre palo** en rosa hondo, por contraste.
