import type { LocalizedText } from './locales/index.js';

export type ThemeMode = 'light' | 'dark' | 'system';

export type BannerLinkIcon = 'globe' | 'github';

export interface BannerLink {
	id: string;
	icon: BannerLinkIcon;
	href: string;
	label: LocalizedText;
}

export interface SiteBannerConfig {
	enabled: boolean;
	text: LocalizedText;
	links: BannerLink[];
}

export interface SiteConfig {
	/** Site title shown in the top bar, browser <title>, search palette, and share popover. */
	title: string;
	/** Meta description used for the document head. */
	description: string;
	/** IANA timezone used for all chart axes, tooltips, and timestamps. */
	timezone: string;
	/** Short timezone suffix displayed next to formatted timestamps and charts. */
	timezoneLabel: string;
	/** Optional top announcement / attribution banner. Set `enabled: false` to hide. */
	banner: SiteBannerConfig;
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
	banner: {
		enabled: true,
		text: {
			en: 'Created and maintained by gengyue.',
			'zh-CN': '此页面由 gengyue 创建和维护。',
			'zh-TW': '此頁面由 gengyue 建立與維護。'
		},
		links: [
			{
				id: 'website',
				icon: 'globe',
				href: 'https://www.gengyue.dev/?utm_source=v-ps.net',
				label: {
					en: 'Website',
					'zh-CN': '查看网站',
					'zh-TW': '查看網站'
				}
			},
			{
				id: 'github',
				icon: 'github',
				href: 'https://github.com/gengyue2468/beszel-pub',
				label: {
					en: 'GitHub',
					'zh-CN': 'GitHub',
					'zh-TW': 'GitHub'
				}
			}
		]
	},
	defaults: {
		theme: 'system'
	}
};
