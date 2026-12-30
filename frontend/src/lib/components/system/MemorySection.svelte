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
	<SystemSection title={t('system.memorySwap')} ariaLabel={t('system.memorySwap')}>
		<div class="table-scroll">
			<table class="data-table">
				<thead>
					<tr>
						<th scope="col">{t('system.type')}</th>
						<th scope="col" class="num">{t('common.used')}</th>
						<th scope="col" class="num">{t('system.free')}</th>
						<th scope="col" class="num">{t('common.total')}</th>
						<th scope="col" class="num">{t('common.usage')}</th>
					</tr>
				</thead>
				<tbody>
					{#each rows as row (row.id)}
						<tr>
							<td>{row.label}</td>
							<td class="num">{formatBytes(row.used)}</td>
							<td class="num">{formatBytes(row.free)}</td>
							<td class="num">{formatBytes(row.total)}</td>
							<td class="num">{formatPercent(row.pct)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

		{#if ramBreakdown}
			<dl class="kv-grid">
				<div>
					<dt>{t('common.used')}</dt>
					<dd>{formatBytes(ramBreakdown.used)} ({formatPercent(ramBreakdown.usedPct)})</dd>
				</div>
				<div>
					<dt>{t('system.buffCache')}</dt>
					<dd>{formatBytes(ramBreakdown.cache)} ({formatPercent(ramBreakdown.cachePct)})</dd>
				</div>
				<div>
					<dt>{t('system.free')}</dt>
					<dd>{formatBytes(ramBreakdown.free)} ({formatPercent(ramBreakdown.freePct)})</dd>
				</div>
			</dl>
		{/if}

		{#if node?.swapIo}
			<dl class="kv-grid">
				<div>
					<dt>{t('system.swapIo')} {t('system.swapIn')}</dt>
					<dd>{formatRate(node.swapIo.inBytesPerSecond)}</dd>
				</div>
				<div>
					<dt>{t('system.swapIo')} {t('system.swapOut')}</dt>
					<dd>{formatRate(node.swapIo.outBytesPerSecond)}</dd>
				</div>
			</dl>
		{/if}
	</SystemSection>
{/if}
