const SITE_NAME = 'World Wide Bulb';
const SITE_DESCRIPTION =
	'A real-time collaborative light switch shared by everyone on the internet. Flip the bulb for all online visitors.';

// shortcut: origin comes from a build-time env var; unset means absolute tags (canonical, og:image, sitemap) are skipped
const origin = (import.meta.env.VITE_SITE_URL ?? '').replace(/\/+$/, '');

const noindex = import.meta.env.VITE_NOINDEX === 'true';

export const site = { name: SITE_NAME, description: SITE_DESCRIPTION, noindex };
// shortcut: hand-listed routes, generate from the route tree if pages grow past ~10
export const sitePaths = ['/', '/history', '/docs'];

export function absoluteUrl(path: string, base = origin): string {
	return base ? `${base}${path}` : '';
}

export function buildSitemap(paths: string[], base = origin): string {
	const urls = base
		? paths.map((p) => `\t<url><loc>${absoluteUrl(p, base)}</loc></url>`).join('\n') + '\n'
		: '';
	return `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls}</urlset>\n`;
}

export function buildRobots(base = origin): string {
	const sitemap = base ? `\nSitemap: ${absoluteUrl('/sitemap.xml', base)}` : '';
	return `User-agent: *\nDisallow:\n${sitemap}\n`;
}
