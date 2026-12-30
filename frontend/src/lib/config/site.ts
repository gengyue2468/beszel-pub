export type ThemeMode = 'light' | 'dark' | 'system';

export interface SiteConfig {
	/** Site title shown in the browser <title> and document metadata. */
	title: string;
	/** Meta description used in the document head. */
	description: string;
	/** IANA timezone used for all chart axes, tooltips, and timestamps. */
	timezone: string;
	/** Short timezone suffix displayed next to formatted timestamps and charts. */
	timezoneLabel: string;
	/** Default persisted user preferences for first-time visitors. */
	defaults: {
		theme: ThemeMode;
	};
}

export const siteConfig: SiteConfig = {
	title: 'v-ps.net',
	description: 'Public server monitoring dashboard powered by Beszel.',
	timezone: 'Asia/Hong_Kong',
	timezoneLabel: 'HKT',
	defaults: {
		theme: 'system'
	}
};
