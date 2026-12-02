<script lang="ts">
	import { bulbState, Bulb, CooldownNotice, ReasonPrompt } from '#lib';
	import Header from '#lib/components/Header.svelte';
	import ClientOnly from '#lib/components/ClientOnly.svelte';
	import Seo from '#lib/components/Seo.svelte';
	import { site } from '#lib/site.ts';

	const jsonLd = {
		'@context': 'https://schema.org',
		'@type': 'WebApplication',
		name: site.name,
		description: site.description,
		applicationCategory: 'EntertainmentApplication',
		operatingSystem: 'Any',
		offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' }
	};
</script>

<Seo {jsonLd} />

<ClientOnly><Header /></ClientOnly>
<div
	class="flex-1 flex flex-col items-center justify-center relative overflow-hidden px-4 py-8 min-h-[calc(100vh-5rem)]"
>
	<h1 class="sr-only">World Wide Bulb</h1>
	<p class="sr-only">{site.description}</p>
	<ClientOnly><CooldownNotice /></ClientOnly>
	<Bulb
		isOn={bulbState.isOn}
		disabled={bulbState.isCooldownActive}
		class="h-[60vh] w-[60vh] md:h-[70vh] md:w-[70vh]"
		onclick={bulbState.toggle}
	/>
	<ClientOnly><ReasonPrompt /></ClientOnly>
</div>
