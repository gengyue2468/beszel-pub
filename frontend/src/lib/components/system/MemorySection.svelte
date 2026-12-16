<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatBytes, formatPercent, usageBadgeClass } from '#lib/utils/format.js';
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
</script>

{#if rows.length > 0}
	<SystemSection title={t('system.memorySwap')} ariaLabel={t('system.memorySwap')}>
		<div class="overflow-hidden rounded-md border border-line-subtle">
			<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
				<table class="w-full border-collapse text-xs">
					<thead>
						<tr class="border-b border-line-subtle text-[11px] text-ink-muted">
							<th class="px-3.5 py-2 text-left font-medium whitespace-nowrap">
								{t('system.type')}
							</th>
							<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
								{t('common.used')}
							</th>
							<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
								{t('system.free')}
							</th>
							<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
								{t('common.total')}
							</th>
							<th class="px-3.5 py-2 text-right font-medium whitespace-nowrap">
								{t('common.usage')}
							</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-line-subtle">
						{#each rows as row (row.id)}
							<tr class="hover:bg-surface-secondary">
								<td class="px-3.5 py-1.5 font-medium whitespace-nowrap text-ink">
									{row.label}
								</td>
								<td
									class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{formatBytes(row.used)}
								</td>
								<td
									class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{formatBytes(row.free)}
								</td>
								<td
									class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{formatBytes(row.total)}
								</td>
								<td class="px-3.5 py-1.5 text-right font-num whitespace-nowrap tabular-nums">
									<span class="rounded-sm px-1.5 py-0.5 {usageBadgeClass(row.pct)}">
										{formatPercent(row.pct)}
									</span>
								</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	</SystemSection>
{/if}
