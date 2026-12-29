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
		if (pct === null) return 'var(--vf-color-border-low-contrast)';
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
	<SystemSection title={t('system.gpu')} icon="cpu">
		<div class="system-grid {gpus.length > 1 ? 'system-grid--auto' : ''}">
			{#each gpus as { id, data } (id)}
				{@const vramPct = vramPercent(data)}
				<div class="panel">
					<div class="gpu-card__header">
						<h3 class="gpu-card__name">{data.name || `GPU ${id}`}</h3>
						<div class="gpu-card__meta">
							{#if data.powerWatts !== null}
								<span>{data.powerWatts.toFixed(1)} W</span>
							{/if}
							{#if data.temperatureCelsius !== null}
								<span>{data.temperatureCelsius.toFixed(1)} °C</span>
							{/if}
						</div>
					</div>

					<div class="gpu-metrics">
						{#if data.usagePercent !== null}
							<div>
								<div class="gpu-metric__row">
									<span class="u-muted">{t('system.utilization')}</span>
									<span class="p-badge font-num {usageBadgeClass(data.usagePercent)}">
										{formatPercent(data.usagePercent)}
									</span>
								</div>
								<div class="bar bar--thin">
									<span
										class="bar__fill"
										style="width: {Math.max(
											0,
											Math.min(100, data.usagePercent)
										)}%; background-color: {barColor(data.usagePercent)};"
									></span>
								</div>
							</div>
						{/if}

						{#if vramPct !== null}
							<div>
								<div class="gpu-metric__row">
									<span class="u-muted">{t('system.vram')}</span>
									<span class="font-num u-muted">
										{formatBytes(data.memoryUsedBytes)} / {formatBytes(data.memoryTotalBytes)}
									</span>
								</div>
								<div class="bar bar--thin">
									<span
										class="bar__fill"
										style="width: {vramPct.toFixed(1)}%; background-color: {barColor(vramPct)};"
									></span>
								</div>
							</div>
						{/if}
					</div>
				</div>
			{/each}
		</div>
	</SystemSection>
{/if}
