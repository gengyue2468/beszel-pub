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
	<SystemSection title={t('system.networkInterfaces')} icon="network">
		<div class="card card--flush">
			<div class="table-wrap">
				<table class="data-table">
					<thead>
						<tr>
							<th scope="col">{t('common.interface')}</th>
							<th scope="col" class="is-right">{t('system.txRate')}</th>
							<th scope="col" class="is-right">{t('system.rxRate')}</th>
							<th scope="col" class="is-right">{t('system.txTotal')}</th>
							<th scope="col" class="is-right">{t('system.rxTotal')}</th>
						</tr>
					</thead>
					<tbody>
						{#each interfaces as [ifName, iface] (ifName)}
							<tr>
								<td class="font-mono">{ifName}</td>
								<td class="is-right font-num">{formatRate(iface.txBytesPerSecond)}</td>
								<td class="is-right font-num">{formatRate(iface.rxBytesPerSecond)}</td>
								<td class="is-right font-num">{formatBytes(iface.txBytesTotal)}</td>
								<td class="is-right font-num">{formatBytes(iface.rxBytesTotal)}</td>
							</tr>
						{/each}
					</tbody>
					{#if interfaces.length > 1}
						<tfoot>
							<tr>
								<td>{t('common.total')}</td>
								<td class="is-right font-num">{formatRate(totals.txRate)}</td>
								<td class="is-right font-num">{formatRate(totals.rxRate)}</td>
								<td class="is-right font-num">{formatBytes(totals.txBytes)}</td>
								<td class="is-right font-num">{formatBytes(totals.rxBytes)}</td>
							</tr>
						</tfoot>
					{/if}
				</table>
			</div>
		</div>
	</SystemSection>
{/if}
