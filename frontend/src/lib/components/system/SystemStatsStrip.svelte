<script lang="ts">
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
	}

	let { node }: Props = $props();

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

<section class="dashboard-card system-summary" aria-label={t('system.liveMetrics')}>
	<h2 class="dashboard-card__title">{t('system.liveMetrics')}</h2>
	<div class="system-summary__grid" class:is-dimmed={isOffline}>
		<div class="system-summary__item">
			<span>{t('system.cpu')}</span><strong>
				{formatPercent(node?.cpuPercent)}
			</strong>
		</div>
		<div class="system-summary__item" title={memoryTitle}>
			<span>{t('system.memory')}</span><strong>
				{formatPercent(node?.memoryPercent)}
			</strong><small>{memoryTitle}</small>
		</div>
		<div class="system-summary__item" title={diskTitle}>
			<span>{t('system.disk')}</span><strong>
				{formatPercent(node?.diskPercent)}
			</strong><small>{diskTitle}</small>
		</div>
		<div class="system-summary__item" title={swapTitle}>
			<span>{t('system.swap')}</span><strong>
				{formatPercent(swapPct)}
			</strong><small>{swapTitle}</small>
		</div>
		<div class="system-summary__item" title={networkTitle}>
			<span>{t('system.network')}</span><strong>
				{!hasNetworkRate || !node
					? '—'
					: formatRate((node.network.txBytesPerSecond ?? 0) + (node.network.rxBytesPerSecond ?? 0))}
			</strong><small>{networkTitle}</small>
		</div>
		<div class="system-summary__item" title={formatLoadTooltip(node?.loadAverage)}>
			<span>{t('system.load')}</span><strong>
				{!node?.loadAverage ? '—' : formatLoad(node.loadAverage)}
			</strong>{#if node?.loadAverage}<small>
					{node.loadAverage[1].toFixed(2)} / {node.loadAverage[2].toFixed(2)}
				</small>{/if}
		</div>
		{#if node && node.status !== 'up' && node.updatedAt}
			<div class="system-summary__item" title={formatLastSeen(node.updatedAt, { seconds: true })}>
				<span>{t('system.lastSeen')}</span><strong>
					{formatLastSeen(node.updatedAt, { seconds: false, suffix: false })}
				</strong>
			</div>
		{:else}
			<div class="system-summary__item" title={bootTimeTitle}>
				<span>{t('system.uptime')}</span><strong>
					{formatUptime(node?.uptimeSeconds)}
				</strong>
			</div>
		{/if}
	</div>
</section>
