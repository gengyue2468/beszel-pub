import type { BeszelNode } from '#lib/api/beszel.js';
import type {
	BreadcrumbCrumb,
	BreadcrumbRoot,
	BreadcrumbRootChild,
	BreadcrumbRootItem,
	BreadcrumbSibling
} from '#lib/components/breadcrumb.js';
import { siteConfig } from '#lib/config/site.js';
import { t } from '#lib/stores/i18n.svelte.js';
import {
	extractOsFamily,
	sortNodes,
	systemHref,
	type NavId,
	type NavItem,
	type SidebarGroup
} from '#lib/utils/navigation.js';

function displayNodeName(node: BeszelNode): string {
	const name = node.name?.trim();
	return name || node.id;
}

function osFilterHref(familyId: string): string {
	return familyId === '__all__' ? '/os' : `/os/${encodeURIComponent(familyId)}`;
}

function buildFamilyList(nodes: BeszelNode[]): Array<{ id: string; label: string }> {
	const buckets = new Map<string, string>();
	for (const node of nodes) {
		const label = extractOsFamily(node.os);
		const id = label.toLowerCase();
		if (!buckets.has(id)) buckets.set(id, label);
	}
	return [...buckets.entries()]
		.map(([id, label]) => ({ id, label }))
		.sort((a, b) => {
			if (a.id === 'other') return 1;
			if (b.id === 'other') return -1;
			return a.label.localeCompare(b.label);
		});
}

function dedupeChildren(children: BreadcrumbRootChild[]): BreadcrumbRootChild[] {
	const seen = new Set<string>();
	const result: BreadcrumbRootChild[] = [];
	for (const child of children) {
		if (seen.has(child.id)) continue;
		seen.add(child.id);
		result.push(child);
	}
	return result;
}

interface MonitorTarget {
	id: string;
	label: string;
	target: string;
	href: string;
}

function buildMonitorTargets(nodes: BeszelNode[]): MonitorTarget[] {
	const unique = new Map<string, { id: string; target: string; protocol: string }>();
	for (const node of sortNodes(nodes, 'name', 'asc')) {
		for (const monitor of node.monitors ?? []) {
			const target = monitor.target || monitor.id;
			const protocol = `${monitor.protocol ?? 'tcp'}${monitor.port ? `:${monitor.port}` : ''}`;
			const key = `${target.toLowerCase()}|${protocol.toLowerCase()}`;
			if (unique.has(key)) continue;
			unique.set(key, { id: `monitor:${node.id}:${monitor.id}`, target, protocol });
		}
	}
	const entries = [...unique.values()];
	const counts = new Map<string, number>();
	for (const entry of entries) {
		counts.set(entry.target, (counts.get(entry.target) ?? 0) + 1);
	}
	return entries.map((entry) => ({
		id: entry.id,
		label:
			(counts.get(entry.target) ?? 0) > 1 ? `${entry.target} (${entry.protocol})` : entry.target,
		target: entry.target,
		href: `/monitors/${encodeURIComponent(entry.target)}`
	}));
}

export function buildBreadcrumbRoot(
	pathname: string,
	nodes: BeszelNode[],
	navItems: NavItem[],
	groups: SidebarGroup[],
	activeItemId: string | null,
	faviconSrc: string,
	onNavigateHome: () => void
): BreadcrumbRoot {
	const activeGroup = activeItemId
		? groups.find((group) => group.items.some((item) => item.id === activeItemId))
		: undefined;
	const currentNavId: NavId | null =
		pathname === '/'
			? 'home'
			: pathname === '/systems'
				? 'systems'
				: pathname.startsWith('/os')
					? 'os'
					: pathname.startsWith('/monitors')
						? 'monitors'
						: (activeGroup?.navId ?? null);

	const items: BreadcrumbRootItem[] = [];
	for (const nav of navItems) {
		if (nav.id === 'home') {
			items.push({
				id: nav.id,
				label: nav.label,
				href: '/',
				icon: nav.icon,
				active: pathname === '/'
			});
			continue;
		}

		if (nav.id === 'systems') {
			const children: BreadcrumbRootChild[] = sortNodes(nodes, 'name', 'asc').map((node) => ({
				id: `system:${node.id}`,
				label: displayNodeName(node),
				href: systemHref(node.id),
				active: activeItemId === `system:${node.id}`
			}));
			items.push({
				id: nav.id,
				label: nav.label,
				href: nav.href,
				icon: nav.icon,
				active: currentNavId === nav.id,
				children
			});
			continue;
		}

		if (nav.id === 'os') {
			const children: BreadcrumbRootChild[] = buildFamilyList(nodes).map((family) => ({
				id: `os.${family.id}`,
				label: family.label,
				href: osFilterHref(family.id),
				active: false
			}));
			items.push({
				id: nav.id,
				label: nav.label,
				href: nav.href,
				icon: nav.icon,
				active: currentNavId === nav.id,
				children
			});
			continue;
		}

		if (nav.id === 'monitors') {
			const children: BreadcrumbRootChild[] = buildMonitorTargets(nodes).map((target) => ({
				id: target.id,
				label: target.label,
				href: target.href,
				active: false
			}));
			items.push({
				id: nav.id,
				label: nav.label,
				href: nav.href,
				icon: nav.icon,
				active: currentNavId === nav.id,
				children
			});
			continue;
		}

		const children = dedupeChildren(
			groups
				.filter((group) => group.navId === nav.id)
				.flatMap((group) => group.items)
				.map((item) => ({
					id: item.id,
					label: item.label,
					href: item.href,
					active: item.id === activeItemId
				}))
		);

		items.push({
			id: nav.id,
			label: nav.label,
			href: nav.href,
			icon: nav.icon,
			active: currentNavId === nav.id,
			children
		});
	}

	return {
		label: siteConfig.title,
		href: '/',
		faviconSrc,
		onNavigateHome,
		items
	};
}

