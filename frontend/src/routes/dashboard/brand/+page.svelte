<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import * as AlertDialog from '$lib/components/ui/alert-dialog/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Textarea } from '$lib/components/ui/textarea/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Switch } from '$lib/components/ui/switch/index.js';
	import { Spinner } from '$lib/components/ui/spinner/index.js';
	import { X } from '@lucide/svelte';
	import { api } from '#lib/api';
	import { research, siteId, sites, refreshSite, imageStyles } from '#lib/app';

	let askReread = false;
	let editing = '', draft = '', error = '', saved = '', newTheme = '', notes = '', notesSite = '';
	$: p = $research?.research;
	$: domain = $sites.find((s) => s.id === $siteId)?.domain || '';
	$: reading = $research?.status === 'queued' || $research?.status === 'running';
	// las instrucciones de imagen se editan en línea; se recargan al cambiar de sitio
	$: if ($siteId !== notesSite && $research) {
		notesSite = $siteId;
		notes = $research.image_notes || '';
	}

	async function patch(body: Record<string, unknown>) {
		error = '';
		try {
			await api(`/sites/${$siteId}/brand`, { method: 'PATCH', body: JSON.stringify(body) });
			saved = 'Guardado';
			setTimeout(() => (saved = ''), 1500);
			await refreshSite();
		} catch (e) {
			error = (e as Error).message;
		}
	}
	function edit(key: string, value: string) {
		editing = key;
		draft = value;
	}
	async function commit() {
		await patch({ [editing]: draft });
		editing = '';
	}
	const addTheme = async () => {
		if (!newTheme.trim() || !p) return;
		await patch({ themes: [...p.offerings, newTheme.trim()] });
		newTheme = '';
	};
	async function reread() {
		error = '';
		try {
			await api(`/sites/${$siteId}/research`, { method: 'POST' });
			await refreshSite();
		} catch (e) {
			error = (e as Error).message;
		}
	}

	// «Profesional, innovador y accesible» → chips; un «en México» al final se muestra aparte
	const cap = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);
	function split(text: string) {
		const parts = text.replace(/\.$/, '').split(/,\s*|\s+y\s+|;\s*/).map((s) => s.trim()).filter(Boolean);
		let where = '';
		const m = parts.length ? parts[parts.length - 1].match(/^(.*\S)\s+en\s+(.+)$/) : null;
		if (m) {
			parts[parts.length - 1] = m[1];
			where = 'En ' + m[2];
		}
		return { items: parts.map(cap), where };
	}
	$: tone = split(p?.tone || '');
	$: audience = split(p?.audience || '');
</script>

