<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { onMount } from 'svelte';
	import { api } from '#lib/api';
	import { articles, sites, siteId, research, refreshSite, statusName, type Article } from '#lib/app';

	let selected: Article | null = null;
	let error = '', notice = '', busy = false, topic = '', showNew = false;
	$: published = $articles.filter((a) => a.status === 'published').length;
	$: site = $sites.find((s) => s.id === $siteId);
	// la portada llega después del texto: si el artículo abierto ya la tiene, se muestra sin recargar
	$: if (selected && !selected.has_image && $articles.some((x) => x.id === selected?.id && x.has_image)) selected.has_image = true;

	onMount(async () => {
		const id = new URLSearchParams(location.search).get('abrir');
		if (id) await open(id);
	});
	async function open(id: string) {
		error = '';
		selected = await api(`/articles/${id}`);
		window.scrollTo({ top: 0, behavior: 'smooth' });
	}
	async function save() {
		if (!selected) return;
		busy = true;
		error = '';
		try {
			await api(`/articles/${selected.id}`, { method: 'PATCH', body: JSON.stringify({ title: selected.title, slug: selected.slug, meta_description: selected.meta_description, summary: selected.summary, content: selected.content }) });
			notice = 'Cambios guardados.';
			await refreshSite();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	async function move(action: 'approve' | 'publish') {
		if (!selected) return;
		busy = true;
		error = '';
		try {
			await api(`/articles/${selected.id}/${action}`, { method: 'POST' });
			selected = await api(`/articles/${selected.id}`);
			notice = action === 'approve' ? 'Artículo aprobado.' : 'Artículo publicado.';
			await refreshSite();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	async function create() {
		busy = true;
		error = '';
		try {
			const p = $research?.research;
			await api(`/sites/${$siteId}/generations`, { method: 'POST', headers: { 'idempotency-key': crypto.randomUUID() }, body: JSON.stringify({ topic, business: p?.business || site?.brand_description || site?.name, audience: p?.audience || 'Clientes potenciales', keyword: null }) });
			topic = '';
			showNew = false;
			notice = 'La IA está escribiendo tu artículo. Aparece aquí en un momento.';
			await refreshSite();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	const url = (a: Article) => ($research?.blog_base ? `${$research.blog_base}/${a.slug}` : '#');
	const lock = () => selected?.status === 'published';
</script>

<div class="titulo">
	<div>
		<h1>Artículos</h1>
		<p>{#if $articles.length}{published} {published === 1 ? 'publicado' : 'publicados'} y {$articles.length - published} por revisar.{:else}Aquí aparece todo lo que escribo.{/if}</p>
	</div>
	<Button onclick={() => (showNew = !showNew)} aria-expanded={showNew}>+ Nuevo artículo</Button>
</div>
{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}
{#if notice}<Alert.Root role="status"><Alert.Description>{notice}</Alert.Description></Alert.Root>{/if}

{#if showNew}
	<form class="flex flex-wrap gap-2" onsubmit={(e) => { e.preventDefault(); create(); }}>
		<Input bind:value={topic} required maxlength={300} placeholder="¿De qué quieres escribir?" aria-label="Tema del artículo" class="h-14! min-w-60 flex-1 text-xl!" />
		<Button type="submit" class="h-14 px-7 text-lg" disabled={busy}>Escribir con IA</Button>
	</form>
{/if}

{#if selected}
	<section class="editor">
		<div class="flex items-start justify-between gap-4"><h2>{selected.title}</h2><Button variant="secondary" size="sm" onclick={() => (selected = null)}>Cerrar</Button></div>
		{#if Array.isArray(selected.review_notes) && selected.review_notes.length}
			<Alert.Root role="note">
				<Alert.Title>Revisa esto antes de publicar</Alert.Title>
				<Alert.Description>
					<ul class="list-disc pl-5">{#each selected.review_notes as n}<li>{n}</li>{/each}</ul>
					<p class="mt-2">No publico solo un artículo con estas notas. Al guardar tus cambios lo vuelvo a revisar.</p>
				</Alert.Description>
			</Alert.Root>
		{/if}
		{#if selected.has_image}<img class="foto" src={`/api/articles/${selected.id}/image`} alt="Portada del artículo" />{/if}
		<Label class="flex-col items-start">Título<Input bind:value={selected.title} disabled={lock()} /></Label>
		<Label class="flex-col items-start">Resumen<Textarea bind:value={selected.summary} disabled={lock()} /></Label>
		<Label class="flex-col items-start">Introducción<Textarea bind:value={selected.content.intro} disabled={lock()} /></Label>
		{#each selected.content.sections as section}
			<fieldset>
				<Label class="flex-col items-start">Encabezado<Input bind:value={section.heading} disabled={lock()} class="text-lg! font-black!" /></Label>
				{#each section.paragraphs as _, i}<Label class="flex-col items-start">Párrafo<Textarea bind:value={section.paragraphs[i]} disabled={lock()} /></Label>{/each}
				{#each section.bullets as _, i}<Label class="flex-col items-start">Viñeta<Input bind:value={section.bullets[i]} disabled={lock()} /></Label>{/each}
			</fieldset>
		{/each}
		{#each selected.content.faq as faq}
			<fieldset>
				<Label class="flex-col items-start">Pregunta<Input bind:value={faq.question} disabled={lock()} /></Label>
				<Label class="flex-col items-start">Respuesta<Textarea bind:value={faq.answer} disabled={lock()} /></Label>
			</fieldset>
		{/each}
		<fieldset>
			<legend class="sr-only">Cómo se ve en Google</legend>
			<h3>Cómo se ve en Google</h3>
			<Label class="flex-col items-start">Slug<Input bind:value={selected.slug} disabled={lock()} /></Label>
			<Label class="flex-col items-start">Meta description<Textarea bind:value={selected.meta_description} disabled={lock()} /></Label>
		</fieldset>
		<div class="acciones">
			{#if selected.status !== 'published'}<Button variant="secondary" onclick={save} disabled={busy}>Guardar cambios</Button>{/if}
			{#if selected.status === 'draft'}<Button onclick={() => move('approve')} disabled={busy}>Aprobar</Button>{/if}
			{#if selected.status === 'approved'}<Button onclick={() => move('publish')} disabled={busy}>Publicar</Button>{/if}
			{#if selected.status === 'published'}<Button href={url(selected)}>Ver en el blog</Button>{/if}
		</div>
	</section>
{/if}

<div class="filas" style="margin-top:0">
	{#each $articles as a}
		<button type="button" class="articulo" data-slot="item" onclick={() => open(a.id)}>
			{#if a.has_image}<img class="foto" src={`/api/articles/${a.id}/image`} alt="" loading="lazy" />{:else}<span class="sinfoto"><img src="/portada/cruzado.webp" width="760" height="428" alt="Sin imagen" loading="lazy" /></span>{/if}
			<span><b>{a.title}</b><span class="texto">{a.summary}</span></span>
			<span class="estado">
				<Badge variant={a.status === 'published' ? 'default' : 'secondary'}>{statusName[a.status]}</Badge>
				{#if typeof a.review_notes === 'number' && a.review_notes > 0}<Badge variant="outline">Por revisar</Badge>{/if}
				{#if a.published_at}<span class="suave">{new Date(a.published_at).toLocaleDateString('es-MX', { day: 'numeric', month: 'short', year: 'numeric' })}</span>{/if}
			</span>
		</button>
	{:else}
		<div class="vacio"><img src="/portada/saluda.webp" width="440" height="440" alt="" /><p>Aún no hay artículos. Dime de qué escribo.</p></div>
	{/each}
</div>
