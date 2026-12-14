<script lang="ts">
	import SidePeekButton from '#lib/components/SidePeekButton.svelte';
	import Table from '#lib/ui/table/Table.svelte';
	import TableBody from '#lib/ui/table/TableBody.svelte';
	import TableCell from '#lib/ui/table/TableCell.svelte';
	import TableHead from '#lib/ui/table/TableHead.svelte';
	import TableHeader from '#lib/ui/table/TableHeader.svelte';
	import TableRow from '#lib/ui/table/TableRow.svelte';
	import { systemHref, t } from '#lib';
	import { formatMs, formatPercent } from '#lib/utils/format.js';
	import type { MonitorRow } from '#lib/utils/home-data.js';

	interface Props {
		rows: MonitorRow[];
	}

	let { rows }: Props = $props();
</script>

<Table bordered={false}>
	<TableHeader>
		<TableHead>{t('common.target')}</TableHead>
		<TableHead>{t('common.server')}</TableHead>
		<TableHead>{t('common.protocol')}</TableHead>
		<TableHead align="right">{t('common.latency')}</TableHead>
		<TableHead align="right">{t('common.oneHourAvg')}</TableHead>
		<TableHead align="right">{t('common.oneHourLoss')}</TableHead>
	</TableHeader>
	<TableBody>
		{#each rows as row (`${row.nodeId}-${row.monitor.id}`)}
			<TableRow>
				<TableCell class="font-medium text-ink">
					<a
						href={`/monitors/${encodeURIComponent(row.monitor.target || row.monitor.id)}`}
						class="whitespace-nowrap hover:underline"
					>
						{row.monitor.target || row.monitor.id}
					</a>
				</TableCell>
				<TableCell class="text-ink-secondary">
					<div class="relative flex items-center">
						<a
							href={systemHref(row.nodeId)}
							class="flex-1 whitespace-nowrap hover:text-ink hover:underline"
						>
							{row.nodeName}
						</a>
						<SidePeekButton systemId={row.nodeId} />
					</div>
				</TableCell>
				<TableCell class="font-mono text-[11px] text-ink-muted uppercase">
					{row.monitor.protocol ?? '-'}{#if row.monitor.port}:{row.monitor.port}{/if}
				</TableCell>
				<TableCell align="right" numeric class="text-ink">
					{formatMs(row.monitor.responseMs)}
				</TableCell>
				<TableCell align="right" numeric class="text-ink-secondary">
					{formatMs(row.monitor.averageResponseMs1h)}
				</TableCell>
				<TableCell align="right" numeric>
					<span
						class="inline-flex rounded-sm px-1.5 py-0.5 {row.monitor.packetLossPercent1h &&
						row.monitor.packetLossPercent1h > 0
							? 'bg-status-warn-bg text-status-warn'
							: 'text-ink-secondary'}"
					>
						{formatPercent(row.monitor.packetLossPercent1h)}
					</span>
				</TableCell>
			</TableRow>
		{/each}
	</TableBody>
</Table>