{#snippet editBtn(key: string, value: string)}
	{#if editing === key}
		<span class="flex gap-2"><Button variant="ghost" size="sm" onclick={() => (editing = '')}>Cancelar</Button><Button size="sm" onclick={commit}>Guardar</Button></span>
	{:else}
		<Button variant="secondary" size="sm" onclick={() => edit(key, value)}>{value ? 'Editar' : 'Agregar'}</Button>
	{/if}
{/snippet}

<div class="titulo">
	<div><h1>Así entiendo tu negocio</h1><p>{#if reading}Estoy leyendo {domain}…{:else}Todo lo que escribo sale de aquí. Lo aprendí de {domain}; corrige lo que no te cuadre.{/if}</p></div>
	<div class="flex items-center gap-3">
		<span role="status" class="font-extrabold empty:hidden">{saved}</span>
		<Button variant="outline" disabled={reading} onclick={() => (askReread = true)}>{#if reading}<Spinner />{/if}Volver a leer mi sitio</Button>
	</div>
</div>
{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}

<AlertDialog.Root bind:open={askReread}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>¿Volver a leer tu sitio?</AlertDialog.Title>
			<AlertDialog.Description>Vuelvo a leer {domain} y reemplazo lo que ves aquí: tipo de negocio, tono, público y temas.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancelar</AlertDialog.Cancel>
			<AlertDialog.Action onclick={reread}>Volver a leer</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

{#if !p && $research?.status === 'none'}
	<Alert.Root role="status"><Alert.Description>Este sitio se dio de alta a mano, así que todavía no lo he leído. Usa «Volver a leer mi sitio» y lleno todo esto por ti.</Alert.Description></Alert.Root>
{:else if !p}
	<Alert.Root role="status"><Spinner /><Alert.Description>Todavía estoy analizando tu sitio…</Alert.Description></Alert.Root>
{:else}
	<div class="ficha">
		<div>
			<h2>Qué haces</h2>
			<div>{#if editing === 'business'}<Textarea bind:value={draft} rows={4} aria-label="Tipo de negocio" />{:else}<p class="text-2xl leading-snug font-extrabold tracking-tight">{p.business}</p>{/if}</div>
			{@render editBtn('business', p.business)}
		</div>
		<div>
			<h2>A quién le hablo</h2>
			<div>{#if editing === 'audience'}<Textarea bind:value={draft} rows={3} aria-label="Público objetivo" />{:else}<div class="chips">{#each audience.items as a}<Badge variant="secondary">{a}</Badge>{/each}</div>{#if audience.where}<p class="nota">{audience.where}</p>{/if}{/if}</div>
			{@render editBtn('audience', p.audience)}
		</div>
		<div>
			<h2>Cómo hablo</h2>
			<div>{#if editing === 'tone'}<Textarea bind:value={draft} rows={3} aria-label="Voz y tono" />{:else}<div class="chips">{#each tone.items as t}<Badge variant="secondary">{t}</Badge>{/each}</div>{/if}<p class="nota">Siempre en español de México.</p></div>
			{@render editBtn('tone', p.tone)}
		</div>
		<div>
			<h2>Dónde atiendes</h2>
			<div>{#if editing === 'location'}<Input bind:value={draft} maxlength={120} placeholder="Ciudad o zona que atiendes" aria-label="Zona de servicio" />{:else}<p>{p.location || 'No tengo una zona. Es opcional.'}</p>{/if}</div>
			{@render editBtn('location', p.location || '')}
		</div>
		<div>
			<h2>De qué escribo</h2>
			<div>
				<div class="chips">
					{#each p.offerings as t, i}
						<Badge variant="secondary">{t}<button type="button" aria-label="Quitar {t}" onclick={() => patch({ themes: p.offerings.filter((_, j) => j !== i) })}><X class="size-4" /></button></Badge>
					{/each}
				</div>
				<form class="mt-4 flex max-w-lg gap-2" onsubmit={(e) => { e.preventDefault(); addTheme(); }}>
					<Input bind:value={newTheme} placeholder="Agregar un tema" maxlength={100} aria-label="Nuevo tema clave" />
					<Button type="submit" variant="outline" disabled={!newTheme.trim()}>Agregar</Button>
				</form>
			</div>
		</div>
		<div>
			<h2>Qué no menciono</h2>
			<div>
				{#if editing === 'avoid_topics'}<Textarea bind:value={draft} rows={4} aria-label="Temas a evitar" placeholder="Por ejemplo: nombres de competidores, precios, servicios que no ofreces" />
				{:else if $research?.avoid_topics}<p class="whitespace-pre-wrap">{$research.avoid_topics}</p>
				{:else}<p>Nada por ahora. Puedes pedirme que evite competidores, precios o servicios que no ofreces.</p>{/if}
			</div>
			{@render editBtn('avoid_topics', $research?.avoid_topics || '')}
		</div>
		<div>
			<h2>Cómo ilustro</h2>
			<div>
				<p>Una portada por artículo, sin texto. Cuesta unos US$0.045 por imagen.</p>
				{#if $research?.images_enabled}
					<div class="estilos mt-5">
						{#each imageStyles as s}
							<button type="button" aria-pressed={$research?.image_style === s.id} onclick={() => patch({ image_style: s.id })}><img src="/estilos/{s.id}.jpg" width="480" height="270" loading="lazy" alt="" /><b>{s.name}</b><span>{s.hint}</span></button>
						{/each}
					</div>
					<form class="mt-6 grid gap-2" onsubmit={(e) => { e.preventDefault(); patch({ image_notes: notes }); }}>
						<Label for="notes">Instrucciones de imagen (opcional)</Label>
						<div class="flex gap-2"><Input id="notes" bind:value={notes} maxlength={300} placeholder="Por ejemplo: siempre incluir plantas, colores cálidos" /><Button type="submit" variant="outline" disabled={notes === ($research?.image_notes || '')}>Guardar</Button></div>
					</form>
				{/if}
			</div>
			<label class="flex cursor-pointer items-center gap-4 font-extrabold">{$research?.images_enabled ? 'Con imagen' : 'Sin imagen'}<Switch checked={$research?.images_enabled} onCheckedChange={(v) => patch({ images_enabled: v })} aria-label="Imágenes de tus artículos" /></label>
		</div>
	</div>
{/if}
