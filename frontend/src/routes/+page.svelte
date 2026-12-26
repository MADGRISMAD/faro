<script lang="ts">
	import '@fontsource-variable/nunito';
	import { onMount } from 'svelte';
	import { api } from '#lib/api';

	// Si ya hay una sesión abierta, los botones llevan directo al panel en lugar de pedir otra vez los datos.
	let signedIn = false;
	onMount(async () => {
		try {
			await api('/auth/me');
			signedIn = true;
		} catch {
			signedIn = false;
		}
	});

	const H = 'https://hyperionmkt.com/blog/', C = 'https://caresia.mx/blog/';
	// Artículos reales. x: columna, y tramo del recorrido en que cruzan la escena.
	const articulos = [
		{ t: 'Desarrollo de software a la medida en Tijuana', f: '9 de noviembre', u: H + 'desarrollo-software-medida-tijuana-cotizacion', i: 'tijuana', x: 34, r: -5, d: 9 },
		{ t: 'Punto de venta para abarrotes: requisitos clave', f: '18 de noviembre', u: H + 'punto-venta-abarrotes-requisitos-clave', i: 'tienda', x: 78, r: 4, d: 14 },
		{ t: 'Cómo hacer recetas médicas electrónicas válidas', f: '7 de noviembre', u: C + 'como-hacer-recetas-medicas-electronicas-validas', i: 'consultorio', x: 55, r: 3, d: 21 },
		{ t: 'Software de comandas para restaurantes frente a papel', f: '16 de noviembre', u: H + 'software-comandas-restaurantes-frente-papel', i: 'cocina', x: 78, r: -4, d: 30 },
		{ t: 'Automatización de procesos para empresas pyme', f: '11 de noviembre', u: H + 'automatizacion-procesos-empresas-pyme', i: 'almacen', x: 34, r: 5, d: 32 },
		{ t: 'Expediente clínico veterinario: software frente a papel', f: '3 de noviembre', u: C + 'expediente-clinico-veterinario-software-frente-papel', i: 'archivo', x: 57, r: -3, d: 42 },
		{ t: 'Cotizar desarrollo web profesional en México', f: '13 de noviembre', u: H + 'cotizar-desarrollo-web-profesional-mexico', i: 'codigo', x: 77, r: 4, d: 48 }
	];
	const temas: [string, string][] = [
		['punto de venta en la nube', 'está comparando'],
		['software a la medida en Tijuana', 'busca cerca'],
		['automatizar procesos', 'quiere aprender'],
		['cotizar desarrollo web', 'ya va a comprar']
	];
	const incluye = ['Artículos en piloto automático', 'Palabras clave y calendario', 'Una imagen en cada artículo', 'Clics, impresiones y posiciones en Google', 'Redes sociales, próximamente y sin costo extra'];
	const preguntas: [string, string][] = [
		['¿Necesito saber de SEO?', 'No. La IA investiga tu negocio, elige los temas y escribe pensando en lo que la gente busca en Google. Tú solo revisas si quieres.'],
		['¿Puedo revisar antes de que se publique?', 'Sí. Con el piloto automático apagado, o en sectores sensibles como salud, legal y finanzas, cada artículo queda en borrador hasta que lo apruebes.'],
		['¿Cambia el diseño de mi sitio?', 'No. Tu blog se conecta con el diseño de tu propio sitio por una API, o Faro lo aloja con la dirección de tu sitio. No tocamos el resto de tu página.'],
		['¿Las redes sociales cuestan aparte?', 'No. Cuando lleguen (próximamente), irán incluidas en el mismo plan, sin costo extra.']
	];
</script>

<svelte:head>
	<title>Faro by Hyperion · Que te encuentren primero</title>
	<meta name="description" content="Pega la dirección de tu sitio y Faro investiga tu negocio, elige los temas y escribe y publica artículos con imagen para que te encuentren en Google." />
	<meta name="theme-color" content="#e01a54" />
	<link rel="preload" as="image" href="/portada/cruzado.webp" fetchpriority="high" />
</svelte:head>

