# Diseño de Faro

Hay tres superficies y no se mezclan:

- **Portada** (`frontend/src/routes/+page.svelte`): el mundo de la mascota, descrito aquí.
- **Panel** (`/dashboard`): shadcn-svelte oscuro, sin personalizar.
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
