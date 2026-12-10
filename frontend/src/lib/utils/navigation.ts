import type { BeszelNode, BeszelNodeStatus } from '#lib/api/beszel.js';
import type { NavIconKind } from '#lib/components/icons.js';
import { t } from '#lib/stores/i18n.svelte.js';

export type NavId = string;
export type SidebarSortField =
	'name' | 'status' | 'cpu' | 'memory' | 'disk' | 'network' | 'uptime' | 'load';
export type SidebarSortDir = 'asc' | 'desc';

export interface SidebarSortOption {
	id: SidebarSortField;
	label: string;
	defaultDir: SidebarSortDir;
}

export const SIDEBAR_SORT_OPTIONS: SidebarSortOption[] = [
	{ id: 'name', label: 'Name', defaultDir: 'asc' },
	{ id: 'status', label: 'Status', defaultDir: 'asc' },
	{ id: 'cpu', label: 'CPU', defaultDir: 'desc' },
	{ id: 'memory', label: 'Memory', defaultDir: 'desc' },
	{ id: 'disk', label: 'Disk', defaultDir: 'desc' },
	{ id: 'network', label: 'Network', defaultDir: 'desc' },
	{ id: 'uptime', label: 'Uptime', defaultDir: 'desc' },
	{ id: 'load', label: 'Load', defaultDir: 'desc' }
];

const STATUS_RANK: Record<BeszelNodeStatus, number> = {
	up: 0,
	down: 1,
	paused: 2,
	pending: 3,
	unknown: 4
};

export interface NavItem {
	id: NavId;
	label: string;
	shortLabel: string;
	icon: NavIconKind;
	href: string;
}

export interface SidebarItem {
	id: string;
	label: string;
	href: string;
	navId: NavId;
	kind: 'system' | 'monitor';
	systemId: string;
	monitorId?: string;
}

export interface SidebarGroup {
	id: string;
	navId: NavId;
	label: string;
	items: SidebarItem[];
}

export interface MajorSection {
	id: NavId;
	label: string;
	subgroups: SidebarGroup[];
	flat: boolean;
}

export const SAMPLE_SIDEBAR_GROUPS: SidebarGroup[] = [
	{
		id: 'sample-systems',
		navId: 'systems',
		get label() {
			return t('nav.systems');
		},
		items: [
			{
				id: 'sample-1',
				label: 'ap-east-hkg-0',
				href: '/',
				navId: 'systems',
				kind: 'system',
				systemId: 'sample-1'
			},
			{
				id: 'sample-2',
				label: 'ap-northeast-tyo-0',
				href: '/',
				navId: 'systems',
				kind: 'system',
				systemId: 'sample-2'
			},
			{
				id: 'sample-3',
				label: 'eu-central-fra-0',
				href: '/',
				navId: 'systems',
				kind: 'system',
				systemId: 'sample-3'
			},
			{
				id: 'sample-4',
				label: 'us-west-sjc-0',
				href: '/',
				navId: 'systems',
				kind: 'system',
				systemId: 'sample-4'
			}
		]
	},
	{
		id: 'sample-os-debian',
		navId: 'os',
		label: 'Debian',
		items: [
			{
				id: 'sample-5',
				label: 'ap-east-hkg-0',
				href: '/',
				navId: 'os',
				kind: 'system',
				systemId: 'sample-5'
			},
			{
				id: 'sample-6',
				label: 'eu-central-fra-0',
				href: '/',
				navId: 'os',
				kind: 'system',
				systemId: 'sample-6'
			}
		]
	}
];

export function systemHref(systemId: string): string {
	return `/systems/${encodeURIComponent(systemId)}`;
}

export function activeItemIdFromPathname(pathname: string): string | null {
	if (pathname.startsWith('/systems/')) {
		const id = decodeURIComponent(pathname.slice('/systems/'.length).split('/')[0] ?? '');
		return id ? `system:${id}` : null;
	}
	return null;
}

function displayNodeName(node: BeszelNode): string {
	const name = node.name?.trim();
	return name || node.id;
}

