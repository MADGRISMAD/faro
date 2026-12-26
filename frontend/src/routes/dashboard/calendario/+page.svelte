<script lang="ts">
	import { Button } from '$lib/components/ui/button/index.js';
	import { ChevronLeft, ChevronRight } from '@lucide/svelte';
	import { calendar, intentName } from '#lib/app';

	type Pieza = { kind: string; title: string; status?: string; id?: string; has_image?: boolean; note?: string };
	const now = new Date();
	let year = now.getFullYear(), month = now.getMonth();
	const key = (d: Date) => `${d.getFullYear()}-${d.getMonth() + 1}-${d.getDate()}`;
	$: monthName = new Date(year, month, 1).toLocaleDateString('es-MX', { month: 'long', year: 'numeric' }).replace(/^./, (c) => c.toUpperCase()).replace(' de ', ' ');
	$: offset = (new Date(year, month, 1).getDay() + 6) % 7; // la semana empieza en lunes
	$: weeks = Math.ceil((offset + new Date(year, month + 1, 0).getDate()) / 7);
	$: days = Array.from({ length: weeks * 7 }, (_, i) => new Date(year, month, 1 - offset + i));
	$: byDay = (() => {
		const m: Record<string, Pieza[]> = {};
		const put = (at: string, v: any) => (m[key(new Date(at))] ||= []).push(v);
		$calendar?.articles.forEach((a) => put(a.at, { kind: 'article', title: a.title, status: a.status, id: a.id, has_image: a.has_image }));
		$calendar?.generating.forEach((g) => put(g.at, { kind: 'generating', title: g.title }));
		$calendar?.upcoming.forEach((u) => put(u.at, { kind: 'plan', title: u.title, note: intentName[u.intent] }));
		return m;
	})();
	const shift = (n: number) => {
		const d = new Date(year, month + n, 1);
		year = d.getFullYear();
		month = d.getMonth();
	};
	const today = key(now);
	const label: Record<string, string> = { published: 'Publicado', draft: 'Borrador', approved: 'Aprobado' };
</script>

{#snippet pieza(it: Pieza)}
	{#if it.kind === 'article'}
		<a class="pieza {it.status}" href={`/dashboard/articulos?abrir=${it.id}`}>{#if it.has_image}<img src={`/api/articles/${it.id}/image`} alt="" loading="lazy" />{/if}<b>{it.title}</b>{label[it.status || ''] || ''}</a>
	{:else if it.kind === 'generating'}
		<div class="pieza generating"><b>{it.title}</b>Escribiendo…</div>
	{:else}
		<div class="pieza plan"><b>{it.title}</b>{it.note}</div>
	{/if}
{/snippet}

<div class="titulo">
	<div><h1>{monthName}</h1><p>Aquí ves cuándo sale cada artículo. Los planeados los escribo solo cuando les toca.</p></div>
	<div class="flex items-center gap-2">
		<Button variant="secondary" size="icon-sm" aria-label="Mes anterior" onclick={() => shift(-1)}><ChevronLeft /></Button>
		<Button variant="secondary" size="sm" onclick={() => { year = now.getFullYear(); month = now.getMonth(); }}>Hoy</Button>
		<Button variant="secondary" size="icon-sm" aria-label="Mes siguiente" onclick={() => shift(1)}><ChevronRight /></Button>
	</div>
</div>

<div class="clave"><span class="pieza published">Publicado</span><span class="pieza draft">Borrador</span><span class="pieza generating">Escribiendo</span><span class="pieza plan">Planeado</span></div>

<div class="mes">
	{#each ['Lunes', 'Martes', 'Miércoles', 'Jueves', 'Viernes', 'Sábado', 'Domingo'] as d}<div class="semana">{d.slice(0, 3)}</div>{/each}
	{#each days as d}
		<div class="celda" class:fuera={d.getMonth() !== month}>
			<span class="num" class:hoy={key(d) === today} aria-label={key(d) === today ? `${d.getDate()}, hoy` : undefined}>{d.getDate()}</span>
			{#each byDay[key(d)] || [] as it}{@render pieza(it)}{/each}
		</div>
	{/each}
</div>

<!-- En el celular siete columnas no se leen: solo los días que tienen algo -->
<div class="agenda filas">
	{#each days.filter((d) => d.getMonth() === month && byDay[key(d)]) as d}
		<div class="fila"><span class="dia"><strong>{d.getDate()}</strong>{key(d) === today ? 'hoy' : d.toLocaleDateString('es-MX', { weekday: 'long' })}</span><div>{#each byDay[key(d)] as it}{@render pieza(it)}{/each}</div></div>
	{:else}
		<p class="py-4">Este mes no tiene nada programado.</p>
	{/each}
</div>
