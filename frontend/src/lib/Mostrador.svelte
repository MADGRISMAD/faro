<script lang="ts">
	import Marca from './Marca.svelte';
	// Pantalla completa rosa con la mascota apoyada en la hoja: acceso, alta del sitio y asistente.
	export let pose: 'cruzado' | 'asombro' | 'saluda' = 'cruzado';
	export let ancho = '30rem';
</script>

<main class="panel mostrador">
	<a class="marca" href="/" aria-label="Volver al inicio de Faro"><Marca /></a>
	<div class="mostrador-pieza" style="--ancho:{ancho}">
		<img class={pose} src="/portada/{pose}.webp" width={pose === 'cruzado' ? 760 : pose === 'saluda' ? 440 : 400} height={pose === 'cruzado' ? 428 : pose === 'saluda' ? 440 : 430} alt="" />
		<div class="hoja"><slot /></div>
	</div>
</main>
