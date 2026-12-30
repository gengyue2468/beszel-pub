<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatBytes, formatPercent, formatRate } from '#lib/utils/format.js';
	import { swapPercent } from '#lib/utils/system-detail.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	interface MemoryRow {
		id: string;
		label: string;
		used: number | null;
		free: number | null;
		total: number | null;
		pct: number | null;
	}

	const rows = $derived.by<MemoryRow[]>(() => {
		if (!node) return [];
		const list: MemoryRow[] = [];
		if (
			node.memoryTotalBytes !== null ||
			node.memoryUsedBytes !== null ||
			node.memoryPercent !== null
		) {
			const free =
				node.memoryTotalBytes !== null && node.memoryUsedBytes !== null
					? Math.max(0, node.memoryTotalBytes - node.memoryUsedBytes)
					: null;
			list.push({
				id: 'ram',
				label: t('system.ram'),
				used: node.memoryUsedBytes,
				free,
				total: node.memoryTotalBytes,
				pct: node.memoryPercent
			});
		}
		if (node.swapTotalBytes !== null && node.swapTotalBytes > 0) {
			const used = node.swapUsedBytes ?? 0;
			list.push({
				id: 'swap',
				label: t('system.swap'),
				used,
				free: Math.max(0, node.swapTotalBytes - used),
				total: node.swapTotalBytes,
				pct: swapPercent(node)
			});
		}
		return list;
	});

	const ramBreakdown = $derived.by(() => {
		if (
			!node ||
			node.memoryTotalBytes === null ||
			node.memoryTotalBytes <= 0 ||
			node.memoryUsedBytes === null ||
			node.memoryBuffCacheBytes === null ||
			node.memoryBuffCacheBytes === undefined
		) {
			return null;
		}
		const total = node.memoryTotalBytes;
		const used = Math.max(0, Math.min(total, node.memoryUsedBytes));
		const cache = Math.max(0, Math.min(total - used, node.memoryBuffCacheBytes));
		const free = Math.max(0, total - used - cache);
		return {
			used,
			cache,
			free,
			usedPct: (used / total) * 100,
			cachePct: (cache / total) * 100,
			freePct: (free / total) * 100
		};
	});
</script>

{#if rows.length > 0}
	<SystemSection title={t('system.memorySwap')} ariaLabel={t('system.memorySwap')} icon="memory">
		<div class="system-memory-layout">
			{#if ramBreakdown}
				<div class="system-memory-summary">
					<div
						class="overview-gauge system-memory-donut"
						style:--memory-used="{ramBreakdown.usedPct}%"
						style:--memory-cache-end="{ramBreakdown.usedPct + ramBreakdown.cachePct}%"
						role="img"
						aria-label="{t('system.ram')}: {t('common.used')} {formatPercent(
							ramBreakdown.usedPct
						)}, {t('system.buffCache')} {formatPercent(ramBreakdown.cachePct)}, {t(
							'system.free'
						)} {formatPercent(ramBreakdown.freePct)}"
					>
						<span>{formatPercent(ramBreakdown.usedPct)}</span>
					</div>
					<div class="dashboard-legend system-memory-legend">
						<div>
							<span><i class="dashboard-dot dashboard-dot--ok"></i>{t('common.used')}</span><strong>
								{formatBytes(ramBreakdown.used)}
							</strong>
						</div>
						<div>
							<span>
								<i class="dashboard-dot system-memory-dot--cache"></i>{t('system.buffCache')}
							</span><strong>{formatBytes(ramBreakdown.cache)}</strong>
						</div>
						<div>
							<span><i class="dashboard-dot"></i>{t('system.free')}</span><strong>
								{formatBytes(ramBreakdown.free)}
							</strong>
						</div>
					</div>
				</div>
			{/if}

			<div class="card card--flush">
				<div class="table-wrap">
					<table class="data-table">
						<thead>
							<tr>
								<th scope="col">{t('system.type')}</th>
								<th scope="col" class="is-right">{t('common.used')}</th>
								<th scope="col" class="is-right">{t('system.free')}</th>
								<th scope="col" class="is-right">{t('common.total')}</th>
								<th scope="col" class="is-right">{t('common.usage')}</th>
							</tr>
						</thead>
						<tbody>
							{#each rows as row (row.id)}
								<tr>
									<td><span style="font-weight: 500;">{row.label}</span></td>
									<td class="is-right font-num">{formatBytes(row.used)}</td>
									<td class="is-right font-num">{formatBytes(row.free)}</td>
									<td class="is-right font-num">{formatBytes(row.total)}</td>
									<td class="is-right">
										{formatPercent(row.pct)}
									</td>
								</tr>
							{/each}
						</tbody>
					</table>
				</div>
				{#if node?.swapIo}
					<div class="system-swap-io">
						<span class="system-swap-io__title">{t('system.swapIo')}</span>
						<span class="info-item info-item--inline">
							<span class="info-item__label">{t('system.swapIn')}</span>
							<span class="info-item__value">{formatRate(node.swapIo.inBytesPerSecond)}</span>
						</span>
						<span class="info-item info-item--inline">
							<span class="info-item__label">{t('system.swapOut')}</span>
							<span class="info-item__value">{formatRate(node.swapIo.outBytesPerSecond)}</span>
						</span>
					</div>
				{/if}
			</div>
		</div>
	</SystemSection>
{/if}
