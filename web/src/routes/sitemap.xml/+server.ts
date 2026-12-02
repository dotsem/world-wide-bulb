import { buildSitemap, sitePaths } from '#lib/site.ts';

export const prerender = true;

export const GET = () =>
	new Response(buildSitemap(sitePaths), { headers: { 'Content-Type': 'application/xml' } });
