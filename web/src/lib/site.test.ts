import { describe, expect, it, vi } from 'vitest';
import { absoluteUrl, buildRobots, buildSitemap } from './site.ts';

describe('site', () => {
	it('builds absolute urls only when an origin is set', () => {
		expect(absoluteUrl('/docs', 'https://x.test')).toBe('https://x.test/docs');
		expect(absoluteUrl('/docs', '')).toBe('');
	});

	it('lists every path in the sitemap', () => {
		const xml = buildSitemap(['/', '/docs'], 'https://x.test');
		expect(xml).toContain('<loc>https://x.test/</loc>');
		expect(xml).toContain('<loc>https://x.test/docs</loc>');
	});

	it('emits no urls without an origin', () => {
		expect(buildSitemap(['/'], '')).not.toContain('<loc>');
	});

	it('links the sitemap from robots.txt only with an origin', () => {
		expect(buildRobots('https://x.test')).toContain('Sitemap: https://x.test/sitemap.xml');
		expect(buildRobots('')).not.toContain('Sitemap');
	});

	it('reads the noindex flag only when it is exactly "true"', async () => {
		vi.stubEnv('VITE_NOINDEX', 'true');
		vi.resetModules();
		expect((await import('./site.ts')).site.noindex).toBe(true);

		vi.stubEnv('VITE_NOINDEX', 'yes');
		vi.resetModules();
		expect((await import('./site.ts')).site.noindex).toBe(false);
		vi.unstubAllEnvs();
	});
});