{#snippet marca()}
	<svg viewBox="8 13 48 45" aria-hidden="true">
		<path d="M23 20 7 14v13l16-3Z M41 20l16-6v13l-16-3Z" opacity=".5" />
		<rect x="26.5" y="15" width="11" height="9" rx="2.5" />
		<path d="M27 25.500h10l1.200 9H25.800Z M25.300 38h13.400l1.500 12H23.800Z" />
		<rect x="20" y="52" width="24" height="5" rx="2.5" />
	</svg>
	<span>Faro <small>by Hyperion</small></span>
{/snippet}

<!-- El campo lleva la dirección al panel (?sitio=), donde se crea la cuenta y se analiza. Funciona sin JavaScript. -->
{#snippet campo(id: string)}
	<form class="campo" action="/dashboard" method="get">
		<label class="sr-only" for={id}>Dirección de tu sitio</label>
		<input {id} name="sitio" required maxlength="300" placeholder="www.tunegocio.com" inputmode="url" autocomplete="url" autocapitalize="off" autocorrect="off" spellcheck="false" />
		<button>Empezar mi blog</button>
	</form>
{/snippet}

<div class="faro">
	<div class="hero">
		<header>
			<a class="marca" href="/" aria-label="Faro by Hyperion, inicio">{@render marca()}</a>
			<nav aria-label="Secciones">
				<a href="#publicado">Lo que ya publicó</a>
				<a href="#como">Cómo funciona</a>
				<a href="#precios">Precio</a>
				<a href="#preguntas">Preguntas</a>
			</nav>
			<a class="entrar" href={signedIn ? '/dashboard' : '/dashboard?modo=entrar'}>{signedIn ? 'Ir a mi panel' : 'Entrar'}</a>
		</header>
		<h1>Que te encuentren primero.</h1>
		<div class="mostrador">
			<img src="/portada/cruzado.webp" width="760" height="428" alt="La mascota de Faro, recargada sobre el campo para escribir tu dirección" />
			{@render campo('sitio')}
		</div>
		<p class="oferta">Pega la dirección de tu sitio. Yo escribo y publico tu blog cada semana, por $200 al mes.</p>
	</div>

	<main>
		<section id="publicado" class="publicado">
			<div class="escena">
				<div class="dicho">
					<h2>Mira todo lo que publiqué.</h2>
					<p>Son artículos de los blogs de Hyperion y Caresia, dos negocios de la misma casa que Faro. Ábrelos y léelos.</p>
					<p class="nota">Las fotos son de ambiente.</p>
				</div>
				<ul>
					{#each articulos as a}
						<li style="--x:{a.x}%;--r:{a.r}deg;--d:{a.d}%;--h:{a.d + 36}%">
							<a href={a.u}><img src="/portada/{a.i}.webp" width="760" height="560" alt="" loading="lazy" /><b>{a.t}</b><span>{a.f}</span></a>
						</li>
					{/each}
				</ul>
				<img class="asombro" src="/portada/asombro.webp" width="400" height="430" alt="" loading="lazy" />
			</div>
		</section>

		<section id="como" class="como">
			<h2>Tú me das tu dirección. Lo demás me toca a mí.</h2>
			<ol>
				<li>
					<div><h3>Leo tu sitio</h3><p>Entiendo qué vendes, a quién y cómo hablas. No instalas nada ni necesitas saber de SEO.</p></div>
					<dl><div><dt>Vende</dt><dd>software a la medida</dd></div><div><dt>Para</dt><dd>pymes en Tijuana</dd></div><div><dt>Habla</dt><dd>cercano y claro</dd></div></dl>
				</li>
				<li>
					<div><h3>Escojo los temas</h3><p>Cada artículo responde a algo que la gente escribe en Google, y lo acomodo en tu calendario.</p></div>
					<ul class="temas">{#each temas as [k, q]}<li><b>{k}</b><span>{q}</span></li>{/each}</ul>
				</li>
				<li>
					<div><h3>Escribo y publico</h3><p>Artículos completos, con su imagen y con la voz de tu marca. De uno a cinco por semana, tú decides.</p></div>
					<a class="muestra" href={H + 'software-comandas-restaurantes-frente-papel'}><img src="/portada/cocina.webp" width="760" height="560" alt="" loading="lazy" /><b>Software de comandas para restaurantes frente a papel</b><span>Publicado en el blog de Hyperion el 16 de noviembre</span></a>
				</li>
			</ol>
		</section>

		<section class="mandas">
			<img src="/portada/saluda.webp" width="440" height="440" alt="" loading="lazy" />
			<div>
				<h2>Pero el que manda eres tú.</h2>
				<p>Si quieres leer todo antes de que salga, apagas el piloto automático y cada artículo te espera en borrador.</p>
				<p>Tu página se queda como está. El blog toma el diseño de tu sitio y yo no toco nada más.</p>
			</div>
		</section>

		<section id="precios" class="precio">
			<h2>Un solo plan, todo incluido.</h2>
			<p class="cifra"><strong>$200</strong><span>MXN<br />al mes</span></p>
			<ul>{#each incluye as f}<li>{f}</li>{/each}</ul>
		</section>

		<section id="preguntas" class="preguntas">
			<h2>Lo que todos preguntan</h2>
			<div>{#each preguntas as [q, a]}<details name="faq"><summary>{q}</summary><p>{a}</p></details>{/each}</div>
		</section>
	</main>

	<footer>
		<h2>¿Empezamos?</h2>
		<div class="mostrador">
			<img src="/portada/cruzado.webp" width="760" height="428" alt="" loading="lazy" />
			{@render campo('sitio-pie')}
		</div>
		<div class="pie">
			<a class="marca" href="/" aria-label="Faro by Hyperion, inicio">{@render marca()}</a>
			<span>© 2026 <a href="https://www.hyperionmkt.com/">Hyperion Software</a>, Tijuana, México</span>
			<nav aria-label="Legal"><a href="https://www.hyperionmkt.com/faro/privacidad">Privacidad</a><a href="https://www.hyperionmkt.com/faro/terminos">Condiciones</a></nav>
		</div>
	</footer>
</div>

<style>
	:global(html:has(.faro)) { background: #e01a54; scroll-behavior: smooth; }
	.faro {
		--rosa: #e01a54; --hondo: #a90d3b; --palo: #ffc6d7; --tinta: #2a0d1a;
		--orilla: clamp(1.25rem, 3.4vw, 3rem);
		--sale: cubic-bezier(.16, 1, .3, 1);
		background: #fff; color: var(--tinta); font-family: 'Nunito Variable', sans-serif; font-size: 1.1875rem; line-height: 1.45; font-weight: 600; overflow-x: clip;
	}
	.faro ::selection { background: var(--tinta); color: #fff; }
	h1, h2, h3 { font-weight: 1000; letter-spacing: -.04em; line-height: .9; text-wrap: balance; }
	h2 { font-size: clamp(2.75rem, 7.6vw, 7rem); }
	p { text-wrap: pretty; }
	a:focus-visible, button:focus-visible, summary:focus-visible { outline: 4px solid var(--tinta); outline-offset: 4px; border-radius: 1rem; }

	/* encabezado */
	.hero { min-height: 100svh; display: flex; flex-direction: column; background: var(--rosa); color: #fff; padding: 0 var(--orilla) 1.75rem; }
	header { display: flex; align-items: center; gap: 2rem; height: 5.5rem; flex: none; font-size: 1.0625rem; font-weight: 800; }
	.marca { display: flex; align-items: center; gap: .6rem; font-size: 1.875rem; font-weight: 1000; letter-spacing: -.04em; white-space: nowrap; }
	.marca svg { width: 2.4rem; fill: currentColor; }
	.marca small { font-size: .875rem; font-weight: 800; letter-spacing: 0; }
	header nav { display: flex; gap: 2rem; margin-left: auto; }
	header nav a, .pie a:not(.marca) { text-decoration: underline transparent 3px; text-underline-offset: .35em; transition: text-decoration-color .2s; }
	header nav a:hover, .pie a:hover { text-decoration-color: currentColor; }
	.entrar { background: #fff; color: var(--rosa); padding: .7rem 1.4rem; border-radius: 99px; white-space: nowrap; transition: background .2s, color .2s; }
	.entrar:hover { background: var(--tinta); color: #fff; }

	/* portada */
	h1 { font-size: min(11vw, 18.5svh); text-align: center; max-width: 9.2em; margin: .5rem auto 0; line-height: .86; }
	.mostrador { position: relative; width: min(100%, 66rem); margin: auto auto 0; display: flex; flex-direction: column; align-items: center; }
	.mostrador img { width: min(47.5rem, 84svh, 100%); height: auto; margin: -3.4rem 0 -1.4rem 2%; position: relative; z-index: 1; pointer-events: none; transform-origin: 50% 100%; transition: transform .6s var(--sale); }
	.mostrador:has(input:focus) img { transform: rotate(-3deg) scale(1.03, .98); }
	.campo { width: 100%; display: flex; background: #fff; border-radius: 99px; padding: .6rem; height: 7rem; box-shadow: 0 1.1rem 0 var(--hondo); }
	.campo input { flex: 1; min-width: 0; background: none; border: 0; outline: 0; padding: 0 1rem 0 2rem; font: inherit; font-size: clamp(1.25rem, 2.2vw, 1.9375rem); font-weight: 800; color: var(--tinta); caret-color: var(--rosa); }
	.campo input::placeholder { color: #7d5264; opacity: 1; }
	.campo:has(input:focus-visible) { outline: 5px solid var(--tinta); outline-offset: 0; }
	.campo button { flex: none; background: var(--tinta); color: #fff; border-radius: 99px; padding: 0 2.25rem; font-size: clamp(1.125rem, 2.1vw, 1.8rem); font-weight: 900; letter-spacing: -.02em; cursor: pointer; transition: background .2s, transform .3s var(--sale); }
	.campo button:hover { background: var(--rosa); }
	.campo button:active { transform: scale(.97); }
	.oferta { text-align: center; font-size: 1.25rem; font-weight: 800; margin-top: 2.2rem; }

	/* artículos */
	.publicado { background: var(--palo); }
	.escena { position: relative; padding: 6rem var(--orilla) 0; overflow: clip; }
	.dicho p { max-width: 24rem; margin-top: 1.5rem; font-size: 1.375rem; font-weight: 700; line-height: 1.35; }
	.dicho .nota { font-size: 1rem; margin-top: .75rem; }
	.publicado ul { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 17rem), 1fr)); gap: 1.75rem; margin-top: 3rem; }
	.publicado li a { display: block; background: #fff; border-radius: 2rem; padding: .6rem .6rem 1.1rem; box-shadow: 0 1.4rem 2.2rem #a90d3b38; transition: background .2s, color .2s; }
	.publicado li a:hover { background: var(--tinta); color: #fff; }
	.publicado li a:hover span { color: var(--palo); }
	.publicado li img { width: 100%; height: auto; aspect-ratio: 19/13; object-fit: cover; border-radius: 1.5rem; }
	.publicado li b { display: block; padding: .8rem .75rem 0; font-size: 1.3125rem; line-height: 1.1; font-weight: 900; letter-spacing: -.015em; text-wrap: balance; }
	.publicado li span { display: block; padding: .3rem .75rem 0; font-size: 1rem; font-weight: 800; color: var(--hondo); }
	.asombro { display: block; width: min(24rem, 80vw); height: auto; margin: 3rem auto 0; }

	/* cómo funciona */
	.como { padding: 9rem var(--orilla) 8rem; }
	.como > h2 { color: var(--rosa); max-width: 11em; }
	.como ol { margin-top: 6rem; display: grid; gap: 6.5rem; }
	.como ol > li { display: grid; grid-template-columns: 5fr 6fr; gap: 3rem 5vw; align-items: center; }
	.como h3 { font-size: clamp(2.25rem, 4.4vw, 4rem); }
	.como ol p { max-width: 27rem; margin-top: 1.1rem; font-size: 1.3125rem; }
	.como dl, .temas { background: var(--palo); border-radius: 2.5rem; padding: 1.2rem 2.2rem; }
	.como dl > div, .temas li { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: baseline; gap: .1rem 1.5rem; padding: 1.05rem 0; }
	.como dl > div + div, .temas li + li { border-top: 3px solid #fff; }
	.como dt, .temas span { font-weight: 800; color: var(--hondo); }
	.como dd, .temas b { font-size: clamp(1.3125rem, 2.1vw, 1.875rem); font-weight: 900; letter-spacing: -.02em; line-height: 1.15; }
	.muestra { display: block; background: var(--palo); border-radius: 2.5rem; padding: .8rem .8rem 1.8rem; transition: background .2s, color .2s; }
	.muestra:hover { background: var(--tinta); color: #fff; }
	.muestra:hover span { color: var(--palo); }
	.muestra img { width: 100%; height: auto; aspect-ratio: 16/9; object-fit: cover; border-radius: 1.9rem; }
	.muestra b { display: block; padding: 1.2rem 1.4rem 0; font-size: clamp(1.5rem, 2.5vw, 2.25rem); line-height: 1.05; font-weight: 900; letter-spacing: -.025em; text-wrap: balance; }
	.muestra span { display: block; padding: .5rem 1.4rem 0; font-weight: 800; color: var(--hondo); }

	/* tú mandas */
	.mandas { background: var(--tinta); color: #fff; display: grid; grid-template-columns: 5fr 6fr; gap: 0 5vw; align-items: center; padding: 0 var(--orilla); }
	.mandas img { width: min(100%, 34rem); height: auto; justify-self: center; align-self: end; margin: -4.5rem 0 -.5rem; }
	.mandas > div { padding: 7rem 0; }
	.mandas p { max-width: 31rem; margin-top: 1.6rem; font-size: 1.375rem; line-height: 1.4; }

	/* precio */
	.precio { background: var(--palo); padding: 8rem var(--orilla) 7rem; display: grid; grid-template-columns: 1.25fr 1fr; gap: 1rem 5vw; align-items: end; }
	.precio h2 { grid-column: 1/-1; font-size: clamp(2.5rem, 5vw, 4.5rem); }
	.cifra { display: flex; align-items: flex-end; gap: 1.2rem; color: var(--rosa); }
	.cifra strong { font-size: clamp(8rem, 25vw, 23rem); line-height: .8; font-weight: 1000; letter-spacing: -.07em; margin-left: -.03em; }
	.cifra span { font-size: clamp(1.25rem, 2.2vw, 2rem); font-weight: 900; line-height: 1; color: var(--hondo); white-space: nowrap; }
	.precio li { padding: .95rem 0; font-size: 1.375rem; font-weight: 800; line-height: 1.2; }
	.precio li + li { border-top: 3px solid #fff; }

	/* preguntas */
	.preguntas { padding: 8rem var(--orilla); display: grid; grid-template-columns: 5fr 7fr; gap: 3rem 5vw; align-items: start; }
	.preguntas h2 { font-size: clamp(2.5rem, 5vw, 4.5rem); color: var(--rosa); }
	.preguntas details + details { border-top: 3px solid var(--palo); }
	.preguntas summary { display: flex; justify-content: space-between; gap: 1.5rem; align-items: center; padding: 1.35rem 0; font-size: clamp(1.3125rem, 2vw, 1.75rem); line-height: 1.15; font-weight: 900; letter-spacing: -.02em; cursor: pointer; list-style: none; transition: color .2s; }
	.preguntas summary::-webkit-details-marker { display: none; }
	.preguntas summary:hover { color: var(--rosa); }
	.preguntas summary::after { content: ''; flex: none; width: 1.5rem; height: 1.5rem; background: linear-gradient(var(--rosa), var(--rosa)) 50%/100% 5px no-repeat, linear-gradient(var(--rosa), var(--rosa)) 50%/5px 100% no-repeat; transition: background-size .3s var(--sale); }
	.preguntas details[open] summary::after { background-size: 100% 5px, 5px 0; }
	.preguntas details p { max-width: 38rem; padding-bottom: 1.75rem; }

	/* cierre */
	footer { background: var(--rosa); color: #fff; padding: 7rem var(--orilla) 2rem; }
	footer > h2 { text-align: center; font-size: min(13.4vw, 12rem); }
	footer .mostrador img { margin-top: -2.5rem; width: min(34rem, 100%); }
	.pie { display: flex; flex-wrap: wrap; justify-content: space-between; align-items: center; gap: 1rem 2rem; margin-top: 6rem; font-weight: 800; }
	.pie nav { display: flex; gap: 1.5rem; }

	@media (max-width: 899px) {
		header nav { display: none; }
		header { justify-content: space-between; height: 5rem; }
		h1 { font-size: min(17.5vw, 13svh); margin-top: 1rem; }
		.mostrador img { width: min(104%, 48svh); margin: -1.6rem 0 -.9rem; }
		.campo { height: 4.6rem; padding: .4rem; box-shadow: 0 .7rem 0 var(--hondo); }
		.campo input { padding: 0 .5rem 0 1.4rem; }
		.campo button { padding: 0 1.4rem; }
		.oferta { font-size: 1.1875rem; margin-top: 1.7rem; }
		footer .mostrador img { margin: 0 0 -.9rem; width: min(24rem, 88%); }
		.publicado ul { display: flex; gap: 1rem; margin: 2.5rem calc(var(--orilla) * -1) 0; padding: 0 var(--orilla) 2.5rem; overflow-x: auto; scroll-snap-type: x mandatory; scroll-padding: var(--orilla); scrollbar-width: none; }
		.publicado li { flex: 0 0 min(78vw, 20rem); scroll-snap-align: start; }
		.publicado li a { height: 100%; }
		.asombro { margin-top: 0; }
		.como { padding-block: 6rem; }
		.como ol { margin-top: 4rem; gap: 4.5rem; }
		.como ol > li, .mandas, .precio, .preguntas { grid-template-columns: minmax(0, 1fr); }
		.como dl, .temas { padding: .8rem 1.5rem; border-radius: 2rem; }
		.mandas > div { padding: 5rem 0 0; }
		.mandas img { order: 2; margin: 1rem 0 -1rem; width: min(100%, 24rem); }
		.precio, .preguntas { padding-block: 5.5rem; }
		.cifra { margin: 1.5rem 0; }
	}
	@media (max-width: 599px) {
		/* el botón baja: en un celular no caben la dirección y el botón en la misma línea */
		.campo { height: auto; flex-direction: column; background: none; padding: 0; gap: .8rem; box-shadow: none; border-radius: 2.2rem; }
		.campo input { flex: none; height: 4.4rem; background: #fff; border-radius: 99px; }
		.campo button { height: 4.2rem; font-size: 1.375rem; }
		.campo:has(input:focus-visible) { outline: 0; }
		.campo input:focus-visible { outline: 5px solid var(--tinta); }
		.campo button:hover { background: var(--tinta); }
	}

	@media (max-width: 359px) { header .marca small { display: none; } }
	@media (min-width: 900px) and (max-height: 760px) { header { height: 4.5rem; } .hero .campo { height: 5.4rem; } .hero .mostrador img { width: 74svh; } .oferta { margin-top: 1.8rem; } }

	@media (prefers-reduced-motion: no-preference) {
		/* la mascota sube desde atrás del campo y se recarga */
		.hero .mostrador img { animation: asoma .9s var(--sale) both; }
		@keyframes asoma { from { transform: translateY(34%) scale(.94, .8); clip-path: inset(-10% -10% 34%); } to { transform: none; clip-path: inset(-10% -10% 0); } }

		/* los artículos pasan volando alrededor de la mascota mientras bajas */
		@supports (animation-timeline: view()) {
			@media (min-width: 900px) and (min-height: 600px) {
				.publicado { height: 380vh; view-timeline: --pub block; }
				.escena { position: sticky; top: 0; height: 100vh; padding-top: 0; }
				.escena::before { content: ''; position: absolute; left: 33%; top: 24vh; width: 67vw; aspect-ratio: 1; border-radius: 50%; background: var(--rosa); }
				.dicho { position: absolute; left: var(--orilla); top: 12vh; width: 31vw; z-index: 3; }
				.dicho h2 { font-size: min(6.6vw, 14vh); }
				.publicado ul { display: block; margin: 0; }
				.publicado li { position: absolute; left: var(--x); top: 0; width: min(20vw, 40vh); animation: vuela linear both; animation-timeline: --pub; animation-range: cover var(--d) cover var(--h); }
				.publicado li:focus-within { animation: none; transform: translateY(30vh); z-index: 5; }
				@keyframes vuela { from { transform: translateY(104vh) rotate(calc(var(--r) * -1.6)); } to { transform: translateY(-120%) rotate(var(--r)); } }
				.asombro { position: absolute; left: 52%; bottom: -1vh; width: auto; height: 56vh; margin: 0; z-index: 2; pointer-events: none; }
			}
		}
	}
	@media (prefers-reduced-motion: reduce) {
		:global(html:has(.faro)) { scroll-behavior: auto; }
		.faro *, .faro ::after { transition: none !important; }
	}
</style>
