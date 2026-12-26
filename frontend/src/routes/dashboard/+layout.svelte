<script lang="ts">
	import * as Sidebar from '$lib/components/ui/sidebar/index.js';
	import { NativeSelect, NativeSelectOption } from '$lib/components/ui/native-select/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Spinner } from '$lib/components/ui/spinner/index.js';
	import * as Alert from '$lib/components/ui/alert/index.js';
	import { House, Dna, CalendarDays, FileText, Plug, Share2, ChartColumn, Search, Settings, Plus, LogOut } from '@lucide/svelte';
	import { onMount, onDestroy } from 'svelte';
	import Wizard from '../../lib/Wizard.svelte';
	import Auth from '../../lib/Auth.svelte';
	import '@fontsource-variable/nunito';
	import '../../lib/panel.css';
	import Marca from '../../lib/Marca.svelte';
	import Mostrador from '../../lib/Mostrador.svelte';
	import { api } from '#lib/api';
	import { user, ready, sites, siteId, addingSite, research, calendar, boot, loadSites, selectSite, stopPolling, refreshSite } from '#lib/app';

	let initialMode: 'login' | 'register' = 'register';
	let url = '', error = '', busy = false;

	onMount(() => {
		here();
		const params = new URLSearchParams(location.search);
		if (params.get('modo') === 'entrar') initialMode = 'login'; // viene del botón «Entrar» de la portada
		url = params.get('sitio')?.slice(0, 300) ?? ''; // la dirección que pegó en la portada
		if (url) addingSite.set(true);
		boot();
		// al volver a la pestaña se ve al momento lo que el autopiloto hizo mientras tanto (artículos y portadas)
		document.addEventListener('visibilitychange', onVisible);
	});
	onDestroy(() => {
		stopPolling();
		if (typeof document !== 'undefined') document.removeEventListener('visibilitychange', onVisible);
	});

	const onVisible = () => document.visibilityState === 'visible' && $user && refreshSite();
	async function analyze() {
		busy = true;
		error = '';
		try {
			const r = await api('/sites/analyze', { method: 'POST', body: JSON.stringify({ url }) });
			url = '';
			siteId.set(r.site_id);
			addingSite.set(false);
			await loadSites();
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	async function logout() {
		try {
			await api('/auth/logout', { method: 'POST' });
		} catch {}
		localStorage.removeItem('faro_csrf');
		user.set(null);
		sites.set([]);
		siteId.set('');
	}
	const nav = [
		{ href: '/dashboard', label: 'Inicio', icon: House },
		{ href: '/dashboard/calendario', label: 'Calendario', icon: CalendarDays },
		{ href: '/dashboard/articulos', label: 'Artículos', icon: FileText },
		{ href: '/dashboard/palabras-clave', label: 'Palabras clave', icon: Search },
		{ href: '/dashboard/analytics', label: 'Analytics', icon: ChartColumn },
		{ href: '/dashboard/brand', label: 'Brand DNA', icon: Dna },
		{ href: '/dashboard/redes', label: 'Redes sociales', icon: Share2 },
		{ href: '/dashboard/conectar', label: 'Conectar sitio', icon: Plug },
		{ href: '/dashboard/ajustes', label: 'Ajustes', icon: Settings }
	];
	let path = '';
	const here = () => (path = location.pathname.replace(/\/$/, ''));
	$: active = $sites.find((s) => s.id === $siteId);
	// Un sitio que la IA acaba de analizar espera a que el cliente revise su Brand DNA antes de escribir nada.
	$: settingUp = !!$research && !$research.brand_confirmed;
	$: reading = settingUp && ($research?.status === 'queued' || $research?.status === 'running');
	// Lo que dice la mascota en la barra: siempre el estado real del sitio.
	$: working = !!$calendar?.generating.length;
	$: soon = $calendar?.upcoming[0];
	$: says = working ? 'Estoy escribiendo un artículo.' : !$research?.autopilot ? 'Estoy en pausa. Enciéndeme en Inicio.' : soon ? `El próximo sale el ${new Date(soon.at).toLocaleDateString('es-MX', { weekday: 'long', day: 'numeric' }).replace(',', '')}.` : 'Estoy pensando los próximos temas.';
</script>

<svelte:head><title>Faro by Hyperion</title><meta name="robots" content="noindex" /><meta name="theme-color" content="#e01a54" /></svelte:head>
<svelte:window onpopstate={here} />

{#if !$ready}
	<main class="panel mostrador justify-center"><p class="flex items-center gap-3 text-xl font-extrabold"><Spinner class="size-6" />Cargando…</p></main>
{:else if !$user}
	<Auth initial={initialMode} />
{:else if !$sites.length || $addingSite}
	<Mostrador ancho="44rem" pose={error ? 'asombro' : 'cruzado'}>
		<div><h1>Pega la dirección de tu sitio</h1><p>Lo leo, entiendo tu negocio y escojo los temas. No tienes que llenar nada más.</p></div>
		<form onsubmit={(e) => { e.preventDefault(); analyze(); }} class="flex flex-wrap gap-2">
			<Input bind:value={url} required maxlength={300} placeholder="www.tunegocio.com" aria-label="Dirección de tu sitio" autocapitalize="off" autocorrect="off" spellcheck={false} class="h-14! min-w-52 flex-1 text-xl!" />
			<Button type="submit" class="h-14 px-7 text-lg" disabled={busy}>{busy ? 'Enviando…' : 'Analizar mi sitio'}</Button>
		</form>
		{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}
		{#if $addingSite && $sites.length}<Button variant="ghost" class="self-start" onclick={() => addingSite.set(false)}>Cancelar</Button>{/if}
	</Mostrador>
{:else if reading}
	<Mostrador ancho="40rem">
		<div role="status"><h1>Estoy leyendo {active?.domain}…</h1><p>Entiendo tu negocio y escojo los temas. Tardo menos de un minuto, y después revisas todo antes de que escriba nada.</p></div>
		<span class="flex items-center gap-3 font-extrabold"><Spinner class="size-6" />Leyendo</span>
	</Mostrador>
{:else if settingUp && $research?.status === 'failed'}
	<Mostrador ancho="40rem" pose="asombro">
		<div role="alert"><h1>No pude leer tu sitio</h1><p>{$research?.error}</p></div>
		<Button class="h-13 self-start px-7 text-lg" onclick={() => addingSite.set(true)}>Probar con otra dirección</Button>
	</Mostrador>
{:else if settingUp && $research?.status === 'done'}
	<Wizard />
{:else}
	<Sidebar.Provider class="panel" style="--sidebar-width: 17.5rem">
		<Sidebar.Root>
			<Sidebar.Header>
				<a href="/dashboard" class="marca" onclick={() => (path = '/dashboard')}><Marca /></a>
				{#if $sites.length > 1}
					<NativeSelect aria-label="Sitio" value={$siteId} onchange={(e) => selectSite(e.currentTarget.value)} class="w-full">
						{#each $sites as s}<NativeSelectOption value={s.id}>{s.name}</NativeSelectOption>{/each}
					</NativeSelect>
				{:else}
					<p class="truncate font-extrabold">{active?.domain}</p>
				{/if}
			</Sidebar.Header>
			<Sidebar.Content>
				<Sidebar.Group>
					<Sidebar.Menu>
						{#each nav as item}
							<Sidebar.MenuItem>
								<Sidebar.MenuButton isActive={path === item.href}>
									{#snippet child({ props })}
										<a {...props} href={item.href} aria-current={path === item.href ? 'page' : undefined} onclick={() => (path = item.href)}>
											<item.icon />
											<span>{item.label}</span>
											{#if item.href === '/dashboard/conectar' && $research && !$research.connected}<span class="ml-auto shrink-0 overflow-visible! rounded-full bg-foreground px-2.5 text-sm text-white">Falta</span>{/if}
										</a>
									{/snippet}
								</Sidebar.MenuButton>
							</Sidebar.MenuItem>
						{/each}
						<Sidebar.MenuItem>
							<Sidebar.MenuButton>
								{#snippet child({ props })}<button {...props} type="button" onclick={() => addingSite.set(true)}><Plus /><span>Añadir otro sitio</span></button>{/snippet}
							</Sidebar.MenuButton>
						</Sidebar.MenuItem>
					</Sidebar.Menu>
				</Sidebar.Group>
			</Sidebar.Content>
			<Sidebar.Footer>
				<div class="anda">
					<img class:trabajando={working} src="/portada/cruzado.webp" width="760" height="428" alt="" />
					<p role="status">{says}</p>
				</div>
				<div class="cuenta"><span title={$user.email}>{$user.email}</span><button type="button" onclick={logout} aria-label="Cerrar sesión" title="Cerrar sesión"><LogOut class="size-5" /></button></div>
				<p class="legal"><a href="https://www.hyperionmkt.com/faro/privacidad" target="_blank" rel="noopener">Privacidad</a> y <a href="https://www.hyperionmkt.com/faro/terminos" target="_blank" rel="noopener">condiciones</a></p>
			</Sidebar.Footer>
		</Sidebar.Root>
		<Sidebar.Inset>
			<header class="arriba"><Sidebar.Trigger class="hover:bg-white/20 hover:text-white" aria-label="Abrir menú" /><span class="marca"><Marca /></span></header>
			<div class="pagina"><slot /></div>
		</Sidebar.Inset>
	</Sidebar.Provider>
{/if}
