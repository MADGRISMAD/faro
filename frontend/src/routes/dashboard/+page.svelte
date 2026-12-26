<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Spinner } from '$lib/components/ui/spinner/index.js';
	import { api } from '#lib/api';
	import { research, calendar, articles, siteId, sites, refreshSite, intentName, shortDate } from '#lib/app';

	let error = '', seo: { configured: boolean; connected: boolean; property?: string; totals?: { clicks: number; impressions: number; position: number } } | null = null, seoBusy = false;

	$: r = $research;
	$: cal = $calendar;
	$: domain = $sites.find((s) => s.id === $siteId)?.domain || '';
	$: published = $articles.filter((a) => a.status === 'published').sort((a, b) => (b.published_at || '').localeCompare(a.published_at || ''));
	$: drafts = $articles.filter((a) => a.status !== 'published');
	$: latest = published[0];
	$: upcoming = cal?.upcoming || [];
	$: next = upcoming[0];
	$: draft = drafts[0];
	$: working = r && (r.status === 'queued' || r.status === 'running');
	$: mode = !r?.autopilot ? 'off' : r.auto_publish ? 'auto' : 'draft';

	const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
	const longDate = (s: string) => new Date(s).toLocaleDateString('es-MX', { weekday: 'long', day: 'numeric', month: 'long' }).replace(',', '');
	const parts = (s: string) => {
		const d = new Date(s);
		return { dow: d.toLocaleDateString('es-MX', { weekday: 'short' }).replace('.', ''), day: d.getDate(), mon: d.toLocaleDateString('es-MX', { month: 'short' }).replace('.', '') };
	};

	// Mini calendario: el mes de la próxima publicación (o el actual), con los días que tienen publicación.
	$: ref = next ? new Date(next.at) : new Date();
	$: year = ref.getFullYear();
	$: month = ref.getMonth();
	$: offset = (new Date(year, month, 1).getDay() + 6) % 7;
	$: days = Array.from({ length: new Date(year, month + 1, 0).getDate() }, (_, i) => i + 1);
	$: marked = (() => {
		const set: number[] = [];
		const add = (at: string) => {
			const d = new Date(at);
			if (d.getFullYear() === year && d.getMonth() === month && !set.includes(d.getDate())) set.push(d.getDate());
		};
		upcoming.forEach((u) => add(u.at));
		(cal?.articles || []).forEach((a) => a.status === 'published' && add(a.at));
		return set;
	})();
	$: monthName = cap(new Date(year, month, 1).toLocaleDateString('es-MX', { month: 'long' }));

	async function loadSeo() {
		if (!$siteId) return;
		try {
			seo = await api(`/sites/${$siteId}/analytics?range=28d`);
		} catch {
			seo = null;
		}
	}
	$: if ($siteId) loadSeo();

	async function connectGoogle() {
		seoBusy = true;
		try {
			if (!seo?.configured) {
				location.href = '/dashboard/analytics';
				return;
			}
			const g = await api(`/sites/${$siteId}/google/start`, { method: 'POST' });
			location.href = g.url;
		} catch (e) {
			error = (e as Error).message;
			seoBusy = false;
		}
	}
	async function toggle(enabled: boolean) {
		error = '';
		try {
			await api(`/sites/${$siteId}/autopilot`, { method: 'PATCH', body: JSON.stringify({ enabled, posts_per_week: r?.posts_per_week || 2 }) });
			await refreshSite();
		} catch (e) {
			error = (e as Error).message;
		}
	}
	const n = (v: number) => Math.round(v).toLocaleString('es-MX');
</script>

