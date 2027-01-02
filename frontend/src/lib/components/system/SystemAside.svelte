<script lang="ts">
	import { t, type BeszelNode } from '#lib';
	import {
		formatBytes,
		formatCount,
		formatRate,
		statusTone,
		statusLabel
	} from '#lib/utils/format.js';
	import { summarizeCpu } from '#lib/utils/system-detail.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const cpu = $derived(summarizeCpu(node));
	const lastSeen = $derived(node?.lastSeenAt ?? node?.updatedAt ?? '');
	const batteryPct = $derived(node?.battery?.percent ?? null);
	const interfaceTotals = $derived.by(() => {
		let tx: number | null = null;
		let rx: number | null = null;
		for (const iface of Object.values(node?.network.interfaces ?? {})) {
			if (iface.txBytesTotal != null) tx = (tx ?? 0) + iface.txBytesTotal;
			if (iface.rxBytesTotal != null) rx = (rx ?? 0) + iface.rxBytesTotal;
		}
		return { tx, rx };
	});
	const hasCapacity = $derived(
		node &&
			(node.memoryUsedBytes != null ||
				node.memoryTotalBytes != null ||
				node.diskUsedBytes != null ||
				node.diskTotalBytes != null ||
				node.swapUsedBytes != null ||
				node.swapTotalBytes != null)
	);
	const hasNetwork = $derived(
		node &&
			(node.network.txBytesPerSecond != null ||
				node.network.rxBytesPerSecond != null ||
				interfaceTotals.tx !== null ||
				interfaceTotals.rx !== null)
	);
</script>

{#if node}
	<aside class="rightinfo" aria-label={t('system.system')}>
		<fieldset class="box">
			<legend>{t('system.system')}</legend>
			<dl class="kv">
				<dt>{t('sort.status')}</dt>
				<dd class="tone-{statusTone(node.status)}">{statusLabel(node.status)}</dd>
				{#if node.os}
					<dt>OS</dt>
					<dd>{node.os}</dd>
				{/if}
				{#if node.kernel}
					<dt>{t('preview.kernel')}</dt>
					<dd>{node.kernel}</dd>
				{/if}
				{#if cpu}
					<dt>{t('system.cpu')}</dt>
					<dd>{cpu}</dd>
				{/if}
				{#if node.arch}
					<dt>{t('preview.arch')}</dt>
					<dd>{node.arch}</dd>
				{/if}
				{#if node.status !== 'up' && lastSeen}
					<dt>{t('system.lastSeen')}</dt>
					<dd title={formatLastSeen(lastSeen, { seconds: true })}>
						{formatLastSeen(lastSeen)}
					</dd>
				{/if}
				{#if batteryPct !== null}
					<dt>{t('system.battery')}</dt>
					<dd>{Math.round(batteryPct)}%</dd>
				{/if}
				{#if node.pve?.configured}
					<dt>{t('system.proxmoxGuests')}</dt>
					<dd
						title={t('system.proxmoxGuestsTooltip', {
							running: formatCount(node.pve.runningGuests),
							total: formatCount(node.pve.totalGuests)
						})}
					>
						{formatCount(node.pve.runningGuests)} / {formatCount(node.pve.totalGuests)}
					</dd>
				{/if}
				{#if node.containers}
					<dt>{t('system.containers')}</dt>
					<dd
						title={t('system.containersTooltip', {
							running: formatCount(node.containers.running),
							issues: formatCount(node.containers.issues)
						})}
					>
						{formatCount(node.containers.running)}
						{#if node.containers.issues && node.containers.issues > 0}
							<span class="tone-warn">/ {formatCount(node.containers.issues)}</span>
						{/if}
					</dd>
				{/if}
				{#if node.agentVersion}
					<dt>{t('preview.agent')}</dt>
					<dd>{node.agentVersion}</dd>
				{/if}
			</dl>
		</fieldset>

		{#if hasCapacity}
			<fieldset class="box">
				<legend>{t('system.resourceSummary')}</legend>
				{#if node.status !== 'up'}<p class="meta">{t('system.staleMetrics')}</p>{/if}
				<dl class="kv">
					{#if node.memoryUsedBytes != null || node.memoryTotalBytes != null}
						<dt>{t('system.memory')}</dt>
						<dd>{formatBytes(node.memoryUsedBytes)} / {formatBytes(node.memoryTotalBytes)}</dd>
					{/if}
					{#if node.swapUsedBytes != null || node.swapTotalBytes != null}
						<dt>{t('system.swap')}</dt>
						<dd>{formatBytes(node.swapUsedBytes)} / {formatBytes(node.swapTotalBytes)}</dd>
					{/if}
					{#if node.diskUsedBytes != null || node.diskTotalBytes != null}
						<dt>{t('system.disk')}</dt>
						<dd>{formatBytes(node.diskUsedBytes)} / {formatBytes(node.diskTotalBytes)}</dd>
					{/if}
				</dl>
			</fieldset>
		{/if}

		{#if hasNetwork}
			<fieldset class="box">
				<legend>{t('system.networkSummary')}</legend>
				{#if node.status !== 'up'}<p class="meta">{t('system.staleMetrics')}</p>{/if}
				<dl class="kv">
					{#if node.network.txBytesPerSecond != null || node.network.rxBytesPerSecond != null}
						<dt>{t('home.networkIo')}</dt>
						<dd title="{t('overview.upload')} / {t('overview.download')}">
							↑ {formatRate(node.network.txBytesPerSecond)} / ↓ {formatRate(
								node.network.rxBytesPerSecond
							)}
						</dd>
					{/if}
					{#if interfaceTotals.tx !== null || interfaceTotals.rx !== null}
						<dt title={t('home.networkTotalNote')}>{t('home.networkTotal')}</dt>
						<dd title={t('home.networkTotalNote')}>
							↑ {formatBytes(interfaceTotals.tx)} / ↓ {formatBytes(interfaceTotals.rx)}
						</dd>
					{/if}
				</dl>
			</fieldset>
		{/if}

		<fieldset class="box">
			<legend>{t('system.quickLinks')}</legend>
			<ul class="itemlist">
				<li><a href="#live-metrics">{t('system.liveMetrics')}</a></li>
				{#if node.cpuBreakdown || (node.cpuCorePercents && node.cpuCorePercents.length > 0)}
					<li><a href="#cpu-details">{t('system.cpuDetails')}</a></li>
				{/if}
				{#if node.memoryTotalBytes !== null || node.memoryUsedBytes !== null || node.memoryPercent !== null || (node.swapTotalBytes !== null && node.swapTotalBytes > 0)}
					<li><a href="#memory-details">{t('system.memorySwap')}</a></li>
				{/if}
				{#if (node.filesystems?.length ?? 0) > 0 || node.diskIo || node.inodesPercent !== null}
					<li><a href="#storage-details">{t('system.storageTitle')}</a></li>
				{/if}
				{#if Object.keys(node.network.interfaces).length > 0}
					<li><a href="#network-interfaces">{t('system.networkInterfaces')}</a></li>
				{/if}
				{#if node.monitors.length > 0}
					<li><a href="#monitors">{t('monitors.title')}</a></li>
				{/if}
			</ul>
		</fieldset>
	</aside>
{/if}