export function buildBreadcrumbs(pathname: string, nodes: BeszelNode[]): BreadcrumbCrumb[] {
	const segments = pathname.split('/').filter(Boolean);

	if (pathname === '/systems') {
		const siblings: BreadcrumbSibling[] = sortNodes(nodes, 'name', 'asc').map((item) => ({
			id: `system:${item.id}`,
			label: displayNodeName(item),
			href: systemHref(item.id),
			active: false
		}));
		return [{ label: t('nav.systems'), siblings }];
	}

	if (pathname.startsWith('/os')) {
		const osId = decodeURIComponent(segments[1] ?? '')
			.trim()
			.toLowerCase();
		const families = buildFamilyList(nodes);
		const family = families.find((entry) => entry.id === osId) ?? null;
		const siblings: BreadcrumbSibling[] = families.map((entry) => ({
			id: `os.${entry.id}`,
			label: entry.label,
			href: osFilterHref(entry.id),
			active: entry.id === osId
		}));
		if (!family) {
			return [{ label: t('os.title'), siblings }];
		}
		return [
			{ label: t('nav.os'), href: '/os', siblings: [] },
			{ label: family.label, siblings }
		];
	}

	if (pathname.startsWith('/monitors')) {
		const monitorParam = decodeURIComponent(segments[1] ?? '').trim();
		const active = monitorParam.toLowerCase();
		const targets = buildMonitorTargets(nodes);
		const siblings: BreadcrumbSibling[] = targets.map((target) => ({
			id: target.id,
			label: target.label,
			href: target.href,
			active: target.target.toLowerCase() === active
		}));
		if (!monitorParam) {
			return [{ label: t('nav.monitors'), siblings }];
		}
		const current = targets.find((target) => target.target.toLowerCase() === active);
		return [
			{ label: t('nav.monitors'), href: '/monitors', siblings: [] },
			{ label: current?.label ?? monitorParam, siblings }
		];
	}

	if (!pathname.startsWith('/systems/')) return [];

	const systemId = decodeURIComponent(pathname.slice('/systems/'.length).split('/')[0] ?? '');
	if (!systemId) return [];

	const node = nodes.find((item) => item.id === systemId) ?? null;
	const label = node ? displayNodeName(node) : systemId;
	const family = node ? extractOsFamily(node.os) : 'Other';
	const familyId = family.toLowerCase();

	const familySiblings: BreadcrumbSibling[] = [
		{ id: '__all__', label: t('crumbs.allSystems'), href: '/systems', active: false },
		...buildFamilyList(nodes).map((entry) => ({
			id: entry.id,
			label: entry.label,
			href: osFilterHref(entry.id),
			active: entry.id === familyId
		}))
	];

	const nodeSiblings: BreadcrumbSibling[] = nodes
		.filter((item) => extractOsFamily(item.os).toLowerCase() === familyId)
		.sort((a, b) =>
			displayNodeName(a).localeCompare(displayNodeName(b), undefined, {
				numeric: true,
				sensitivity: 'base'
			})
		)
		.map((item) => ({
			id: item.id,
			label: displayNodeName(item),
			href: systemHref(item.id),
			active: item.id === systemId
		}));

	return [
		{ label: family, href: osFilterHref(familyId), siblings: familySiblings },
		{ label, siblings: nodeSiblings }
	];
}
