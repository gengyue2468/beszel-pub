<script lang="ts">
	import { Reload } from 'svelte-radix';
	import { SkeletonBox } from 'skullet/svelte';
	import MetricChart from '#lib/components/MetricChart.svelte';
	import ChartLegend from './ChartLegend.svelte';
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatMs, formatPercent } from '#lib/utils/format.js';
	import type { MonitorChart, YScaleMode } from '#lib/utils/system-detail.js';

	interface Props {
		node: BeszelNode;
		chart: MonitorChart;
		loading: boolean;
		error: string | null;
		onRetry: () => void;
		yScale: YScaleMode;
	}

	let { node, chart, loading, error, onRetry, yScale }: Props = $props();
</script>

<SystemSection id="monitors" title={t('monitors.title')}>
	{#if error && chart.timestamps.length === 0}
		<div
			class="flex items-center justify-between rounded-md border border-line-subtle bg-surface-secondary/25 px-3.5 py-2.5 text-xs"
		>
			<span class="text-ink-muted">{error}</span>
			<button
				type="button"
				onclick={onRetry}
				class="inline-flex items-center gap-1.5 rounded border border-line px-2 py-0.5 text-xs text-ink-secondary hover:bg-surface-hover hover:text-ink"
			>
				<Reload class="size-3" />
				{t('common.retry')}
			</button>
		</div>
	{:else if loading && chart.timestamps.length === 0}
		<div class="rounded-md border border-line-subtle bg-surface-secondary/25 p-3">
			<SkeletonBox width="100%" height="220px" radius="4px" />
		</div>
	{:else if chart.timestamps.length > 0 && chart.series.length > 0}
		<div class="rounded-md border border-line-subtle bg-surface-secondary/25 px-3 pt-3 pb-2.5">
			<MetricChart
				timestamps={chart.timestamps}
				series={chart.series}
				format="ms"
				height={240}
				{yScale}
			/>
			<ChartLegend series={chart.series}>
				<span class="font-num tabular-nums">
					{t('common.samples', { count: chart.timestamps.length })}
				</span>
			</ChartLegend>
		</div>
	{/if}

	<div class="overflow-hidden rounded-md border border-line-subtle">
		<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
			<table class="w-full border-collapse text-xs">
				<thead>
					<tr class="border-b border-line-subtle text-[11px] text-ink-muted">
						<th class="px-3.5 py-2 text-left font-medium whitespace-nowrap">
							{t('common.target')}
						</th>
						<th class="px-2.5 py-2 text-left font-medium whitespace-nowrap">
							{t('common.protocol')}
						</th>
						<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
							{t('common.latency')}
						</th>
						<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
							{t('common.oneHourAvg')}
						</th>
						<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
							{t('common.oneHourMinMax')}
						</th>
						<th class="px-3.5 py-2 text-right font-medium whitespace-nowrap">
							{t('common.oneHourLoss')}
						</th>
					</tr>
				</thead>
				<tbody class="divide-y divide-line-subtle">
					{#each node.monitors as mon (mon.id)}
						<tr class="hover:bg-surface-secondary">
							<td class="px-3.5 py-2 font-medium whitespace-nowrap text-ink">
								<a
									href={`/monitors/${encodeURIComponent(mon.target || mon.id)}`}
									class="whitespace-nowrap hover:underline"
								>
									{mon.target || mon.id}
								</a>
							</td>
							<td
								class="px-2.5 py-2 font-mono text-[11px] whitespace-nowrap text-ink-muted uppercase"
							>
								{mon.protocol ?? '—'}{#if mon.port}:{mon.port}{/if}
							</td>
							<td class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink tabular-nums">
								{formatMs(mon.responseMs)}
							</td>
							<td
								class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
							>
								{formatMs(mon.averageResponseMs1h)}
							</td>
							<td
								class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
							>
								{formatMs(mon.minimumResponseMs1h)} / {formatMs(mon.maximumResponseMs1h)}
							</td>
							<td class="px-3.5 py-2 text-right font-num whitespace-nowrap tabular-nums">
								<span
									class="inline-flex rounded-sm px-1.5 py-0.5 {mon.packetLossPercent1h &&
									mon.packetLossPercent1h > 0
										? 'bg-status-warn-bg text-status-warn'
										: 'text-ink-secondary'}"
								>
									{formatPercent(mon.packetLossPercent1h)}
								</span>
							</td>
						</tr>
					{/each}
				</tbody>
			</table>
		</div>
	</div>
</SystemSection>
