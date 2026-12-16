import { describe, it, expect, vi, afterEach } from 'vitest';

async function requestedUrls(dev: boolean) {
	vi.resetModules();
	vi.stubEnv('DEV', dev);
	vi.stubEnv('VITE_API_BASE', 'http://localhost:5002');
	vi.stubEnv('VITE_WS_BASE', 'ws://localhost:5002');

	const fetchMock = vi.fn().mockResolvedValue({ ok: true, json: async () => ({}) });
	const socket = vi.fn();
	vi.stubGlobal('fetch', fetchMock);
	vi.stubGlobal('WebSocket', socket);
	vi.stubGlobal('window', {
		location: { protocol: 'https:', host: 'bulb.example' },
		addEventListener: vi.fn()
	});

	const { restApi } = await import('./rest.ts');
	await import('./ws.svelte.ts');
	await restApi.state();

	return { rest: fetchMock.mock.calls[0][0], ws: socket.mock.calls[0][0] };
}

describe('backend base URL', () => {
	afterEach(() => {
		vi.unstubAllEnvs();
		vi.unstubAllGlobals();
	});

	it('is same-origin in a production build, whatever .env says', async () => {
		expect(await requestedUrls(false)).toEqual({
			rest: '/api/v1/state',
			ws: 'wss://bulb.example/ws'
		});
	});

	it('follows VITE_API_BASE and VITE_WS_BASE in dev', async () => {
		expect(await requestedUrls(true)).toEqual({
			rest: 'http://localhost:5002/api/v1/state',
			ws: 'ws://localhost:5002/ws'
		});
	});
});
