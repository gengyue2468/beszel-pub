<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelGpuData, type BeszelNode } from '#lib';
	import { formatBytes, formatPercent, usageTone } from '#lib/utils/format.js';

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

	function vramPercent(g: BeszelGpuData): number | null {
		if (g.memoryUsedBytes === null || g.memoryTotalBytes === null || g.memoryTotalBytes <= 0) {
			return null;
		}
		return Math.max(0, Math.min(100, (g.memoryUsedBytes / g.memoryTotalBytes) * 100));
	}
</script>

{#if gpus.length > 0}
	<SystemSection title={t('system.gpu')}>
		<div class="table-scroll">
			<table class="data-table">
				<thead>
					<tr>
						<th scope="col">GPU</th>
						<th scope="col" class="num">{t('system.utilization')}</th>
						<th scope="col" class="num">{t('system.vram')}</th>
						<th scope="col" class="num">W</th>
						<th scope="col" class="num">°C</th>
					</tr>
				</thead>
				<tbody>
					{#each gpus as { id, data } (id)}
						{@const vram = vramPercent(data)}
						<tr>
							<td>{data.name || `GPU ${id}`}</td>
							<td class="num tone-{usageTone(data.usagePercent)}">
								{formatPercent(data.usagePercent)}
							</td>
							<td class="num" title={vram !== null ? formatPercent(vram) : undefined}>
								{#if data.memoryUsedBytes !== null && data.memoryTotalBytes !== null}
									{formatBytes(data.memoryUsedBytes)} / {formatBytes(data.memoryTotalBytes)}
								{:else}
									—
								{/if}
							</td>
							<td class="num">
								{data.powerWatts !== null ? `${data.powerWatts.toFixed(1)}` : '—'}
							</td>
							<td class="num">
								{data.temperatureCelsius !== null ? `${data.temperatureCelsius.toFixed(1)}` : '—'}
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</SystemSection>
{/if}
