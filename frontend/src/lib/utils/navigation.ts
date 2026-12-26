import type { BeszelNode, BeszelNodeStatus } from '#lib/api/beszel.js';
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

export const STATUS_RANK: Record<BeszelNodeStatus, number> = {
	up: 0,
	down: 1,
	paused: 2,
	pending: 3,
	unknown: 4
};

export interface NavChild {
	id: string;
	label: string;
	href: string;
}

export interface NavItem {
	id: NavId;
	label: string;
	href: string;
	children: NavChild[];
}

export function systemHref(systemId: string): string {
	return `/systems/${encodeURIComponent(systemId)}`;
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

function displayNodeName(node: BeszelNode): string {
	const name = node.name?.trim();
	return name || node.id;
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

const MONITOR_PROTOCOLS = ['tcp', 'http', 'icmp', 'dns'] as const;

export function collectOsFamilies(nodes: BeszelNode[]): Array<{ id: string; label: string }> {
	const families = new Map<string, string>();
	for (const node of nodes) {
		const label = extractOsFamily(node.os);
		const id = label.toLowerCase();
		if (!families.has(id)) families.set(id, label);
	}
	return [...families.entries()]
		.map(([id, label]) => ({ id, label }))
		.sort((a, b) => {
			if (a.id === 'other') return 1;
			if (b.id === 'other') return -1;
			return a.label.localeCompare(b.label);
		});
}

export function buildNavItems(nodes: BeszelNode[]): NavItem[] {
	const sortedNodes = sortNodes(nodes, 'name', 'asc');
	const systems: NavChild[] = [
		{ id: 'systems:all', label: t('common.all'), href: '/systems' },
		...sortedNodes.map((node) => ({
			id: `systems:${node.id}`,
			label: displayNodeName(node),
			href: systemHref(node.id)
		}))
	];

	const os: NavChild[] = [
		{ id: 'os:all', label: t('common.all'), href: '/os' },
		...collectOsFamilies(nodes).map((family) => ({
			id: `os:${family.id}`,
			label: family.label,
			href: `/os/${encodeURIComponent(family.id)}`
		}))
	];

	const items: NavItem[] = [
		{ id: 'home', label: t('nav.home'), href: '/', children: [] },
		{ id: 'systems', label: t('nav.systems'), href: '/systems', children: systems },
		{ id: 'os', label: t('nav.os'), href: '/os', children: os }
	];

	const protocols = new Set<string>();
	for (const node of nodes) {
		for (const monitor of node.monitors ?? []) {
			const protocol = monitor.protocol?.toLowerCase();
			if (protocol) protocols.add(protocol);
		}
	}

	if (protocols.size > 0) {
		const ordered = [
			...MONITOR_PROTOCOLS.filter((protocol) => protocols.has(protocol)),
			...[...protocols]
				.filter((protocol) => !(MONITOR_PROTOCOLS as readonly string[]).includes(protocol))
				.sort()
		];
		const monitors: NavChild[] = [
			{ id: 'monitors:all', label: t('common.all'), href: '/monitors' },
			...ordered.map((protocol) => ({
				id: `monitors:${protocol}`,
				label: protocol.toUpperCase(),
				href: `/monitors?protocol=${encodeURIComponent(protocol)}`
			}))
		];
		items.push({
			id: 'monitors',
			label: t('nav.monitors'),
			href: '/monitors',
			children: monitors
		});
	}

	return items;
}
