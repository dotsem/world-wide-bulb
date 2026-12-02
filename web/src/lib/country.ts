export interface CountryLabel {
	flag: string;
	name: string;
}

const REGIONAL_INDICATOR_A = 0x1f1e6;

// flag emoji are two regional indicator symbols; Windows renders them as letters, so the name stays in the title
export function countryLabel(code?: string, locale?: string): CountryLabel | null {
	if (!code || !/^[A-Z]{2}$/.test(code)) return null;
	const flag = String.fromCodePoint(
		...[...code].map((c) => REGIONAL_INDICATOR_A + c.charCodeAt(0) - 65)
	);
	const name = new Intl.DisplayNames(locale, { type: 'region' }).of(code) ?? code;
	return { flag, name };
}
