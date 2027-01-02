<script lang="ts">
	import ServerName from '#lib/components/ServerName.svelte';
	import ServerSortHead from '#lib/components/ServerSortHead.svelte';
	import ServerTags from '#lib/components/ServerTags.svelte';
	import { appState, extractOsFamily, sortNodes, systemHref, t, type BeszelNode } from '#lib';
	import {
		formatBytes,
		formatLoad,
		formatLoadTooltip,
		formatPercent,
		formatRate,
		formatUptime,
		statusTone,
		statusLabel,
		usageTone
	} from '#lib/utils/format.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		nodes: BeszelNode[];
		selectedTags?: string[];
		onTagClick?: (tag: string) => void;
	}

	let { nodes, selectedTags = [], onTagClick }: Props = $props();

	const sortedNodes = $derived(
		sortNodes(nodes, appState.state.tableSortField, appState.state.tableSortDir)
	);

	function nodeTitle(node: BeszelNode): string {
		return node.name?.trim() || node.id;
	}

	function capacityTitle(used: number | null, total: number | null): string {
		if (used === null && total === null) return '';
		return `${formatBytes(used)} / ${formatBytes(total)}`;
	}

	function networkTotalTitle(node: BeszelNode): string {
		const ifaces = Object.values(node.network?.interfaces ?? {});
		if (ifaces.length === 0) return '';
		let tx = 0;
		let rx = 0;
		let hasAny = false;
		for (const iface of ifaces) {
			if (iface.txBytesTotal !== null) {
				tx += iface.txBytesTotal;
				hasAny = true;
			}
			if (iface.rxBytesTotal !== null) {
				rx += iface.rxBytesTotal;
				hasAny = true;
			}
		}
		if (!hasAny) return '';
		return `${t('common.total')}: ↑ ${formatBytes(tx)} / ↓ ${formatBytes(rx)}`;
	}
</script>

<div class="table-scroll">
	<table class="data-table">
		<thead>
			<tr>
				<ServerSortHead field="name" label={t('common.server')} />
				<th scope="col">{t('common.tags')}</th>
				<th scope="col">OS</th>
				<ServerSortHead field="status" label={t('sort.status')} />
				<ServerSortHead field="cpu" label={t('sort.cpu')} align="right" />
				<ServerSortHead field="memory" label={t('sort.memory')} align="right" />
				<ServerSortHead field="disk" label={t('sort.disk')} align="right" />
				<ServerSortHead field="network" label={t('sort.network')} align="right" />
				<ServerSortHead field="load" label={t('sort.load')} align="right" />
				<ServerSortHead field="uptime" label={t('sort.uptime')} align="right" />
			</tr>
		</thead>
		<tbody>
			{#each sortedNodes as node (node.id)}
				{@const lastSeen = node.lastSeenAt ?? node.updatedAt}
				<tr>
					<td>
						<a href={systemHref(node.id)} title={nodeTitle(node)}>
							<ServerName name={nodeTitle(node)} />
						</a>
					</td>
					<td>
						{#if node.tags?.some((tag) => tag.trim())}
							<ServerTags tags={node.tags} max={3} selected={selectedTags} {onTagClick} />
						{:else}
							<span class="muted">—</span>
						{/if}
					</td>
					<td class="muted">{extractOsFamily(node.os)}</td>
					<td class="tone-{statusTone(node.status)}">{statusLabel(node.status)}</td>
					<td class="num tone-{usageTone(node.cpuPercent)}">
						{formatPercent(node.cpuPercent)}
					</td>
					<td
						class="num tone-{usageTone(node.memoryPercent)}"
						title={capacityTitle(node.memoryUsedBytes, node.memoryTotalBytes)}
					>
						{formatPercent(node.memoryPercent)}
					</td>
					<td
						class="num tone-{usageTone(node.diskPercent)}"
						title={capacityTitle(node.diskUsedBytes, node.diskTotalBytes)}
					>
						{formatPercent(node.diskPercent)}
					</td>
					<td class="num" title={networkTotalTitle(node)}>
						{#if (node.network?.txBytesPerSecond !== null && node.network?.txBytesPerSecond !== undefined) || (node.network?.rxBytesPerSecond !== null && node.network?.rxBytesPerSecond !== undefined)}
							↑ {formatRate(node.network?.txBytesPerSecond)} / ↓ {formatRate(
								node.network?.rxBytesPerSecond
							)}
						{:else}
							<span class="muted">—</span>
						{/if}
					</td>
					<td class="num" title={formatLoadTooltip(node.loadAverage) || undefined}>
						{formatLoad(node.loadAverage)}
					</td>
					<td class="num">
						{#if node.status !== 'up' && lastSeen}
							<span class="muted" title={t('system.lastSeen')}>
								{formatLastSeen(lastSeen, { seconds: false, suffix: false })}
							</span>
						{:else}
							{formatUptime(node.uptimeSeconds)}
						{/if}
					</td>
				</tr>
			{/each}
		</tbody>
	</table>
</div>
