<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import * as Table from '$lib/components/ui/table/index.js';
	import { Spinner } from '$lib/components/ui/spinner/index.js';
	import { onMount } from 'svelte';
	import { api } from '#lib/api';
	import { siteId } from '#lib/app';

	type Totals = { clicks: number; impressions: number; ctr: number; position: number };
	type Data = {
		configured: boolean; connected: boolean; property?: string; error?: string; range?: string; start?: string; end?: string;
		history?: { days_with_data: number; first?: string; last?: string } | null;
		totals?: Totals; previous?: Totals; series?: { date: string; clicks: number; impressions: number }[];
		queries?: { query: string; clicks: number; impressions: number; ctr: number; position: number }[];
		pages?: { page: string; clicks: number; impressions: number; ctr: number; position: number }[];
	};
	let range = '28d', data: Data | null = null, loading = true, error = '', notice = '', busy = false;
	const notes: Record<string, string> = { ok: 'Google conectado.', denied: 'No diste permiso en Google, así que no se conectó nada.', noproperty: 'Conectado, pero esa cuenta de Google no tiene este sitio verificado en Search Console.', error: 'No pude completar la conexión con Google. Inténtalo de nuevo.' };

	async function load() {
		loading = true;
		error = '';
		try {
			data = await api(`/sites/${$siteId}/analytics?range=${range}`);
		} catch (e) {
			error = (e as Error).message;
		} finally {
			loading = false;
		}
	}
	onMount(() => {
		const g = new URLSearchParams(location.search).get('google');
		if (g) notice = notes[g] || '';
		load();
	});
	async function connect() {
		busy = true;
		error = '';
		try {
			const r = await api(`/sites/${$siteId}/google/start`, { method: 'POST' });
			location.href = r.url;
		} catch (e) {
			error = (e as Error).message;
			busy = false;
		}
	}
	async function disconnect() {
		busy = true;
		try {
			await api(`/sites/${$siteId}/google`, { method: 'DELETE' });
			await load();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	const n = (v: number) => Math.round(v).toLocaleString('es-MX');
	const pct = (v: number) => (v * 100).toFixed(1) + ' %';
	// Cambio contra el periodo anterior; en posición, bajar es mejorar.
	function delta(cur: number, prev: number, lowerIsBetter = false, count = true) {
		// «nuevo» solo tiene sentido para conteos; en CTR y posición, sin periodo anterior no hay con qué comparar.
		if (!prev) return cur ? { text: count ? 'nuevo' : 'sin periodo anterior', good: true } : { text: '—', good: true };
		const d = ((cur - prev) / prev) * 100;
		return { text: (d >= 0 ? '+' : '') + d.toFixed(0) + ' %', good: lowerIsBetter ? d <= 0 : d >= 0 };
	}
	function spark(values: number[]) {
		if (values.length < 2) return '';
		const max = Math.max(...values, 1);
		return values.map((v, i) => `${(i / (values.length - 1)) * 100},${30 - (v / max) * 28}`).join(' ');
	}
	const fecha = (d?: string) => (d ? new Date(d + 'T12:00').toLocaleDateString('es-MX', { day: 'numeric', month: 'long' }) : '');
	let t: Totals | undefined, p: Totals | undefined;
	// En una propiedad de dominio, Google junta varios hosts (con y sin www): si hay más de uno, se muestra el host para no repetir «/».
	$: multiHost = new Set((data?.pages || []).map((x) => x.page.replace(/^https?:\/\//, '').split('/')[0])).size > 1;
	const pageLabel = (u: string, withHost: boolean) => {
		const m = u.match(/^https?:\/\/([^/]+)(\/.*)?$/);
		return m ? (withHost ? m[1] : '') + (m[2] || '/') : u;
	};
	$: t = data?.totals;
	$: p = data?.previous;
	$: cards = t && p ? [
		['Impresiones', n(t.impressions), delta(t.impressions, p.impressions), 'Veces que Google te mostró', (data?.series || []).map((x) => x.impressions)],
		['Clics', n(t.clicks), delta(t.clicks, p.clicks), 'Visitas que llegaron desde Google', (data?.series || []).map((x) => x.clicks)],
		['CTR', pct(t.ctr), delta(t.ctr, p.ctr, false, false), 'Qué tan seguido hacen clic', []],
		['Posición media', t.position ? t.position.toFixed(1) : '—', delta(t.position, p.position, true, false), 'Tu lugar promedio en Google', []]
	] as [string, string, { text: string; good: boolean }, string, number[]][] : [];
</script>

<div class="titulo">
	<div><h1>Cómo te va en Google</h1><p>{#if data?.start}Del {fecha(data.start)} al {fecha(data.end)}, con datos{:else}Con datos{/if} reales de Google Search Console.</p></div>
	{#if data?.connected && data.property}
		<div class="flex gap-2">{#each [['7d', '7 días'], ['28d', '28 días'], ['90d', '90 días']] as [r, name]}<Button size="sm" variant={range === r ? 'default' : 'secondary'} aria-pressed={range === r} onclick={() => { range = r; load(); }}>{name}</Button>{/each}</div>
	{/if}
</div>
{#if notice}<Alert.Root role="status"><Alert.Description>{notice}</Alert.Description></Alert.Root>{/if}
{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}

{#if loading}
	<p role="status" class="flex items-center gap-3 font-extrabold"><Spinner class="size-6" />Pidiendo tus datos a Google…</p>
{:else if data && !data.connected}
	<section class="listo">
		<h2>Conecta Google Search Console</h2>
		<p>Así ves cuántas veces te muestra Google, cuántos clics recibes y en qué lugar sales. Es solo lectura: no puedo cambiar nada de tu cuenta. Lee la <a class="enlace" href="https://www.hyperionmkt.com/faro/privacidad" target="_blank" rel="noopener">política de privacidad</a>.</p>
		<p>Tu sitio debe estar verificado en <b>search.google.com/search-console</b> con esa cuenta. Google tarda de 2 a 3 días en reportar, y un sitio nuevo necesita semanas para aparecer.</p>
		{#if data.configured}<Button class="mt-6" onclick={connect} disabled={busy}>{busy ? 'Abriendo Google…' : 'Conectar con Google'}</Button>
		{:else}<p><b>Todavía no se puede:</b> faltan las credenciales de Google en este servidor (ver <code>docs/DATOS.md</code>).</p>{/if}
	</section>
{:else if data && !data.property}
	<Alert.Root variant="destructive"><Alert.Description>{data.error}</Alert.Description></Alert.Root>
	<div class="flex flex-wrap gap-2"><Button onclick={connect} disabled={busy}>Conectar otra cuenta</Button><Button variant="ghost" onclick={disconnect} disabled={busy}>Desconectar</Button></div>
{:else if data}
	<div class="google">
		{#each cards as [label, value, d, hint, series]}
			<div>
				<b>{label}</b>
				<strong>{value}</strong>
				<span>{d.text} {d.text.includes('%') ? 'contra el periodo anterior' : ''}</span>
				{#if series.length > 1}<svg viewBox="0 0 100 32" preserveAspectRatio="none" aria-hidden="true"><polyline points={spark(series)} fill="none" stroke="currentColor" stroke-width="4" stroke-linejoin="round" stroke-linecap="round" vector-effect="non-scaling-stroke" /></svg>{:else}<p class="suave mt-3">{hint}</p>{/if}
			</div>
		{/each}
	</div>
	{#if !(data.totals?.impressions)}
		<Alert.Root role="status">
			<Alert.Title>La conexión funciona, pero Google no reporta impresiones en este periodo.</Alert.Title>
			<Alert.Description>
				{#if data.history && data.history.days_with_data > 0}
					Google sí tiene datos de este sitio: {data.history.days_with_data} días entre el {data.history.first} y el {data.history.last}. Prueba con 90 días.
				{:else}
					En los últimos 16 meses Google no tiene ni una impresión registrada para <b>{data.property}</b>. Es lo normal si la propiedad se verificó hace poco, si el sitio es nuevo o si todavía casi no sale en búsquedas: Search Console empieza a llenarse uno o dos días después de verificar y un sitio nuevo tarda semanas en aparecer. Consulto a Google cada hora, así que los números aparecerán solos.
				{/if}
			</Alert.Description>
		</Alert.Root>
	{/if}
	<section class="seccion">
		<h2>Con qué palabras te encuentran</h2>
		<Table.Root class="mt-3"><Table.Header><Table.Row><Table.Head>Búsqueda</Table.Head><Table.Head class="text-right">Clics</Table.Head><Table.Head class="text-right">Impresiones</Table.Head><Table.Head class="text-right">CTR</Table.Head><Table.Head class="text-right">Posición</Table.Head></Table.Row></Table.Header>
			<Table.Body>
				{#each data.queries || [] as q}<Table.Row><Table.Cell class="font-extrabold">{q.query}</Table.Cell><Table.Cell class="text-right">{n(q.clicks)}</Table.Cell><Table.Cell class="text-right">{n(q.impressions)}</Table.Cell><Table.Cell class="text-right">{pct(q.ctr)}</Table.Cell><Table.Cell class="text-right">{q.position.toFixed(1)}</Table.Cell></Table.Row>{:else}<Table.Row><Table.Cell colspan={5}>Sin datos todavía.</Table.Cell></Table.Row>{/each}
			</Table.Body>
		</Table.Root>
	</section>
	<section class="seccion">
		<h2>Tus páginas más vistas en Google</h2>
		<Table.Root class="mt-3"><Table.Header><Table.Row><Table.Head>Página</Table.Head><Table.Head class="text-right">Clics</Table.Head><Table.Head class="text-right">Impresiones</Table.Head><Table.Head class="text-right">CTR</Table.Head><Table.Head class="text-right">Posición</Table.Head></Table.Row></Table.Header>
			<Table.Body>
				{#each data.pages || [] as q}<Table.Row><Table.Cell class="font-extrabold">{pageLabel(q.page, multiHost)}</Table.Cell><Table.Cell class="text-right">{n(q.clicks)}</Table.Cell><Table.Cell class="text-right">{n(q.impressions)}</Table.Cell><Table.Cell class="text-right">{pct(q.ctr)}</Table.Cell><Table.Cell class="text-right">{q.position.toFixed(1)}</Table.Cell></Table.Row>{:else}<Table.Row><Table.Cell colspan={5}>Sin datos todavía.</Table.Cell></Table.Row>{/each}
			</Table.Body>
		</Table.Root>
	</section>
	<p class="suave flex flex-wrap items-center gap-3">Propiedad: {data.property}<Button variant="ghost" size="sm" onclick={disconnect} disabled={busy}>Desconectar Google</Button></p>
{/if}
