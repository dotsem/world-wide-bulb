import { describe, it, expect, vi } from 'vitest';

describe('bulbState on the server', () => {
	it('does not fetch state while the module loads during prerender', async () => {
		const fetchMock = vi.fn().mockRejectedValue(new TypeError('Failed to parse URL'));
		vi.stubGlobal('fetch', fetchMock);

		await import('./bulb.svelte.ts');

		expect(fetchMock).not.toHaveBeenCalled();
		vi.unstubAllGlobals();
	});
});