function preferDisplayLabel(existing: string, candidate: string): string {
	const existingHasUpper = /[A-Z]/.test(existing);
	const candidateHasUpper = /[A-Z]/.test(candidate);
	if (!existingHasUpper && candidateHasUpper) return candidate;
	return existing;
}

/**
 * Normalizes an OS string (e.g. "Debian GNU/Linux 12 (bookworm)", "Ubuntu 24.04.1 LTS")
 * into a concise family label without maintaining a hardcoded distro table.
 */
export function extractOsFamily(os: string | null): string {
	const raw = os?.trim();
	if (!raw) return 'Other';
	const cleaned = raw
		.replace(/\s*\([^)]*\)\s*/g, ' ')
		.replace(/\bGNU\/Linux\b/gi, '')
		.replace(/\bLinux\b/gi, '')
		.replace(/\bLTS\b/gi, '')
		.replace(/\bv?\d[\d._-]*.*$/i, '')
		.replace(/\s+/g, ' ')
		.trim();
	const label = cleaned || raw;
	return label === label.toLowerCase() && /^[a-z]/.test(label)
		? label[0].toUpperCase() + label.slice(1)
		: label;
}

function nodeMetricValue(node: BeszelNode, field: SidebarSortField): number | null {
	switch (field) {
		case 'status':
			return STATUS_RANK[node.status] ?? 4;
		case 'cpu':
			return node.cpuPercent;
		case 'memory':
			return node.memoryPercent;
		case 'disk':
			return node.diskPercent;
		case 'network': {
			const tx = node.network?.txBytesPerSecond;
			const rx = node.network?.rxBytesPerSecond;
			if (tx === null || tx === undefined) {
				return rx === null || rx === undefined ? null : rx;
			}
			return tx + (rx ?? 0);
		}
		case 'uptime':
			return node.uptimeSeconds;
		case 'load':
			return node.loadAverage ? node.loadAverage[0] : null;
		default:
			return null;
	}
}

const FLAG_EMOJI_RE = /(?:[\u{1F1E6}-\u{1F1FF}]{2}|\u{1F3F4}[\u{E0061}-\u{E007A}]+\u{E007F})/gu;

function sortKeyForName(name: string): string {
	return name.replace(FLAG_EMOJI_RE, '').trim();
}

function compareNodeNames(a: BeszelNode, b: BeszelNode): number {
	const aName = displayNodeName(a);
	const bName = displayNodeName(b);
	const cmp = sortKeyForName(aName).localeCompare(sortKeyForName(bName), undefined, {
		numeric: true,
		sensitivity: 'base'
	});
	if (cmp !== 0) return cmp;
	return aName.localeCompare(bName, undefined, {
		numeric: true,
		sensitivity: 'base'
	});
}

export function sortNodes(
	nodes: BeszelNode[],
	field: SidebarSortField = 'name',
	dir: SidebarSortDir = 'asc'
): BeszelNode[] {
	const factor = dir === 'asc' ? 1 : -1;
	return [...nodes].sort((a, b) => {
		if (field === 'name') {
			return compareNodeNames(a, b) * factor;
		}
		const av = nodeMetricValue(a, field);
		const bv = nodeMetricValue(b, field);
		if (av === null && bv === null) return compareNodeNames(a, b);
		if (av === null) return 1;
		if (bv === null) return -1;
		if (av !== bv) return (av - bv) * factor;
		return compareNodeNames(a, b);
	});
}

function toServerItem(node: BeszelNode, navId: NavId): SidebarItem {
	return {
		id: `system:${node.id}`,
		label: displayNodeName(node),
		href: systemHref(node.id),
		navId,
		kind: 'system',
		systemId: node.id
	};
}

function buildFlatSystemGroups(sorted: BeszelNode[]): SidebarGroup[] {
	if (sorted.length === 0) return [];
	return [
		{
			id: 'systems',
			navId: 'systems',
			label: t('nav.systems'),
			items: sorted.map((n) => toServerItem(n, 'systems'))
		}
	];
}

