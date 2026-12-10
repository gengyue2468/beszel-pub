import { appStore, beszelStore, sortNodes, systemHref, t, theme, toast } from '#lib';
import { statusLabel } from '#lib/utils/format.js';

export type PaletteSection = 'Servers' | 'Commands';

export interface PaletteItem {
	id: string;
	section: PaletteSection;
	label: string;
	description?: string;
	keywords: string;
	href?: string;
	systemId?: string;
	action?: () => void;
}

export interface PaletteGroup {
	section: PaletteSection;
	items: Array<{ item: PaletteItem; flatIndex: number }>;
}

export function buildPaletteItems(): PaletteItem[] {
	// Alphabetical A–Z, ignoring flag emoji when comparing.
	const servers: PaletteItem[] = sortNodes(beszelStore.nodes, 'name', 'asc').map((node) => {
		const label = node.name?.trim() || node.id;
		return {
			id: `server:${node.id}`,
			section: 'Servers',
			label,
			keywords: [label, node.id, node.os ?? '', node.cpuModel ?? '', statusLabel(node.status)]
				.join(' ')
				.toLowerCase(),
			href: systemHref(node.id),
			systemId: node.id
		};
	});

	const commands: PaletteItem[] = [
		{
			id: 'cmd:home',
			section: 'Commands',
			label: t('palette.cmdOverview'),
			description: t('palette.cmdOverviewDesc'),
			keywords: `home overview dashboard servers ${t('nav.home')}`,
			href: '/'
		},
		{
			id: 'cmd:theme',
			section: 'Commands',
			label: theme.isDark ? t('palette.cmdLight') : t('palette.cmdDark'),
			description: t('palette.cmdThemeDesc'),
			keywords: 'theme dark light appearance color',
			action: () => theme.toggle()
		},
		{
			id: 'cmd:width',
			section: 'Commands',
			label: t('palette.cmdWidth'),
			description: t('palette.cmdWidthDesc'),
			keywords: 'width layout full wide container',
			action: () => appStore.getState().toggleFullWidth()
		},
		{
			id: 'cmd:refresh',
			section: 'Commands',
			label: t('palette.cmdReconnect'),
			description: t('palette.cmdReconnectDesc'),
			keywords: 'refresh reload reconnect sync stream',
			action: () => {
				beszelStore.retry();
				toast.info(t('palette.reconnecting'));
			}
		}
	];

	return [...servers, ...commands];
}

export function filterPaletteItems(
	items: PaletteItem[],
	query: string,
	scope: 'all' | PaletteSection = 'all'
): PaletteItem[] {
	const q = query.trim().toLowerCase();
	const terms = q ? q.split(/\s+/).filter(Boolean) : [];
	return items.filter((item) => {
		if (scope !== 'all' && item.section !== scope) return false;
		if (terms.length === 0) return true;
		return terms.every((term) => item.keywords.includes(term));
	});
}

export function groupPaletteResults(items: PaletteItem[]): PaletteGroup[] {
	const groups: PaletteGroup[] = [];
	let flatIndex = 0;
	for (const section of ['Servers', 'Commands'] as const) {
		const sectionItems = items.filter((item) => item.section === section);
		if (sectionItems.length === 0) continue;
		groups.push({
			section,
			items: sectionItems.map((item) => ({ item, flatIndex: flatIndex++ }))
		});
	}
	return groups;
}
