<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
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

	function barColor(pct: number | null): string {
		if (pct === null) return 'var(--color-line-subtle)';
		if (pct >= 85) return '#ff7369';
		if (pct >= 65) return '#ffa344';
		return '#529cca';
	}
</script>

{#if rows.length > 0}
	<SystemSection title={t('system.memorySwap')} ariaLabel={t('system.memorySwap')}>
		{#if ramBreakdown}
			<div class="rounded-md border border-line-subtle bg-surface-secondary/35 p-3.5">
				<div class="mb-2 flex flex-wrap items-center justify-between gap-2 text-[11px]">
					<span class="font-medium text-ink">{t('system.ram')}</span>
					<div class="flex flex-wrap items-center gap-3 font-num text-ink-muted tabular-nums">
						<span class="inline-flex items-center gap-1.5">
							<span class="inline-block h-2 w-0.5 rounded-full bg-[#4dab9a]"></span>
							{t('common.used')}
							<span class="text-ink">{formatBytes(ramBreakdown.used)}</span>
						</span>
						<span class="inline-flex items-center gap-1.5">
							<span class="inline-block h-2 w-0.5 rounded-full bg-[#529cca]"></span>
							{t('system.buffCache')}
							<span class="text-ink">{formatBytes(ramBreakdown.cache)}</span>
						</span>
						<span class="inline-flex items-center gap-1.5">
							<span class="inline-block h-2 w-0.5 rounded-full bg-line"></span>
							{t('system.free')}
							<span class="text-ink">{formatBytes(ramBreakdown.free)}</span>
						</span>
					</div>
				</div>
				<div
					class="flex h-2.5 w-full overflow-hidden rounded-xs bg-surface-hover"
					role="img"
					aria-label={t('system.ram')}
				>
					{#if ramBreakdown.usedPct > 0}
						<Tooltip
							text="{t('common.used')}: {formatBytes(ramBreakdown.used)} ({formatPercent(
								ramBreakdown.usedPct
							)})"
							side="top"
						>
							{#snippet trigger({ props })}
								<div
									{...props}
									class="h-full bg-[#4dab9a] transition-[width] duration-300"
									style="width: {ramBreakdown.usedPct.toFixed(2)}%;"
								></div>
							{/snippet}
						</Tooltip>
					{/if}
					{#if ramBreakdown.cachePct > 0}
						<Tooltip
							text="{t('system.buffCache')}: {formatBytes(ramBreakdown.cache)} ({formatPercent(
								ramBreakdown.cachePct
							)})"
							side="top"
						>
							{#snippet trigger({ props })}
								<div
									{...props}
									class="h-full bg-[#529cca]/75 transition-[width] duration-300"
									style="width: {ramBreakdown.cachePct.toFixed(2)}%;"
								></div>
							{/snippet}
						</Tooltip>
					{/if}
				</div>
			</div>
		{/if}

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
									<span class="inline-flex items-center justify-end gap-2">
										<span
											class="hidden h-1.5 w-20 overflow-hidden rounded-full bg-surface-hover sm:inline-block"
										>
											<span
												class="block h-full rounded-full transition-[width] duration-300"
												style="width: {Math.max(
													0,
													Math.min(100, row.pct ?? 0)
												)}%; background-color: {barColor(row.pct)};"
											></span>
										</span>
										<span class="rounded-sm px-1.5 py-0.5 {usageBadgeClass(row.pct)}">
											{formatPercent(row.pct)}
										</span>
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
