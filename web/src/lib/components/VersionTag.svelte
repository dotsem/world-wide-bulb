<script lang="ts">
	let { detailed = false }: { detailed?: boolean } = $props();

	const repo = 'https://github.com/dotsem/world-wide-bulb';
	const version = import.meta.env.VITE_VERSION;
	const commit = import.meta.env.VITE_COMMIT;
</script>

{#snippet link(href: string, label: string)}
	<a
		{href}
		target="_blank"
		rel="noopener noreferrer external"
		class="hover:text-app-accent focus:outline-none focus:ring-2 focus:ring-app-accent/50 transition-colors duration-200"
	>
		{label}
	</a>
{/snippet}

<div class="fixed bottom-1 left-2 z-30 flex gap-1 font-mono text-[10px] text-app-muted/50">
	{#if version}
		{@render link(`${repo}/releases/tag/${version}`, version)}
	{/if}
	{#if commit && (detailed || !version)}
		{#if version}<span aria-hidden="true">·</span>{/if}
		{@render link(`${repo}/commit/${commit}`, commit)}
	{/if}
</div>