function buildOsSystemGroups(sorted: BeszelNode[]): SidebarGroup[] {
	if (sorted.length === 0) return [];
	const buckets = new Map<string, { label: string; nodes: BeszelNode[] }>();
	for (const node of sorted) {
		const rawLabel = extractOsFamily(node.os);
		const key = rawLabel.toLowerCase();
		const entry = buckets.get(key);
		if (entry) {
			entry.label = preferDisplayLabel(entry.label, rawLabel);
			entry.nodes.push(node);
		} else {
			buckets.set(key, { label: rawLabel, nodes: [node] });
		}
	}
	const keys = [...buckets.keys()].sort((a, b) => {
		if (a === 'other') return 1;
		if (b === 'other') return -1;
		return a.localeCompare(b);
	});
	return keys.map((key) => {
		const entry = buckets.get(key)!;
		return {
			id: `os.${key}`,
			navId: 'os',
			label: entry.label,
			items: entry.nodes.map((n) => toServerItem(n, 'os'))
		};
	});
}

function buildMonitorGroups(sorted: BeszelNode[]): SidebarGroup[] {
	const groups: SidebarGroup[] = [];
	for (const node of sorted) {
		if (!node.monitors || node.monitors.length === 0) continue;
		groups.push({
			id: `monitors.${node.id}`,
			navId: 'monitors',
			label: displayNodeName(node),
			items: node.monitors.map((mon) => ({
				id: `monitor:${node.id}:${mon.id}`,
				label: mon.target || mon.id,
				href: `/monitors/${encodeURIComponent(mon.target || mon.id)}`,
				navId: 'monitors',
				kind: 'monitor',
				systemId: node.id,
				monitorId: mon.id
			}))
		});
	}
	return groups;
}

export function buildNavItems(nodes: BeszelNode[]): NavItem[] {
	const items: NavItem[] = [
		{ id: 'home', label: t('nav.home'), shortLabel: t('nav.home'), icon: 'home', href: '/' },
		{
			id: 'systems',
			label: t('nav.systems'),
			shortLabel: t('nav.systems'),
			icon: 'server',
			href: '/systems'
		},
		{ id: 'os', label: t('nav.os'), shortLabel: t('nav.os'), icon: 'layers', href: '/os' }
	];

	const hasMonitors = nodes.some((n) => n.monitors && n.monitors.length > 0);
	if (hasMonitors) {
		items.push({
			id: 'monitors',
			label: t('nav.monitors'),
			shortLabel: t('nav.monitors'),
			icon: 'network',
			href: '/monitors'
		});
	}

	return items;
}

export function buildSidebarGroups(
	nodes: BeszelNode[],
	sortField: SidebarSortField = 'name',
	sortDir: SidebarSortDir = 'asc'
): SidebarGroup[] {
	const sorted = sortNodes(nodes, sortField, sortDir);
	return [
		...buildFlatSystemGroups(sorted),
		...buildOsSystemGroups(sorted),
		...buildMonitorGroups(sorted)
	];
}

export function groupIntoMajorSections(list: SidebarGroup[], navItems: NavItem[]): MajorSection[] {
	const navById = new Map<string, NavItem>(navItems.map((n) => [n.id, n]));
	const order: NavId[] = navItems.filter((n) => n.id !== 'home').map((n) => n.id);
	const byNav = new Map<NavId, SidebarGroup[]>();

	for (const g of list) {
		const bucket = byNav.get(g.navId) ?? [];
		bucket.push(g);
		byNav.set(g.navId, bucket);
		if (!order.includes(g.navId)) {
			order.push(g.navId);
		}
	}

	const sections: MajorSection[] = [];
	for (const id of order) {
		const subgroups = byNav.get(id);
		if (!subgroups || subgroups.length === 0) continue;
		const navItem = navById.get(id);
		const label = navItem?.label ?? subgroups[0].label;
		const flat = subgroups.length === 1 && subgroups[0].label === label;
		sections.push({ id, label, subgroups, flat });
	}
	return sections;
}
