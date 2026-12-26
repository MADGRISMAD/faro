<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { api } from '#lib/api';
	import { sites, siteId, research, user, refreshSite, loadSites, shortDate } from '#lib/app';

	let confirmText = '', removing = false;
	let error = '', notice = '', canonical = '', prefix = '/blog', loaded = '';
	$: if (site && loaded !== site.id) {
		loaded = site.id;
		canonical = site.canonical_url;
		prefix = site.blog_prefix;
	}
	async function saveAddress() {
		if (!site) return;
		error = notice = '';
		try {
			await api(`/sites/${site.id}`, { method: 'PATCH', body: JSON.stringify({ name: site.name, domain: site.domain, canonical_url: canonical, blog_prefix: prefix, brand_description: site.brand_description, tone: site.tone }) });
			notice = 'Dirección guardada.';
			await loadSites();
		} catch (e) {
			error = (e as Error).message;
		}
	}
	$: site = $sites.find((s) => s.id === $siteId);
	$: left = $user?.budget_microusd != null ? ($user.budget_microusd - $user.spent_microusd - $user.reserved_microusd) / 1e6 : 0;
	async function removeSite() {
		if (!site) return;
		removing = true;
		error = notice = '';
		try {
			await api(`/sites/${site.id}?confirm=${encodeURIComponent(confirmText)}`, { method: 'DELETE' });
			confirmText = '';
			await loadSites();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			removing = false;
		}
	}
	let saved = '';
	async function perWeek(n: number) {
		error = '';
		saved = '';
		try {
			await api(`/sites/${$siteId}/autopilot`, { method: 'PATCH', body: JSON.stringify({ enabled: $research?.autopilot ?? true, posts_per_week: n }) });
			await refreshSite();
			const until = $research?.ramp_until;
			saved = until && n > 1 ? `Guardado. Hasta el ${shortDate(until)} sale 1 por semana (arranque); desde ese día, ${n} por semana. Tu calendario ya lo muestra.` : `Guardado: ${n} por semana. Tu calendario ya lo muestra.`;
		} catch (e) {
			error = (e as Error).message;
		}
	}
</script>

<div class="titulo"><div><h1>Ajustes</h1><p>Lo de {site?.domain}.</p></div></div>
{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}
{#if notice}<Alert.Root role="status"><Alert.Description>{notice}</Alert.Description></Alert.Root>{/if}

<div class="ficha">
	<div>
		<h2>Ritmo</h2>
		<div>
			<div class="flex flex-wrap gap-2">
				{#each [1, 2, 3, 5] as n}<Button variant={$research?.posts_per_week === n ? 'default' : 'secondary'} aria-pressed={$research?.posts_per_week === n} onclick={() => perWeek(n)}>{n} por semana</Button>{/each}
			</div>
			{#if saved}<p role="status" class="mt-4 font-extrabold">{saved}</p>{/if}
			<p class="nota max-w-2xl">Un blog nuevo empieza con 1 por semana durante dos semanas; si ya tiene 5 o más artículos publicados, arranca directo. Nunca más de 5 por semana: un ritmo constante le sienta mejor a Google que publicar mucho de golpe.</p>
		</div>
	</div>
	<div>
		<h2>Dirección del blog</h2>
		<form class="grid max-w-xl gap-4" onsubmit={(e) => { e.preventDefault(); saveAddress(); }}>
			<div class="grid gap-2"><Label for="canonical">URL de tu sitio</Label><Input id="canonical" bind:value={canonical} required /></div>
			<div class="grid gap-2"><Label for="prefix">Ruta del blog</Label><Input id="prefix" bind:value={prefix} required /></div>
			<p class="nota">Se usa en los enlaces, el sitemap y los datos para Google.</p>
			<Button type="submit" variant="outline" class="justify-self-start">Guardar dirección</Button>
		</form>
	</div>
	<div>
		<h2>Conexión</h2>
		<p>{$research?.connected ? 'Tu blog está conectado a tu dominio.' : 'Tu blog aún no está en tu dominio.'} <a class="enlace" href="/dashboard/conectar">{$research?.connected ? 'Ver la conexión' : 'Conectarlo'}</a></p>
	</div>
	<div>
		<h2>Uso de IA</h2>
		<p>{#if $user && $user.budget_microusd == null}<b>Sin límite.</b>{:else}Te quedan <b>US${left.toFixed(2)}</b> de crédito.{/if} Llevas US${($user?.spent_microusd / 1e6 || 0).toFixed(3)}. Cada artículo con su imagen cuesta alrededor de US$0.05.</p>
	</div>
	<div>
		<h2>Quitar este sitio</h2>
		<form class="grid max-w-xl gap-3" onsubmit={(e) => { e.preventDefault(); removeSite(); }}>
			<p>Se borran sus artículos, imágenes y planes, y no se puede deshacer. El blog que tengas en tu dominio deja de recibir datos. Lo que ya gastaste en IA se conserva en tu consumo.</p>
			<Label for="confirm"><span>Escribe <b>{site?.domain}</b> para confirmar</span></Label>
			<Input id="confirm" bind:value={confirmText} autocomplete="off" autocapitalize="off" spellcheck={false} />
			<Button type="submit" variant="destructive" class="justify-self-start" disabled={removing || confirmText.trim().toLowerCase().replace(/^www\./, '') !== site?.domain}>{removing ? 'Quitando…' : 'Quitar este sitio'}</Button>
		</form>
	</div>
</div>
