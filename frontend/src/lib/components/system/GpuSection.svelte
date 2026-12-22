<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelGpuData, type BeszelNode } from '#lib';
	import { formatBytes, formatPercent, usageBadgeClass } from '#lib/utils/format.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const gpus = $derived.by<Array<{ id: string; data: BeszelGpuData }>>(() => {
		if (!node?.gpus) return [];
		return Object.entries(node.gpus)
			.sort(([a], [b]) => a.localeCompare(b))
			.map(([id, data]) => ({ id, data }));
	});

	function barColor(pct: number | null): string {
		if (pct === null) return 'var(--color-line-subtle)';
		if (pct >= 85) return '#ff7369';
		if (pct >= 65) return '#ffa344';
		return '#9a6dd7';
	}

	function vramPercent(g: BeszelGpuData): number | null {
		if (g.memoryUsedBytes === null || g.memoryTotalBytes === null || g.memoryTotalBytes <= 0) {
			return null;
		}
		return Math.max(0, Math.min(100, (g.memoryUsedBytes / g.memoryTotalBytes) * 100));
	}
</script>

{#if gpus.length > 0}
	<SystemSection title={t('system.gpu')}>
		<div class="grid grid-cols-1 gap-3 {gpus.length > 1 ? 'md:grid-cols-2' : ''}">
			{#each gpus as { id, data } (id)}
				{@const vramPct = vramPercent(data)}
				<div class="rounded-md border border-line-subtle bg-surface-secondary/35 p-3.5 text-xs">
					<div class="mb-2.5 flex items-center justify-between gap-2">
						<h3 class="truncate font-medium text-ink">
							{data.name || `GPU ${id}`}
						</h3>
						<div
							class="flex shrink-0 items-center gap-2 font-num text-[11px] text-ink-muted tabular-nums"
						>
							{#if data.powerWatts !== null}
								<span>{data.powerWatts.toFixed(1)} W</span>
							{/if}
							{#if data.temperatureCelsius !== null}
								<span>{data.temperatureCelsius.toFixed(1)} °C</span>
							{/if}
						</div>
					</div>

					<div class="grid grid-cols-1 gap-3 sm:grid-cols-2">
						{#if data.usagePercent !== null}
							<div>
								<div class="flex items-center justify-between gap-2 text-[11px]">
									<span class="text-ink-muted">{t('system.utilization')}</span>
									<span
										class="rounded-sm px-1.5 py-0.5 font-num font-medium tabular-nums {usageBadgeClass(
											data.usagePercent
										)}"
									>
										{formatPercent(data.usagePercent)}
									</span>
								</div>
								<div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-surface-hover">
									<div
										class="h-full rounded-full transition-[width,background-color] duration-300"
										style="width: {Math.max(
											0,
											Math.min(100, data.usagePercent)
										)}%; background-color: {barColor(data.usagePercent)};"
									></div>
								</div>
							</div>
						{/if}

						{#if vramPct !== null}
							<div>
								<div class="flex items-center justify-between gap-2 text-[11px]">
									<span class="text-ink-muted">{t('system.vram')}</span>
									<span class="font-num text-ink-secondary tabular-nums">
										{formatBytes(data.memoryUsedBytes)} / {formatBytes(data.memoryTotalBytes)}
									</span>
								</div>
								<div class="mt-1.5 h-1.5 w-full overflow-hidden rounded-full bg-surface-hover">
									<div
										class="h-full rounded-full transition-[width,background-color] duration-300"
										style="width: {vramPct.toFixed(1)}%; background-color: {barColor(vramPct)};"
									></div>
								</div>
							</div>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	</SystemSection>
{/if}
