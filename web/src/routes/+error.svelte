<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import Seo from '#lib/components/Seo.svelte';
	import { Bulb, bulbState } from '#lib';

	const notFound = {
		on: 'This page only attracts moths.',
		off: "This page doesn't even attract moths."
	};
	const fallback = 'Short circuit. Try flipping it off and on again.';

	let message = $derived(
		page.status === 404 ? (bulbState.isOn ? notFound.on : notFound.off) : fallback
	);
</script>

<Seo title={String(page.status)} noindex />

<div class="relative flex-1 flex items-center justify-center px-4 text-center">
	<div class="absolute inset-x-0 top-0 flex justify-center">
		<div inert class="-mt-24 sm:-mt-30 rotate-180">
			<Bulb isOn={bulbState.isOn} class="h-72 w-72 sm:h-96 sm:w-96" />
		</div>
	</div>
	<div class="flex flex-col items-center gap-4">
		<h1 class="text-9xl font-bold">{page.status}</h1>
		<p class="text-xl font-semibold max-w-sm">{message}</p>
		<a
			href={resolve('/')}
			class="px-4 py-2 rounded-lg text-sm font-semibold text-app-accent-contrast bg-app-accent hover:opacity-90 transition-all focus:outline-none focus:ring-2 focus:ring-app-accent/50"
		>
			Back to the bulb
		</a>
	</div>
</div>
