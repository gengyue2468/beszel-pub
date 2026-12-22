<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatBytes, formatRate } from '#lib/utils/format.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const interfaces = $derived(
		node ? Object.entries(node.network.interfaces).sort(([a], [b]) => a.localeCompare(b)) : []
	);

	const totals = $derived.by(() => {
		let txRate = 0;
		let rxRate = 0;
		let txBytes = 0;
		let rxBytes = 0;
		let hasTxRate = false;
		let hasRxRate = false;
		let hasTxTotal = false;
		let hasRxTotal = false;
		for (const [, iface] of interfaces) {
			if (iface.txBytesPerSecond !== null) {
				txRate += iface.txBytesPerSecond;
				hasTxRate = true;
			}
			if (iface.rxBytesPerSecond !== null) {
				rxRate += iface.rxBytesPerSecond;
				hasRxRate = true;
			}
			if (iface.txBytesTotal !== null) {
				txBytes += iface.txBytesTotal;
				hasTxTotal = true;
			}
			if (iface.rxBytesTotal !== null) {
				rxBytes += iface.rxBytesTotal;
				hasRxTotal = true;
			}
		}
		return {
			txRate: hasTxRate ? txRate : null,
			rxRate: hasRxRate ? rxRate : null,
			txBytes: hasTxTotal ? txBytes : null,
			rxBytes: hasRxTotal ? rxBytes : null
		};
	});
</script>

{#if interfaces.length > 0}
	<SystemSection title={t('system.networkInterfaces')}>
		<div class="overflow-hidden rounded-md border border-line-subtle">
			<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
				<table class="w-full border-collapse text-xs">
					<thead>
						<tr class="border-b border-line-subtle text-[11px] text-ink-muted">
							<th class="px-3.5 py-2 text-left font-medium whitespace-nowrap">
								{t('common.interface')}
							</th>
							<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
								{t('system.txRate')}
							</th>
							<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
								{t('system.rxRate')}
							</th>
							<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
								{t('system.txTotal')}
							</th>
							<th class="px-3.5 py-2 text-right font-medium whitespace-nowrap">
								{t('system.rxTotal')}
							</th>
						</tr>
					</thead>
					<tbody class="divide-y divide-line-subtle">
						{#each interfaces as [ifName, iface] (ifName)}
							<tr class="hover:bg-surface-secondary">
								<td class="px-3.5 py-1.5 font-mono text-[11px] whitespace-nowrap text-ink">
									{ifName}
								</td>
								<td
									class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{formatRate(iface.txBytesPerSecond)}
								</td>
								<td
									class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{formatRate(iface.rxBytesPerSecond)}
								</td>
								<td
									class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{formatBytes(iface.txBytesTotal)}
								</td>
								<td
									class="px-3.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
								>
									{formatBytes(iface.rxBytesTotal)}
								</td>
							</tr>
						{/each}
					</tbody>
					{#if interfaces.length > 1}
						<tfoot>
							<tr class="border-t border-line-subtle bg-surface-secondary/50 font-medium text-ink">
								<td class="px-3.5 py-1.5 text-[11px] whitespace-nowrap text-ink-muted uppercase">
									{t('common.total')}
								</td>
								<td class="px-2.5 py-1.5 text-right font-num whitespace-nowrap tabular-nums">
									{formatRate(totals.txRate)}
								</td>
								<td class="px-2.5 py-1.5 text-right font-num whitespace-nowrap tabular-nums">
									{formatRate(totals.rxRate)}
								</td>
								<td class="px-2.5 py-1.5 text-right font-num whitespace-nowrap tabular-nums">
									{formatBytes(totals.txBytes)}
								</td>
								<td class="px-3.5 py-1.5 text-right font-num whitespace-nowrap tabular-nums">
									{formatBytes(totals.rxBytes)}
								</td>
							</tr>
						</tfoot>
					{/if}
				</table>
			</div>
		</div>
	</SystemSection>
{/if}
