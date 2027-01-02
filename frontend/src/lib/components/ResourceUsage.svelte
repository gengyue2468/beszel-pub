<script lang="ts">
	import ServerName from '#lib/components/ServerName.svelte';
	import { systemHref, t } from '#lib';
	import { formatBytes, formatPercent, formatRate } from '#lib/utils/format.js';
	import type { HomeKpiData, RankingCardData } from '#lib/utils/home-data.js';

	interface Props {
		kpi: HomeKpiData | null;
		rankings: RankingCardData[];
		loading?: boolean;
	}

	let { kpi, rankings, loading = false }: Props = $props();
</script>

{#if kpi}
	<fieldset class="box">
		<legend>{t('overview.resources')}</legend>
		<dl class="kv">
			<dt>{t('home.avgCpu')}</dt>
			<dd>{formatPercent(kpi.avgCpuPercent)}</dd>
			<dt>{t('home.avgMemory')}</dt>
			<dd>{formatPercent(kpi.avgMemoryPercent)}</dd>
			<dt>{t('home.avgDisk')}</dt>
			<dd>{formatPercent(kpi.avgDiskPercent)}</dd>
			{#if (kpi.memoryTotalBytes ?? 0) > 0}
				<dt>{t('system.memory')}</dt>
				<dd>{formatBytes(kpi.memoryUsedBytes)} / {formatBytes(kpi.memoryTotalBytes)}</dd>
			{/if}
			{#if (kpi.swapTotalBytes ?? 0) > 0}
				<dt>{t('system.swap')}</dt>
				<dd>{formatBytes(kpi.swapUsedBytes)} / {formatBytes(kpi.swapTotalBytes)}</dd>
			{/if}
			{#if (kpi.diskTotalBytes ?? 0) > 0}
				<dt>{t('system.disk')}</dt>
				<dd>{formatBytes(kpi.diskUsedBytes)} / {formatBytes(kpi.diskTotalBytes)}</dd>
			{/if}
			{#if kpi.totalTxBytes !== null || kpi.totalRxBytes !== null}
				<dt title={t('home.networkTotalNote')}>{t('home.networkTotal')}</dt>
				<dd title={t('home.networkTotalNote')}>
					↑ {formatBytes(kpi.totalTxBytes)} / ↓ {formatBytes(kpi.totalRxBytes)}
				</dd>
			{/if}
			<dt>{t('home.networkIo')}</dt>
			<dd title="{t('overview.upload')} / {t('overview.download')}">
				↑ {formatRate(kpi.totalTxBytesPerSec)} / ↓ {formatRate(kpi.totalRxBytesPerSec)}
			</dd>
			<dt>{t('home.diskIo')}</dt>
			<dd title="{t('overview.read')} / {t('overview.write')}">
				R {formatRate(kpi.totalDiskReadBytesPerSec)} / W {formatRate(kpi.totalDiskWriteBytesPerSec)}
			</dd>
		</dl>
	</fieldset>

	<fieldset class="box">
		<legend>{t('home.topResourceUsage')}</legend>
		{#each rankings as card (card.id)}
			<h3 class="subhead">{card.title}</h3>
			{#if card.entries.length === 0}
				<p class="empty">{t('common.noEntries')}</p>
			{:else}
				<ol class="ranklist">
					{#each card.entries as entry (`${card.id}-${entry.nodeId}`)}
						<li>
							<a href={systemHref(entry.nodeId)} title={entry.nodeName}>
								<ServerName name={entry.nodeName} />
							</a>
							<span class="meta">
								{#if card.unit === 'percent'}
									{formatPercent(entry.value)}
								{:else}
									{formatRate(entry.value)}
								{/if}
							</span>
						</li>
					{/each}
				</ol>
			{/if}
		{/each}
	</fieldset>
{:else if loading}
	<fieldset class="box">
		<legend>{t('overview.resources')}</legend>
		<p class="muted">{t('home.loadingOverview')}</p>
	</fieldset>
{/if}
