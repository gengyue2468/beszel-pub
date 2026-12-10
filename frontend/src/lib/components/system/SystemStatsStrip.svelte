<script lang="ts">
	import StatCard from './StatCard.svelte';
	import { t, type BeszelNode } from '#lib';
	import {
		formatBytes,
		formatLoad,
		formatLoadTooltip,
		formatPercent,
		formatRate,
		formatUptime
	} from '#lib/utils/format.js';
	import { swapPercent } from '#lib/utils/system-detail.js';

	interface Props {
		node: BeszelNode | null;
		loading?: boolean;
	}

	let { node, loading = false }: Props = $props();

	const swapPct = $derived(swapPercent(node));
	const memoryTitle = $derived(
		node && (node.memoryUsedBytes !== null || node.memoryTotalBytes !== null)
			? `${formatBytes(node.memoryUsedBytes)} / ${formatBytes(node.memoryTotalBytes)}`
			: ''
	);
	const diskTitle = $derived(
		node && (node.diskUsedBytes !== null || node.diskTotalBytes !== null)
			? `${formatBytes(node.diskUsedBytes)} / ${formatBytes(node.diskTotalBytes)}`
			: ''
	);
	const swapTitle = $derived(
		node && (node.swapUsedBytes !== null || node.swapTotalBytes !== null)
			? `${formatBytes(node.swapUsedBytes)} / ${formatBytes(node.swapTotalBytes)}`
			: ''
	);
	const networkTitle = $derived(
		node
			? `↑ ${formatRate(node.network.txBytesPerSecond)} / ↓ ${formatRate(node.network.rxBytesPerSecond)}`
			: ''
	);
	const hasNetworkRate = $derived(
		node !== null &&
			(node.network.txBytesPerSecond !== null || node.network.rxBytesPerSecond !== null)
	);
</script>

<section
	aria-label={t('system.liveMetrics')}
	class="grid grid-cols-2 divide-x divide-y divide-line-subtle overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/35 sm:grid-cols-4 lg:grid-cols-7 lg:divide-y-0"
>
	<StatCard label={t('system.cpu')} {loading}>{formatPercent(node?.cpuPercent)}</StatCard>

	<StatCard label={t('system.memory')} title={memoryTitle} {loading}>
		{formatPercent(node?.memoryPercent)}
	</StatCard>

	<StatCard label={t('system.disk')} title={diskTitle} {loading}>
		{formatPercent(node?.diskPercent)}
	</StatCard>

	<StatCard label={t('system.swap')} title={swapTitle} {loading}>
		{swapPct !== null ? formatPercent(swapPct) : '—'}
	</StatCard>

	<StatCard label={t('system.network')} title={networkTitle} skeletonWidth="64px" {loading}>
		{hasNetworkRate && node
			? formatRate((node.network.txBytesPerSecond ?? 0) + (node.network.rxBytesPerSecond ?? 0))
			: '—'}
	</StatCard>

	<StatCard
		label={t('system.load')}
		title={formatLoadTooltip(node?.loadAverage)}
		skeletonWidth="44px"
		{loading}
	>
		{formatLoad(node?.loadAverage)}
	</StatCard>

	<StatCard label={t('system.uptime')} skeletonWidth="52px" {loading}>
		{formatUptime(node?.uptimeSeconds)}
	</StatCard>
</section>
