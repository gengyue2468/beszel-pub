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
	import CanonicalIcon from '#lib/ui/icon/CanonicalIcon.svelte';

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
			? `${t('overview.upload')} ${formatRate(node.network.txBytesPerSecond)} / ${t('overview.download')} ${formatRate(node.network.rxBytesPerSecond)}`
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

{#snippet usageCard(label: string, icon: string, value: number | null | undefined, detail = '')}
	<article class="dashboard-card system-summary__card" title={detail}>
		<h3 class="dashboard-card__title"><CanonicalIcon name={icon} size={24} />{label}</h3>
		<div class="system-summary__item">
			<strong>{formatPercent(value)}</strong>
		</div>
	</article>
{/snippet}

<section class="system-summary" aria-label={t('system.liveMetrics')}>
	<h2 class="dashboard-card__title">{t('system.liveMetrics')}</h2>
	<div class="system-summary__grid" class:is-dimmed={isOffline}>
		{@render usageCard(t('system.cpu'), 'cpu', node?.cpuPercent)}
		{@render usageCard(t('system.memory'), 'memory', node?.memoryPercent, memoryTitle)}
		{@render usageCard(t('system.disk'), 'storage', node?.diskPercent, diskTitle)}
		{@render usageCard(t('system.swap'), 'memory', swapPct, swapTitle)}
		<article class="dashboard-card system-summary__card" title={networkTitle}>
			<h3 class="dashboard-card__title">
				<CanonicalIcon name="network" size={24} />{t('system.network')}
			</h3>
			<div class="system-summary__item">
				<strong>
					{!hasNetworkRate || !node
						? '—'
						: formatRate(
								(node.network.txBytesPerSecond ?? 0) + (node.network.rxBytesPerSecond ?? 0)
							)}
				</strong>
			</div>
		</article>
		<article
			class="dashboard-card system-summary__card"
			title={formatLoadTooltip(node?.loadAverage)}
		>
			<h3 class="dashboard-card__title">
				<CanonicalIcon name="chart" size={24} />{t('system.load')}
			</h3>
			<div class="system-summary__item">
				<strong>
					{!node?.loadAverage ? '—' : formatLoad(node.loadAverage)}
				</strong>
			</div>
		</article>
		{#if node && node.status !== 'up' && node.updatedAt}
			<article
				class="dashboard-card system-summary__card"
				title={formatLastSeen(node.updatedAt, { seconds: true })}
			>
				<h3 class="dashboard-card__title">
					<CanonicalIcon name="status" size={24} />{t('system.lastSeen')}
				</h3>
				<div class="system-summary__item">
					<strong>
						{formatLastSeen(node.updatedAt, { seconds: false, suffix: false })}
					</strong>
				</div>
			</article>
		{:else}
			<article class="dashboard-card system-summary__card" title={bootTimeTitle}>
				<h3 class="dashboard-card__title">
					<CanonicalIcon name="status" size={24} />{t('system.uptime')}
				</h3>
				<div class="system-summary__item">
					<strong>
						{formatUptime(node?.uptimeSeconds)}
					</strong>
				</div>
			</article>
		{/if}
	</div>
</section>
