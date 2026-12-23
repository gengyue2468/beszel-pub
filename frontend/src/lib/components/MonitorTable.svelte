<script lang="ts">
	import { ArrowDown, ArrowUp, CaretSort } from 'svelte-radix';
	import SidePeekButton from '#lib/components/SidePeekButton.svelte';
	import Table from '#lib/ui/table/Table.svelte';
	import TableBody from '#lib/ui/table/TableBody.svelte';
	import TableCell from '#lib/ui/table/TableCell.svelte';
	import TableHead from '#lib/ui/table/TableHead.svelte';
	import TableHeader from '#lib/ui/table/TableHeader.svelte';
	import TableRow from '#lib/ui/table/TableRow.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import { systemHref, t } from '#lib';
	import { formatMs, formatPercent } from '#lib/utils/format.js';
	import type { MonitorRow } from '#lib/utils/home-data.js';

	type MonitorSortField = 'target' | 'server' | 'protocol' | 'latency' | 'avg' | 'minmax' | 'loss';

	interface Props {
		rows: MonitorRow[];
	}

	let { rows }: Props = $props();

	let sortField = $state<MonitorSortField>('target');
	let sortDir = $state<'asc' | 'desc'>('asc');

	function toggleSort(field: MonitorSortField, defaultDir: 'asc' | 'desc' = 'asc') {
		if (sortField === field) {
			sortDir = sortDir === 'asc' ? 'desc' : 'asc';
		} else {
			sortField = field;
			sortDir = defaultDir;
		}
	}

	function compareNullableNum(a: number | null, b: number | null, dir: 'asc' | 'desc'): number {
		if (a === null && b === null) return 0;
		if (a === null) return 1;
		if (b === null) return -1;
		return dir === 'asc' ? a - b : b - a;
	}

	const sortedRows = $derived.by<MonitorRow[]>(() => {
		const copy = [...rows];
		const mult = sortDir === 'asc' ? 1 : -1;
		copy.sort((a, b) => {
			switch (sortField) {
				case 'target': {
					const ta = a.monitor.target || a.monitor.id;
					const tb = b.monitor.target || b.monitor.id;
					return mult * ta.localeCompare(tb, undefined, { numeric: true });
				}
				case 'server':
					return mult * a.nodeName.localeCompare(b.nodeName, undefined, { numeric: true });
				case 'protocol': {
					const pa = `${a.monitor.protocol ?? ''}:${a.monitor.port ?? ''}`;
					const pb = `${b.monitor.protocol ?? ''}:${b.monitor.port ?? ''}`;
					return mult * pa.localeCompare(pb, undefined, { numeric: true });
				}
				case 'latency':
					return compareNullableNum(a.monitor.responseMs, b.monitor.responseMs, sortDir);
				case 'avg':
					return compareNullableNum(
						a.monitor.averageResponseMs1h,
						b.monitor.averageResponseMs1h,
						sortDir
					);
				case 'minmax':
					return compareNullableNum(
						a.monitor.maximumResponseMs1h,
						b.monitor.maximumResponseMs1h,
						sortDir
					);
				case 'loss':
					return compareNullableNum(
						a.monitor.packetLossPercent1h,
						b.monitor.packetLossPercent1h,
						sortDir
					);
			}
		});
		return copy;
	});
</script>

{#snippet sortHead(
	field: MonitorSortField,
	label: string,
	align: 'left' | 'right' = 'left',
	defaultDir: 'asc' | 'desc' = 'asc'
)}
	<TableHead {align} class="group/mth">
		<Tooltip text={t('common.sortBy')} side="top">
			{#snippet trigger({ props })}
				<button
					{...props}
					type="button"
					onclick={() => toggleSort(field, defaultDir)}
					class="inline-flex items-center gap-1 rounded transition-colors hover:text-ink {sortField ===
					field
						? 'text-ink'
						: 'text-ink-muted'}"
				>
					<span>{label}</span>
					{#if sortField === field}
						{#if sortDir === 'asc'}
							<ArrowUp class="size-3" />
						{:else}
							<ArrowDown class="size-3" />
						{/if}
					{:else}
						<CaretSort class="size-3 opacity-0 transition-opacity group-hover/mth:opacity-60" />
					{/if}
				</button>
			{/snippet}
		</Tooltip>
	</TableHead>
{/snippet}

<Table bordered={false}>
	<TableHeader>
		{@render sortHead('target', t('common.target'))}
		{@render sortHead('server', t('common.server'))}
		{@render sortHead('protocol', t('common.protocol'))}
		{@render sortHead('latency', t('common.latency'), 'right', 'desc')}
		{@render sortHead('avg', t('common.oneHourAvg'), 'right', 'desc')}
		{@render sortHead('minmax', t('common.oneHourMinMax'), 'right', 'desc')}
		{@render sortHead('loss', t('common.oneHourLoss'), 'right', 'desc')}
	</TableHeader>
	<TableBody>
		{#each sortedRows as row (`${row.nodeId}-${row.monitor.id}`)}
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
					<Tooltip
						text={row.monitor.intervalSeconds
							? t('monitors.intervalTooltip', { seconds: row.monitor.intervalSeconds })
							: ''}
						side="top"
					>
						{#snippet trigger({ props })}
							<span {...props}>
								{row.monitor.protocol ?? '-'}{#if row.monitor.port}:{row.monitor.port}{/if}
							</span>
						{/snippet}
					</Tooltip>
				</TableCell>
				<TableCell align="right" numeric class="text-ink">
					{formatMs(row.monitor.responseMs)}
				</TableCell>
				<TableCell align="right" numeric class="text-ink-secondary">
					{formatMs(row.monitor.averageResponseMs1h)}
				</TableCell>
				<TableCell align="right" numeric class="text-ink-secondary">
					{formatMs(row.monitor.minimumResponseMs1h)} / {formatMs(row.monitor.maximumResponseMs1h)}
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