{#if working}
	<Alert.Root role="status"><Spinner /><Alert.Description>Leyendo tu sitio, entendiendo tu negocio y eligiendo los primeros temas… tarda menos de un minuto.</Alert.Description></Alert.Root>
{:else if r?.status === 'failed'}
	<Alert.Root variant="destructive"><Alert.Description>{r.error || 'No pude analizar el sitio.'}</Alert.Description></Alert.Root>
{:else if r}
	{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}

	<section class="turno">
		<div class="turno-alto">
			<div>
				<h1>{cal?.generating.length ? 'Estoy escribiendo.' : next ? `Tu próximo artículo sale el ${longDate(next.at)}.` : 'No hay nada programado.'}</h1>
				<p>{#if mode === 'off'}El piloto automático está apagado: no escribo nada hasta que lo enciendas o crees un artículo.{:else}Escribo, ilustro y {mode === 'auto' ? 'publico' : 'dejo en borrador'} en {domain}. Tú solo revisas si quieres.{/if}</p>
			</div>
			<label class="piloto">
				<span><b>Piloto automático</b>{mode === 'auto' ? 'Encendido, publica solo' : mode === 'draft' ? 'Encendido, deja borradores' : 'Apagado'}</span>
				<Switch checked={r.autopilot} onCheckedChange={(v) => toggle(v)} aria-label="Piloto automático" />
			</label>
		</div>
		<div class="turno-bajo">
			<img class:trabajando={!!cal?.generating.length} src="/portada/cruzado.webp" width="760" height="428" alt="" />
			<div class="turno-fila">
				{#if cal?.generating.length}
					<div><b>{cal.generating[0].title}</b>{r.images_pending ? 'Preparando su imagen…' : 'Redactando el artículo…'}</div><Spinner class="size-7" />
				{:else if draft}
					<div><b>{draft.title}</b>Borrador listo para que lo revises</div><Button href="/dashboard/articulos?abrir={draft.id}">Ver borrador</Button>
				{:else if next}
					<div><b>{next.title}</b>Para quien busca «{next.keyword}»</div><Button href="/dashboard/calendario">Ver calendario</Button>
				{:else}
					<div><b>{r.autopilot ? 'Planeo los próximos temas en cuanto termino cada artículo.' : 'Enciende el piloto automático y me pongo a escribir.'}</b></div><Button href="/dashboard/articulos">Escribir uno ahora</Button>
				{/if}
			</div>
		</div>
	</section>

	{#if !r.connected}
		<Alert.Root role="status">
			<Alert.Title>Tu blog ya funciona, pero aún no está en tu sitio.</Alert.Title>
			<Alert.Description>Si abres {r.canonical_url}{r.blog_prefix} hoy verás un 404. <a class="enlace" href="/dashboard/conectar">Conéctalo en 2 minutos</a></Alert.Description>
		</Alert.Root>
	{/if}
	{#if r.research?.sensitive && !r.auto_publish}
		<Alert.Root role="status">
			<Alert.Title>Tu sector es sensible ({r.research.sensitive_reason || 'salud, legal o finanzas'}).</Alert.Title>
			<Alert.Description>Google pide experiencia y revisión de un profesional en estos temas, así que los artículos quedan en borrador hasta que los apruebes.</Alert.Description>
		</Alert.Root>
	{/if}

	<p class="resumen">
		Llevas <b>{published.length}</b> {published.length === 1 ? 'artículo publicado' : 'artículos publicados'}, <b>{drafts.length}</b> por revisar y <b>{upcoming.length}</b> {upcoming.length === 1 ? 'programado' : 'programados'}. {(r.effective_per_week ?? r.posts_per_week) === 1 ? 'Sale' : 'Salen'} <b>{r.effective_per_week ?? r.posts_per_week}</b> por semana{r.ramp_until && r.posts_per_week > 1 ? `, y ${r.posts_per_week} desde el ${shortDate(r.ramp_until)}` : ''}.
	</p>

	<div class="dos">
		<section>
			<h2>Lo que sigue</h2>
			<div class="filas">
				{#each upcoming.slice(0, 5) as u}
					{@const d = parts(u.at)}
					<div class="fila"><span class="dia"><strong>{d.day}</strong>{d.dow}, {d.mon}</span><div><b>{u.title}</b><span class="suave">{intentName[u.intent] || u.intent}: {u.keyword}</span></div></div>
				{:else}
					<p class="py-3">{r.autopilot ? 'Todavía estoy pensando los próximos temas.' : 'Nada por ahora.'}</p>
				{/each}
			</div>
			{#if upcoming.length}<a class="enlace" href="/dashboard/calendario">Ver {upcoming.length === 1 ? 'el que está' : `los ${upcoming.length}`} en el calendario</a>{/if}
		</section>

		<div class="flex flex-col gap-12">
			<section>
				<h2>{monthName}</h2>
				<div class="minical" data-testid="minical">
					{#each ['L', 'M', 'M', 'J', 'V', 'S', 'D'] as w}<span class="letra">{w}</span>{/each}
					{#each Array(offset) as _}<span></span>{/each}
					{#each days as d}<span data-marked={marked.includes(d)}>{d}</span>{/each}
				</div>
				<p class="suave mt-3">En rosa, los días con publicación.</p>
			</section>
			<section>
				<h2>En Google</h2>
				{#if seo?.connected && seo.property && seo.totals}
					<div class="cifras">
						<span><strong>{n(seo.totals.clicks)}</strong>clics</span>
						<span><strong>{n(seo.totals.impressions)}</strong>impresiones</span>
						<span><strong>{seo.totals.position ? seo.totals.position.toFixed(1) : '—'}</strong>posición media</span>
					</div>
					<p class="mt-4"><a class="enlace" href="/dashboard/analytics">Ver los últimos 28 días</a></p>
				{:else}
					<p class="mt-3 mb-4">Conecta Google Search Console para ver cuánta gente te encuentra y con qué palabras.</p>
					<Button variant="outline" onclick={connectGoogle} disabled={seoBusy}>{seoBusy ? 'Abriendo…' : 'Conectar Search Console'}</Button>
				{/if}
			</section>
		</div>
	</div>

	{#if latest}
		<section class="ultimo mt-8" data-testid="latest">
			<div>{#if latest.has_image}<img class="foto" src={`/api/articles/${latest.id}/image`} alt="" loading="lazy" />{:else}<span class="sinfoto"><img src="/portada/cruzado.webp" width="760" height="428" alt="Sin imagen" loading="lazy" /></span>{/if}</div>
			<div>
				<h2>{latest.title}</h2>
				<p>{latest.published_at ? `Lo publiqué el ${shortDate(latest.published_at)}. ` : ''}{latest.summary}</p>
				<div class="flex flex-wrap gap-2"><Button href="{r.blog_base}/{latest.slug}" target="_blank" rel="noopener">Ver en el sitio</Button><Button variant="ghost" href="/dashboard/articulos?abrir={latest.id}">Abrir aquí</Button></div>
			</div>
		</section>
	{/if}
{/if}
