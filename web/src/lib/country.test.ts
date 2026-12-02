import { describe, it, expect } from 'vitest';
import { countryLabel } from './country';

describe('countryLabel', () => {
	it('turns an ISO code into a flag emoji and an English name', () => {
		expect(countryLabel('BE', 'en')).toEqual({ flag: '🇧🇪', name: 'Belgium' });
	});

	it('returns null for missing or malformed codes', () => {
		for (const code of [undefined, '', 'be', 'BEL', 'B']) {
			expect(countryLabel(code, 'en')).toBeNull();
		}
	});
});
