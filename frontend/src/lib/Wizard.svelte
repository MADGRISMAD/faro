<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Checkbox } from '$lib/components/ui/checkbox/index.js';
	import { Progress } from '$lib/components/ui/progress/index.js';
	import { X } from '@lucide/svelte';
	import { api } from '#lib/api';
	import Mostrador from './Mostrador.svelte';
	import { research, siteId, refreshSite, imageStyles, intentName } from '#lib/app';

	// Asistente de la primera vez: la IA propone y el cliente ajusta. Nada se escribe hasta el último paso.
	const steps = ['Tu negocio', 'Tu público', 'Tu voz', 'Imágenes', 'Temas', 'Ritmo'];
	let step = 0, busy = false, error = '', ready = false;
	let business = '', themes: string[] = [], newTheme = '', audience = '', location = '', tone = '', avoid = '';
	let images = true, style = 'memphis', notes = '';
	let dropped: Record<string, boolean> = {};
	let perWeek = 2, autopilot = true, autoPublish = true;

	$: p = $research?.research;
	$: sensitive = !!p?.sensitive;
	// Los valores sugeridos se cargan una sola vez; después manda lo que el cliente va editando.
	$: if (p && !ready) {
		ready = true;
		business = p.business;
		themes = [...p.offerings];
		audience = p.audience;
		location = p.location;
		tone = p.tone;
		avoid = $research?.avoid_topics || '';
		images = $research?.images_enabled ?? true;
		style = $research?.image_style || 'memphis';
		notes = $research?.image_notes || '';
		perWeek = $research?.posts_per_week || 2;
		autoPublish = !sensitive;
	}
	$: kept = (p?.topics || []).filter((t) => !dropped[t.title]).length;

	async function save(body: Record<string, unknown>) {
		await api(`/sites/${$siteId}/brand`, { method: 'PATCH', body: JSON.stringify(body) });
	}
	async function next() {
		busy = true;
		error = '';
		try {
			if (step === 0) await save({ business, themes });
			if (step === 1) await save({ audience, location });
			if (step === 2) await save({ tone, avoid_topics: avoid });
			if (step === 3) await save({ images_enabled: images, image_style: style, image_notes: notes });
			if (step === 4) await save({ remove_topics: Object.keys(dropped).filter((k) => dropped[k]) });
			step += 1;
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	async function finish() {
		busy = true;
		error = '';
		try {
			await save({ auto_publish: autoPublish });
			await api(`/sites/${$siteId}/autopilot`, { method: 'PATCH', body: JSON.stringify({ enabled: autopilot, posts_per_week: perWeek }) });
			await api(`/sites/${$siteId}/brand/confirm`, { method: 'POST' });
			await refreshSite();
		} catch (e) {
			error = (e as Error).message;
			busy = false;
		}
	}
	const addTheme = () => {
		if (newTheme.trim() && themes.length < 12) themes = [...themes, newTheme.trim()];
		newTheme = '';
	};
</script>

<Mostrador ancho={step === 3 || step === 4 ? '56rem' : '42rem'}>
	<div>
		<Progress value={((step + 1) / steps.length) * 100} max={100} aria-label="Avance del asistente: paso {step + 1} de {steps.length}" />
		<h1 class="mt-7">{steps[step]}</h1>
		<p>Esto entendí de <b>{$research?.domain}</b>. Corrige solo lo que no te cuadre.</p>
	</div>
	{#if step === 0}
		<Label class="flex-col items-start">¿Qué hace tu negocio?<Textarea rows={5} bind:value={business} /></Label>
		<div class="flex flex-col gap-3">
			<b>Lo que ofreces</b>
			<div class="chips">{#each themes as t, i}<Badge variant="secondary">{t}<button type="button" aria-label="Quitar {t}" onclick={() => (themes = themes.filter((_, j) => j !== i))}><X class="size-4" /></button></Badge>{/each}</div>
			<form class="flex gap-2" onsubmit={(e) => { e.preventDefault(); addTheme(); }}><Input bind:value={newTheme} placeholder="Agregar algo que ofreces" maxlength={100} aria-label="Agregar algo que ofreces" /><Button type="submit" variant="outline">Agregar</Button></form>
		</div>
	{:else if step === 1}
		<Label class="flex-col items-start">¿A quién le vendes?<Textarea rows={4} bind:value={audience} /></Label>
		<Label class="flex-col items-start">Ciudad o zona donde atiendes<Input bind:value={location} maxlength={160} /></Label>
	{:else if step === 2}
		<Label class="flex-col items-start">Voz y tono de tu marca<Input bind:value={tone} maxlength={160} /></Label>
		<Label class="flex-col items-start"><span>Temas a evitar <span class="suave">(opcional: competidores, precios, servicios que no ofreces)</span></span><Textarea rows={3} bind:value={avoid} /></Label>
	{:else if step === 3}
		<div class="flex items-center justify-between gap-6">
			<div><b>Crear una imagen de portada para cada artículo</b><p class="suave">Ilustración sin texto. Cuesta unos US$0.05 por artículo con su imagen.</p></div>
			<Switch bind:checked={images} aria-label="Crear una imagen de portada para cada artículo" />
		</div>
		{#if images}
			<div class="estilos">
				{#each imageStyles as s}
					<button type="button" aria-pressed={style === s.id} onclick={() => (style = s.id)}><img src="/estilos/{s.id}.jpg" width="480" height="270" loading="lazy" alt="" /><b>{s.name}</b><span>{s.hint}</span></button>
				{/each}
			</div>
			<Label class="flex-col items-start"><span>Instrucciones de imagen <span class="suave">(opcional)</span></span><Input bind:value={notes} maxlength={300} placeholder="Por ejemplo: siempre incluir plantas, colores cálidos" /></Label>
		{/if}
	{:else if step === 4}
		<p>Voy a escribir sobre estos temas, uno por uno. Quita los que no quieras: llevas {kept} y necesito al menos 3.</p>
		<div class="filas" style="margin-top:0">
			{#each p?.topics || [] as t}
				<Label class="fila cursor-pointer"><Checkbox class="size-6" checked={!dropped[t.title]} onCheckedChange={(v) => (dropped = { ...dropped, [t.title]: !v })} aria-label={t.title} /><div><b>{t.title}</b><span class="suave">{t.why}</span></div><Badge variant="secondary">{intentName[t.intent] || t.intent}</Badge></Label>
			{/each}
		</div>
	{:else}
		<div class="flex items-center justify-between gap-6">
			<div><b>Piloto automático</b><p class="suave">Escribo solo, a un ritmo moderado.</p></div>
			<Switch bind:checked={autopilot} aria-label="Piloto automático" />
		</div>
		{#if autopilot}
			<div class="flex flex-col gap-3">
				<b>Artículos por semana</b>
				<div class="flex gap-2">{#each [1, 2, 3] as n}<Button class="w-16" variant={perWeek === n ? 'default' : 'secondary'} aria-pressed={perWeek === n} onclick={() => (perWeek = n)}>{n}</Button>{/each}</div>
				<p class="suave">Las primeras dos semanas sale 1 por semana: un ritmo constante le sienta mejor a Google que publicar mucho de golpe.</p>
			</div>
			<div class="flex items-center justify-between gap-6">
				<div><b>Publicar sin que yo revise</b><p class="suave">{sensitive ? 'Tu sector es sensible (' + (p?.sensitive_reason || 'salud, legal o finanzas') + '): Google pide revisión de un profesional, así que todo queda en borrador.' : 'Si lo apagas, cada artículo queda en borrador hasta que lo apruebes.'}</p></div>
				<Switch bind:checked={autoPublish} disabled={sensitive} aria-label="Publicar sin que yo revise" />
			</div>
		{/if}
	{/if}
	{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}
	<div class="flex flex-wrap items-center justify-between gap-3">
		{#if step > 0}<Button variant="ghost" onclick={() => (step -= 1)} disabled={busy}>Atrás</Button>{:else}<span></span>{/if}
		{#if step < steps.length - 1}
			<Button class="h-13 px-7 text-lg" onclick={next} disabled={busy || (step === 4 && kept < 3)}>{busy ? 'Guardando…' : 'Se ve bien, continuar'}</Button>
		{:else}
			<Button class="h-13 px-7 text-lg" onclick={finish} disabled={busy}>{busy ? 'Iniciando…' : 'Empezar a escribir'}</Button>
		{/if}
	</div>
</Mostrador>
