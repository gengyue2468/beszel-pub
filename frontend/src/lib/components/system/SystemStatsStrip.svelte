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
	import { formatHktDateTime, formatLastSeen } from '#lib/utils/time.js';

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
	const bootTimeTitle = $derived.by(() => {
		if (!node || node.status !== 'up' || node.uptimeSeconds === null || node.uptimeSeconds <= 0) {
			return '';
		}
		const refMs = node.updatedAt ? Date.parse(node.updatedAt) : Date.now();
		const refSec = Math.floor((Number.isFinite(refMs) ? refMs : Date.now()) / 1000);
		return `${t('system.bootTime')}: ${formatHktDateTime(refSec - node.uptimeSeconds)}`;
	});
	const isOffline = $derived(node !== null && node.status !== 'up');
</script>

<section
	aria-label={t('system.liveMetrics')}
	class="grid grid-cols-2 divide-x divide-y divide-line-subtle overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/35 sm:grid-cols-4 lg:grid-cols-7 lg:divide-y-0"
>
	<div class={isOffline ? 'opacity-60' : ''}>
		<StatCard label={t('system.cpu')} {loading}>{formatPercent(node?.cpuPercent)}</StatCard>
	</div>

	<div class={isOffline ? 'opacity-60' : ''}>
		<StatCard label={t('system.memory')} title={memoryTitle} {loading}>
			{formatPercent(node?.memoryPercent)}
		</StatCard>
	</div>

	<div class={isOffline ? 'opacity-60' : ''}>
		<StatCard label={t('system.disk')} title={diskTitle} {loading}>
			{formatPercent(node?.diskPercent)}
		</StatCard>
	</div>

	<div class={isOffline ? 'opacity-60' : ''}>
		<StatCard label={t('system.swap')} title={swapTitle} {loading}>
			{swapPct !== null ? formatPercent(swapPct) : '—'}
		</StatCard>
	</div>

	<div class={isOffline ? 'opacity-60' : ''}>
		<StatCard label={t('system.network')} title={networkTitle} skeletonWidth="64px" {loading}>
			{hasNetworkRate && node
				? formatRate((node.network.txBytesPerSecond ?? 0) + (node.network.rxBytesPerSecond ?? 0))
				: '—'}
		</StatCard>
	</div>

	<div class={isOffline ? 'opacity-60' : ''}>
		<StatCard
			label={t('system.load')}
			title={formatLoadTooltip(node?.loadAverage)}
			skeletonWidth="72px"
			{loading}
		>
			{#if node?.loadAverage}
				<span class="inline-flex items-baseline gap-1 truncate">
					<span>{formatLoad(node.loadAverage)}</span>
					<span class="text-[11px] font-normal text-ink-muted">
						/ {node.loadAverage[1].toFixed(2)} / {node.loadAverage[2].toFixed(2)}
					</span>
				</span>
			{:else}
				—
			{/if}
		</StatCard>
	</div>

	{#if node && node.status !== 'up' && node.updatedAt}
		<StatCard
			label={t('system.lastSeen')}
			title={formatLastSeen(node.updatedAt, { seconds: true })}
			skeletonWidth="72px"
			{loading}
		>
			{formatLastSeen(node.updatedAt, { seconds: false, suffix: false })}
		</StatCard>
	{:else}
		<StatCard label={t('system.uptime')} title={bootTimeTitle} skeletonWidth="52px" {loading}>
			{formatUptime(node?.uptimeSeconds)}
		</StatCard>
	{/if}
</section>
