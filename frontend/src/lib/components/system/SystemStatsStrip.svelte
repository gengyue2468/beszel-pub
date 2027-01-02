<script lang="ts">
	import SystemSection from './SystemSection.svelte';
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
	import { formatLastSeen } from '#lib/utils/time.js';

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
	const isOffline = $derived(node !== null && node.status !== 'up');
	const lastSeen = $derived(node?.lastSeenAt ?? node?.updatedAt ?? '');
</script>

<SystemSection
	id="live-metrics"
	title={t('system.liveMetrics')}
	ariaLabel={t('system.liveMetrics')}
>
	<div class="table-scroll" class:is-dimmed={isOffline}>
		<table class="data-table">
			<thead>
				<tr>
					<th scope="col">{t('system.cpu')}</th>
					<th scope="col">{t('system.memory')}</th>
					<th scope="col">{t('system.disk')}</th>
					<th scope="col">{t('system.swap')}</th>
					<th scope="col">{t('system.network')}</th>
					<th scope="col">{t('system.load')}</th>
					<th scope="col">{isOffline ? t('system.lastSeen') : t('system.uptime')}</th>
				</tr>
			</thead>
			<tbody>
				<tr>
					<td title={formatPercent(node?.cpuPercent)}>{formatPercent(node?.cpuPercent)}</td>
					<td title={memoryTitle}>{formatPercent(node?.memoryPercent)}</td>
					<td title={diskTitle}>{formatPercent(node?.diskPercent)}</td>
					<td title={swapTitle}>{formatPercent(swapPct)}</td>
					<td title={networkTitle}>
						{!hasNetworkRate || !node
							? '—'
							: formatRate(
									(node.network.txBytesPerSecond ?? 0) + (node.network.rxBytesPerSecond ?? 0)
								)}
					</td>
					<td title={formatLoadTooltip(node?.loadAverage)}>
						{!node?.loadAverage ? '—' : formatLoad(node.loadAverage)}
					</td>
					<td
						title={isOffline && lastSeen ? formatLastSeen(lastSeen, { seconds: true }) : undefined}
					>
						{isOffline && lastSeen
							? formatLastSeen(lastSeen, { seconds: false, suffix: false })
							: formatUptime(node?.uptimeSeconds)}
					</td>
				</tr>
			</tbody>
		</table>
	</div>
</SystemSection>
