import { defineConfig, devices } from '@playwright/test';
import process from 'node:process';
import os from 'node:os';
import path from 'node:path';

const port = 8099;
const baseURL = `http://localhost:${port}`;
export const CLIENT_IP_HEADER = 'X-Test-Client-Ip';

export default defineConfig({
	testMatch: '**/*.fullstack.ts',
	reporter: process.env.CI ? [['github'], ['html', { open: 'never' }]] : 'list',
	// shortcut: one shared server and bulb for all tests, split into per-file servers once the suite outgrows ~10 tests
	workers: 1,
	fullyParallel: false,
	retries: process.env.CI ? 1 : 0,
	use: { baseURL },
	projects: [
		{ name: 'chromium', use: { ...devices['Desktop Chrome'] } },
		{ name: 'firefox', use: { ...devices['Desktop Firefox'] } },
		{ name: 'webkit', use: { ...devices['Desktop Safari'] } }
	],
	webServer: {
		command: 'cd .. && just build && ./bin/wwb',
		url: `${baseURL}/api/v1/state`,
		reuseExistingServer: false,
		timeout: 180_000,
		// why: empty values beat the dev .env, since neither just, vite nor godotenv override set keys
		env: {
			BACKEND_PORT: String(port),
			DB_PATH: path.join(os.tmpdir(), `wwb-fullstack-${process.pid}.db`),
			APP_ENV: '',
			CLIENT_IP_HEADER,
			TURNSTILE_SITE_KEY: '',
			TURNSTILE_SECRET: ''
		}
	}
});
