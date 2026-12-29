<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatBytes, formatMs, formatPercent, formatRate } from '#lib/utils/format.js';
	import { fsPercent } from '#lib/utils/system-detail.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const filesystems = $derived(node?.filesystems ?? []);
</script>

{#if node && (filesystems.length > 0 || node.diskIo)}
	<SystemSection title={t('system.storageTitle')} ariaLabel={t('system.storage')} icon="storage">
		<div class="system-grid system-grid--auto system-storage-grid">
			{#if filesystems.length > 0}
				<div class="card card--flush">
					<div class="card__header">
						<h3 class="card__title">{t('system.filesystems')}</h3>
					</div>
					<div class="system-filesystems">
						{#each filesystems as fs (fs.name)}
							{@const pct = fsPercent(fs.usedBytes, fs.totalBytes)}
							{@const clamped = Math.max(0, Math.min(100, pct ?? 0))}
							<div class="system-filesystem">
								<div
									class="overview-gauge system-filesystem__donut"
									style:--gauge-value="{clamped}%"
									role="img"
									aria-label="{fs.name}: {formatPercent(pct)}"
								>
									<span>{formatPercent(pct)}</span>
								</div>
								<div class="system-filesystem__details">
									<strong>{fs.name}</strong>
									<span>{t('common.used')}: {formatBytes(fs.usedBytes)}</span>
									<span>{t('common.total')}: {formatBytes(fs.totalBytes)}</span>
								</div>
							</div>
						{/each}
					</div>
					<div class="table-wrap">
						<table class="data-table">
							<thead>
								<tr>
									<th scope="col">{t('common.mount')}</th>
									<th scope="col" class="is-right">{t('common.used')}</th>
									<th scope="col" class="is-right">{t('system.free')}</th>
									<th scope="col" class="is-right">{t('common.total')}</th>
									<th scope="col" class="is-right">{t('common.usage')}</th>
								</tr>
							</thead>
							<tbody>
								{#each filesystems as fs (fs.name)}
									{@const pct = fsPercent(fs.usedBytes, fs.totalBytes)}
									{@const free =
										fs.totalBytes !== null && fs.usedBytes !== null
											? Math.max(0, fs.totalBytes - fs.usedBytes)
											: null}
									<tr>
										<td class="font-mono">{fs.name}</td>
										<td class="is-right font-num">{formatBytes(fs.usedBytes)}</td>
										<td class="is-right font-num">{formatBytes(free)}</td>
										<td class="is-right font-num">{formatBytes(fs.totalBytes)}</td>
										<td class="is-right">
											{formatPercent(pct)}
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				</div>
			{/if}

			{#if node.diskIo}
				{@const io = node.diskIo}
				{@const rwText = `${formatRate(io.readBytesPerSecond)} / ${formatRate(io.writeBytesPerSecond)}`}
				{@const totalRwText = `${formatBytes(io.readBytesTotal)} / ${formatBytes(io.writeBytesTotal)}`}
				<div class="card card--flush">
					<div class="card__header">
						<h3 class="card__title">{t('system.diskIo')}</h3>
					</div>
					<div class="card__body system-disk-io">
						<div class="info-grid system-disk-io__grid">
							<div class="info-item" title={rwText}>
								<p class="info-item__label">{t('system.readWrite')}</p>
								<p class="info-item__value">{rwText}</p>
							</div>
							<div class="info-item" title={totalRwText}>
								<p class="info-item__label">{t('system.totalRW')}</p>
								<p class="info-item__value">{totalRwText}</p>
							</div>
							<div class="info-item">
								<p class="info-item__label">{t('system.utilization')}</p>
								<p class="info-item__value">{formatPercent(io.utilizationPercent)}</p>
							</div>
							<div class="info-item">
								<p class="info-item__label">{t('system.queueDepth')}</p>
								<p class="info-item__value">
									{io.queueDepth !== null ? io.queueDepth.toFixed(2) : '—'}
								</p>
							</div>
							<div class="info-item">
								<p class="info-item__label">{t('system.readTime')}</p>
								<p class="info-item__value">{formatPercent(io.readTimePercent)}</p>
							</div>
							<div class="info-item">
								<p class="info-item__label">{t('system.writeTime')}</p>
								<p class="info-item__value">{formatPercent(io.writeTimePercent)}</p>
							</div>
							<div class="info-item">
								<p class="info-item__label">{t('system.readAwait')}</p>
								<p class="info-item__value">{formatMs(io.readAwaitMs)}</p>
							</div>
							<div class="info-item">
								<p class="info-item__label">{t('system.writeAwait')}</p>
								<p class="info-item__value">{formatMs(io.writeAwaitMs)}</p>
							</div>
						</div>
					</div>
				</div>
			{/if}
		</div>
	</SystemSection>
{/if}
