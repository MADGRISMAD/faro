<script lang="ts">
	import * as Alert from '$lib/components/ui/alert/index.js';
	import * as Tabs from '$lib/components/ui/tabs/index.js';
	import { Button } from '$lib/components/ui/button/index.js';
	import { Input } from '$lib/components/ui/input/index.js';
	import { Label } from '$lib/components/ui/label/index.js';
	import { Progress } from '$lib/components/ui/progress/index.js';
	import { Spinner } from '$lib/components/ui/spinner/index.js';
	import { Eye, EyeOff } from '@lucide/svelte';
	import { onMount } from 'svelte';
	import { api } from '#lib/api';
	import { boot } from '#lib/app';
	import Mostrador from './Mostrador.svelte';

	export let initial: 'login' | 'register' = 'register';
	let mode = initial;
	let email = '', password = '', error = '', busy = false, ok = false, show = false, touched = false, caps = false;

	onMount(() => (mode = initial));
	$: validEmail = /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(email.trim());
	$: missing = Math.max(0, 12 - password.length);
	$: strength = Math.min(100, (password.length / 12) * 100); // 12 caracteres llenan la barra
	$: emailBad = touched && !validEmail && !ok;
	$: passBad = touched && missing > 0 && !ok;
	$: title = ok ? '¡Listo!' : mode === 'login' ? 'Qué bueno verte de nuevo' : 'Crea tu cuenta';
	$: sub = ok ? 'Entrando a tu panel…' : mode === 'login' ? 'Entra para ver tu calendario y tus artículos.' : 'Pega tu sitio y en minutos tienes tu primer calendario.';

	$: pose = (ok ? 'saluda' : error ? 'asombro' : 'cruzado') as 'saluda' | 'asombro' | 'cruzado';

	function switchTo(m: 'login' | 'register') {
		mode = m;
		error = '';
		touched = false;
	}
	async function submit() {
		touched = true;
		error = '';
		if (!validEmail || missing > 0) {
			error = !validEmail ? 'Revisa tu correo: parece que le falta algo.' : `La contraseña necesita 12 caracteres o más (te faltan ${missing}).`;
			return;
		}
		busy = true;
		try {
			const r = await api(`/auth/${mode}`, { method: 'POST', body: JSON.stringify({ email: email.trim(), password }) });
			localStorage.setItem('faro_csrf', r.csrf);
			ok = true;
			await new Promise((res) => setTimeout(res, 900));
			await boot();
			password = '';
		} catch (e) {
			error = (e as Error).message;
		} finally {
			busy = false;
		}
	}
	const keys = (e: KeyboardEvent) => (caps = e.getModifierState?.('CapsLock') ?? false);
</script>

<Mostrador {pose}>
	<div><h1>{title}</h1><p>{sub}</p></div>
	<Tabs.Root value={mode} onValueChange={(v) => switchTo(v as 'login' | 'register')}>
		<Tabs.List class="w-full" aria-label="Acceso">
			<Tabs.Trigger value="register" disabled={busy || ok}>Crear cuenta</Tabs.Trigger>
			<Tabs.Trigger value="login" disabled={busy || ok}>Entrar</Tabs.Trigger>
		</Tabs.List>
	</Tabs.Root>
	<form class="flex flex-col gap-5" onsubmit={(e) => { e.preventDefault(); submit(); }} novalidate>
		<div class="grid gap-2">
			<Label for="email">Correo</Label>
			<Input id="email" type="email" bind:value={email} onblur={() => email && (touched = true)} autocomplete="email" placeholder="tu@correo.com" aria-invalid={emailBad} />
		</div>
		<div class="grid gap-2">
			<Label for="password">Contraseña</Label>
			<div class="relative">
				<Input id="password" type={show ? 'text' : 'password'} bind:value={password} onkeydown={keys} onkeyup={keys} autocomplete={mode === 'login' ? 'current-password' : 'new-password'} placeholder="Mínimo 12 caracteres" aria-invalid={passBad} class="pr-12" />
				<Button type="button" variant="ghost" size="icon-sm" class="absolute top-1/2 right-1 -translate-y-1/2" aria-label={show ? 'Ocultar clave' : 'Mostrar clave'} aria-pressed={show} onclick={() => (show = !show)}>
					{#if show}<EyeOff />{:else}<Eye />{/if}
				</Button>
			</div>
			{#if mode === 'register' && !ok}
				<div class="mt-1 grid gap-2" aria-live="polite">
					<Progress value={strength} max={100} />
					<p class="suave text-base">{missing === 0 ? 'Contraseña lista' : `Te faltan ${missing} caracteres`}</p>
				</div>
			{/if}
		</div>
		{#if caps}<p role="status">Tienes el bloqueo de mayúsculas activado.</p>{/if}
		{#if error}<Alert.Root variant="destructive"><Alert.Description>{error}</Alert.Description></Alert.Root>{/if}
		<Button type="submit" size="lg" class="h-14 text-lg" disabled={busy || ok}>
			{#if busy || ok}<Spinner />{/if}
			{ok ? 'Listo' : busy ? (mode === 'register' ? 'Creando tu cuenta…' : 'Entrando…') : mode === 'register' ? 'Crear cuenta' : 'Entrar'}
		</Button>
	</form>
</Mostrador>
