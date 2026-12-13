<script lang="ts">
	import SidePeekButton from '#lib/components/SidePeekButton.svelte';
	import { systemHref, t } from '#lib';
	import { formatMs, formatPercent } from '#lib/utils/format.js';
	import type { MonitorRow } from '#lib/utils/home-data.js';

	interface Props {
		rows: MonitorRow[];
	}

	let { rows }: Props = $props();
</script>

<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
	<table class="w-full border-collapse text-xs">
		<thead>
			<tr class="border-b border-line-subtle text-[11px] text-ink-muted">
				<th class="px-3.5 py-2 text-left font-medium whitespace-nowrap">{t('common.target')}</th>
				<th class="px-2.5 py-2 text-left font-medium whitespace-nowrap">{t('common.server')}</th>
				<th class="px-2.5 py-2 text-left font-medium whitespace-nowrap">
					{t('common.protocol')}
				</th>
				<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
					{t('common.latency')}
				</th>
				<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
					{t('common.oneHourAvg')}
				</th>
				<th class="px-3.5 py-2 text-right font-medium whitespace-nowrap">
					{t('common.oneHourLoss')}
				</th>
			</tr>
		</thead>
		<tbody class="divide-y divide-line-subtle">
			{#each rows as row (`${row.nodeId}-${row.monitor.id}`)}
				<tr class="group/row transition-colors hover:bg-surface-secondary">
					<td class="px-3.5 py-2 font-medium whitespace-nowrap text-ink">
						<a
							href={`/monitors/${encodeURIComponent(row.monitor.target || row.monitor.id)}`}
							class="whitespace-nowrap hover:underline"
						>
							{row.monitor.target || row.monitor.id}
						</a>
					</td>
					<td class="px-2.5 py-2 whitespace-nowrap text-ink-secondary">
						<div class="relative flex items-center">
							<a
								href={systemHref(row.nodeId)}
								class="flex-1 whitespace-nowrap hover:text-ink hover:underline"
							>
								{row.nodeName}
							</a>
							<SidePeekButton systemId={row.nodeId} />
						</div>
					</td>
					<td class="px-2.5 py-2 font-mono text-[11px] whitespace-nowrap text-ink-muted uppercase">
						{row.monitor.protocol ?? '-'}{#if row.monitor.port}:{row.monitor.port}{/if}
					</td>
					<td class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink tabular-nums">
						{formatMs(row.monitor.responseMs)}
					</td>
					<td
						class="px-2.5 py-2 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
					>
						{formatMs(row.monitor.averageResponseMs1h)}
					</td>
					<td class="px-3.5 py-2 text-right font-num whitespace-nowrap tabular-nums">
						<span
							class="inline-flex rounded-sm px-1.5 py-0.5 {row.monitor.packetLossPercent1h &&
							row.monitor.packetLossPercent1h > 0
								? 'bg-status-warn-bg text-status-warn'
								: 'text-ink-secondary'}"
						>
							{formatPercent(row.monitor.packetLossPercent1h)}
						</span>
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>
