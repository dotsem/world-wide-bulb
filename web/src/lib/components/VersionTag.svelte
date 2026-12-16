<script lang="ts">
	let { detailed = false }: { detailed?: boolean } = $props();

	const version = import.meta.env.VITE_VERSION;
	const commit = import.meta.env.VITE_COMMIT;

	let label = $derived(
		detailed ? [version, commit].filter(Boolean).join(' · ') : version || commit
	);
</script>

{#if label}
	<a
		href="https://github.com/dotsem/world-wide-bulb/commit/{commit}"
		target="_blank"
		rel="noopener noreferrer external"
		class="fixed bottom-1 left-2 z-30 font-mono text-[10px] text-app-muted/50 hover:text-app-accent focus:outline-none focus:ring-2 focus:ring-app-accent/50 transition-colors duration-200"
	>
		{label}
	</a>
{/if}
