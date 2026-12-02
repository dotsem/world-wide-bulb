<script lang="ts">
	import { absoluteUrl, site } from '#lib/site.ts';

	interface Props {
		title?: string;
		description?: string;
		path?: string;
		jsonLd?: Record<string, unknown>;
		noindex?: boolean;
	}

	let {
		title,
		description = site.description,
		path = '/',
		jsonLd,
		noindex = false
	}: Props = $props();

	let fullTitle = $derived(title ? `${title} - ${site.name}` : site.name);
	let hidden = $derived(noindex || site.noindex);
	let url = $derived(hidden ? '' : absoluteUrl(path));
	let image = $derived(absoluteUrl('/og.png'));
	let ldJson = $derived(jsonLd ? JSON.stringify(jsonLd).replace(/</g, '\\u003c') : '');
</script>

<svelte:head>
	<title>{fullTitle}</title>
	<meta name="description" content={description} />
	{#if hidden}
		<meta name="robots" content="noindex, nofollow" />
	{/if}
	<meta name="theme-color" content="#090d16" />
	<meta property="og:type" content="website" />
	<meta property="og:site_name" content={site.name} />
	<meta property="og:title" content={fullTitle} />
	<meta property="og:description" content={description} />
	<meta name="twitter:card" content="summary_large_image" />
	<meta name="twitter:title" content={fullTitle} />
	<meta name="twitter:description" content={description} />
	{#if url}
		<link rel="canonical" href={url} />
		<meta property="og:url" content={url} />
		<meta property="og:image" content={image} />
		<meta property="og:image:width" content="1200" />
		<meta property="og:image:height" content="630" />
		<meta property="og:image:alt" content="A glowing light bulb on a dark background" />
		<meta name="twitter:image" content={image} />
	{/if}
	{#if ldJson}
		<!-- eslint-disable-next-line svelte/no-at-html-tags -- static developer-owned json, '<' escaped above -->
		{@html '<script type="application/ld+json">' + ldJson + '<' + '/script>'}
	{/if}
</svelte:head>
