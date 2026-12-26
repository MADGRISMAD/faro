<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import * as AlertDialog from '$lib/components/ui/alert-dialog/index.js';
	import { RadioGroup, RadioGroupItem } from '$lib/components/ui/radio-group/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Badge } from '$lib/components/ui/badge/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { onMount } from 'svelte';
	import { api } from '#lib/api';
	import { siteId, sites } from '#lib/app';

	type Post = { title: string; status: string; url: string; error: string; at: string };
	type Data = { configured: boolean; status: 'none' | 'choosing' | 'connected' | 'broken'; page_name?: string; error?: string; choices: { id: string; name: string }[]; posts: Post[]; unshared: { id: string; title: string; published_at: string }[] };
	let askDisconnect = false;
	let data: Data | null = null, error = '', notice = '', busy = false, pick = '', loadedFor = '';
	const notes: Record<string, string> = {
		ok: 'Facebook conectado. Desde ahora, cada artículo que se publique se compartirá en tu página.',
		elegir: 'Elige en qué página quieres que se compartan tus artículos.',
		denied: 'No diste permiso en Facebook, así que no se conectó nada.',
		nopages: 'Esa cuenta de Facebook no administra ninguna página donde pueda publicar. Revisa que seas administrador de la página.',
		error: 'No se pudo conectar Facebook. Inténtalo de nuevo.'
	};
	const statusName: Record<string, string> = { pending: 'En cola', sending: 'Enviando', sent: 'Publicado', failed: 'No se publicó', unknown: 'Revisa tu página', cancelled: 'Cancelado' };
	$: domain = $sites.find((s) => s.id === $siteId)?.domain || '';

	async function load() {
		const id = $siteId;
		error = '';
		try {
			const r = await api(`/sites/${id}/facebook`);
			if (id === $siteId) data = r; // si cambiaste de sitio mientras cargaba, se ignora la respuesta vieja
		} catch (e) {
			error = (e as Error).message;
		}
	}
	onMount(() => {
		const f = new URLSearchParams(location.search).get('facebook');
		if (f) notice = notes[f] || '';
		// se recarga al cambiar de sitio en la barra lateral
		return siteId.subscribe((id) => {
			if (!id || id === loadedFor) return;
			loadedFor = id;
			data = null;
			load();
		});
	});
	async function run(fn: () => Promise<void>) {
		busy = true;
		error = '';
		try {
			await fn();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	const connect = () => run(async () => {
		const r = await api(`/sites/${$siteId}/facebook/start`, { method: 'POST' });
		location.href = r.url;
	});
	const choose = () => run(async () => {
		await api(`/sites/${$siteId}/facebook/page`, { method: 'POST', body: JSON.stringify({ page_id: pick }) });
		notice = notes.ok;
		await load();
	});
	const share = (ids: string[]) => run(async () => {
		const r = await api(`/sites/${$siteId}/facebook/share`, { method: 'POST', body: JSON.stringify({ article_ids: ids }) });
		notice = r.queued > 1 ? `Listo: ${r.queued} artículos en cola. El primero sale en un minuto y los demás uno cada 2 horas, para no llenar tu página de golpe.` : 'Listo: sale en tu página en un minuto.';
		await load();
	});
	const disconnect = () => run(async () => {
		await api(`/sites/${$siteId}/facebook`, { method: 'DELETE' });
		notice = '';
		await load();
	});
	const when = (s: string) => new Date(s).toLocaleDateString('es-MX', { day: 'numeric', month: 'short', hour: 'numeric', minute: '2-digit' });
</script>

<div class="titulo"><div><h1>Redes sociales</h1><p>Cada artículo que publico en {domain || 'tu sitio'} lo comparto en tus redes, con su portada y el enlace.</p></div></div>
{#if notice}<Alert.Root role="status"><Alert.Description>{notice}</Alert.Description></Alert.Root>{/if}
{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}

<AlertDialog.Root bind:open={askDisconnect}>
	<AlertDialog.Content>
		<AlertDialog.Header>
			<AlertDialog.Title>¿Desconectar Facebook?</AlertDialog.Title>
			<AlertDialog.Description>Dejo de compartir tus artículos en Facebook. Lo que ya se publicó en tu página no se borra.</AlertDialog.Description>
		</AlertDialog.Header>
		<AlertDialog.Footer>
			<AlertDialog.Cancel>Cancelar</AlertDialog.Cancel>
			<AlertDialog.Action onclick={disconnect}>Desconectar</AlertDialog.Action>
		</AlertDialog.Footer>
	</AlertDialog.Content>
</AlertDialog.Root>

<section class="listo">
	<h2>Facebook</h2>
	{#if !data}
		<p>Cargando…</p>
	{:else if !data.configured}
		<p>La conexión con Facebook se está terminando de configurar en el servidor. Muy pronto podrás usarla.</p>
	{:else if data.status === 'choosing' && data.choices.length}
		<p><b>¿En qué página publico?</b></p>
		<RadioGroup bind:value={pick} class="my-5 gap-2">
			{#each data.choices as c}<Label class="rounded-full bg-white px-5 py-3.5"><RadioGroupItem value={c.id} />{c.name}</Label>{/each}
		</RadioGroup>
		<div class="flex flex-wrap gap-2"><Button disabled={!pick || busy} onclick={choose}>Usar esta página</Button><Button variant="ghost" disabled={busy} onclick={connect}>Volver a autorizar</Button></div>
	{:else if data.status === 'connected'}
		<p class="text-xl">Conectado a <b>{data.page_name}</b></p>
		<p>Comparto solo los artículos que se publiquen desde ahora; los anteriores los puedes compartir abajo. Si un artículo queda en borrador, espero a que lo publiques.</p>
		<div class="mt-5 flex flex-wrap gap-2"><Button variant="outline" disabled={busy} onclick={connect}>Cambiar de página</Button><Button variant="ghost" disabled={busy} onclick={() => (askDisconnect = true)}>Desconectar</Button></div>
	{:else if data.status === 'broken'}
		<p><b>La conexión dejó de funcionar.</b> {data.error || 'Facebook ya no deja publicar en tu página.'} Suele pasar si cambiaste tu contraseña de Facebook o quitaste el permiso.</p>
		<div class="mt-5 flex flex-wrap gap-2"><Button disabled={busy} onclick={connect}>Volver a conectar</Button><Button variant="ghost" disabled={busy} onclick={() => (askDisconnect = true)}>Desconectar</Button></div>
	{:else}
		<p>Entras con tu cuenta y eliges la página de tu negocio. Cuando sale un artículo, lo comparto ahí con un texto corto. Nunca publico en tu perfil personal.</p>
		<Button class="mt-6" disabled={busy} onclick={connect}>Conectar Facebook</Button>
	{/if}
</section>

{#if data?.status === 'connected' && data.unshared.length}
	<section class="seccion">
		<div class="titulo">
			<div><h2>Aún no están en Facebook</h2><p>Los que publicaste antes de conectar, o los que no se pudieron compartir.</p></div>
			{#if data.unshared.length > 1}<Button disabled={busy} onclick={() => share(data?.unshared.map((a) => a.id) || [])}>Compartir todos ({data.unshared.length})</Button>{/if}
		</div>
		<div class="filas">
			{#each data.unshared as a}
				<div class="fila"><div><b>{a.title}</b><span class="suave">Publicado el {when(a.published_at)}</span></div><Button variant="secondary" size="sm" disabled={busy} onclick={() => share([a.id])}>Compartir</Button></div>
			{/each}
		</div>
		{#if data.unshared.length > 1}<p class="suave mt-3">Si los compartes todos, sale uno cada 2 horas.</p>{/if}
	</section>
{/if}

{#if data?.posts.length}
	<section class="seccion">
		<h2>Lo que he compartido</h2>
		<div class="filas">
			{#each data.posts as p}
				<div class="fila flex-wrap">
					<div class="min-w-60!"><b>{p.title}</b><span class="suave">{p.status === 'pending' && new Date(p.at) > new Date() ? 'Programado para el ' + when(p.at) : when(p.at)}{#if p.error}. {p.error}{/if}</span></div>
					<Badge variant={p.status === 'sent' ? 'default' : p.status === 'failed' || p.status === 'unknown' ? 'destructive' : 'secondary'}>{statusName[p.status] || p.status}</Badge>
					{#if p.url}<a class="enlace" href={p.url} target="_blank" rel="noopener noreferrer">Ver en Facebook</a>{/if}
				</div>
			{/each}
		</div>
	</section>
{/if}

<p class="suave seccion">Instagram, LinkedIn y Google Business llegan después, sin costo extra.</p>
