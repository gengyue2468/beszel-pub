<script lang="ts">
	import TableSortHead from '#lib/components/TableSortHead.svelte';
	import ServerName from '#lib/components/ServerName.svelte';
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
	<TableSortHead
		{label}
		{align}
		direction={sortField === field ? (sortDir === 'asc' ? 'ascending' : 'descending') : 'none'}
		onclick={() => toggleSort(field, defaultDir)}
	/>
{/snippet}

<div class="table-wrap">
	<table class="data-table">
		<thead>
			<tr>
				{@render sortHead('target', t('common.target'))}
				{@render sortHead('server', t('common.server'))}
				{@render sortHead('protocol', t('common.protocol'))}
				{@render sortHead('latency', t('common.latency'), 'right', 'desc')}
				{@render sortHead('avg', t('common.oneHourAvg'), 'right', 'desc')}
				{@render sortHead('minmax', t('common.oneHourMinMax'), 'right', 'desc')}
				{@render sortHead('loss', t('common.oneHourLoss'), 'right', 'desc')}
			</tr>
		</thead>
		<tbody>
			{#if sortedRows.length === 0}
				<tr>
					<td colspan="7" class="is-right u-muted">{t('monitors.noMonitors')}</td>
				</tr>
			{:else}
				{#each sortedRows as row (`${row.nodeId}-${row.monitor.id}`)}
					<tr>
						<td>
							<a
								href={`/monitors/${encodeURIComponent(row.monitor.target || row.monitor.id)}`}
								class="link-strong"
							>
								{row.monitor.target || row.monitor.id}
							</a>
						</td>
						<td>
							<a href={systemHref(row.nodeId)} class="link-subtle">
								<ServerName name={row.nodeName} />
							</a>
						</td>
						<td
							class="mono-muted"
							title={row.monitor.intervalSeconds
								? t('monitors.intervalTooltip', { seconds: row.monitor.intervalSeconds })
								: undefined}
						>
							{row.monitor.protocol ?? '-'}{#if row.monitor.port}:{row.monitor.port}{/if}
						</td>
						<td class="is-right font-num">{formatMs(row.monitor.responseMs)}</td>
						<td class="is-right font-num">{formatMs(row.monitor.averageResponseMs1h)}</td>
						<td class="is-right font-num">
							{formatMs(row.monitor.minimumResponseMs1h)} / {formatMs(
								row.monitor.maximumResponseMs1h
							)}
						</td>
						<td class="is-right">
							{#if row.monitor.packetLossPercent1h && row.monitor.packetLossPercent1h > 0}
								<span class="p-badge tone-warn font-num">
									{formatPercent(row.monitor.packetLossPercent1h)}
								</span>
							{:else}
								<span class="font-num">{formatPercent(row.monitor.packetLossPercent1h)}</span>
							{/if}
						</td>
					</tr>
				{/each}
			{/if}
		</tbody>
	</table>
</div>
