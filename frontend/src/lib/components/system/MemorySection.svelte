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
		buffCache: number | null;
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
			const buffCache = node.memoryBuffCacheBytes ?? null;
			const free =
				node.memoryTotalBytes !== null && node.memoryUsedBytes !== null
					? Math.max(0, node.memoryTotalBytes - node.memoryUsedBytes - (buffCache ?? 0))
					: null;
			list.push({
				id: 'ram',
				label: t('system.ram'),
				used: node.memoryUsedBytes,
				buffCache,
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
				buffCache: null,
				free: Math.max(0, node.swapTotalBytes - used),
				total: node.swapTotalBytes,
				pct: swapPercent(node)
			});
		}
		return list;
	});
</script>

{#if rows.length > 0}
	<SystemSection
		id="memory-details"
		title={t('system.memorySwap')}
		ariaLabel={t('system.memorySwap')}
	>
		<div class="table-scroll">
			<table class="data-table">
				<thead>
					<tr>
						<th scope="col">{t('system.type')}</th>
						<th scope="col" class="num">{t('common.used')}</th>
						<th scope="col" class="num">{t('system.buffCache')}</th>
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
							<td class="num">{formatBytes(row.buffCache)}</td>
							<td class="num">{formatBytes(row.free)}</td>
							<td class="num">{formatBytes(row.total)}</td>
							<td class="num">{formatPercent(row.pct)}</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>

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
