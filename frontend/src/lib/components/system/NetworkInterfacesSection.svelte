<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatBytes, formatCount, formatRate } from '#lib/utils/format.js';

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
		let errorsSent = 0;
		let errorsReceived = 0;
		let discardsSent = 0;
		let discardsReceived = 0;
		let hasTxRate = false;
		let hasRxRate = false;
		let hasTxTotal = false;
		let hasRxTotal = false;
		let hasErrorsSent = false;
		let hasErrorsReceived = false;
		let hasDiscardsSent = false;
		let hasDiscardsReceived = false;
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
			if (iface.errorsSent !== null && iface.errorsSent !== undefined) {
				errorsSent += iface.errorsSent;
				hasErrorsSent = true;
			}
			if (iface.errorsReceived !== null && iface.errorsReceived !== undefined) {
				errorsReceived += iface.errorsReceived;
				hasErrorsReceived = true;
			}
			if (iface.discardsSent !== null && iface.discardsSent !== undefined) {
				discardsSent += iface.discardsSent;
				hasDiscardsSent = true;
			}
			if (iface.discardsReceived !== null && iface.discardsReceived !== undefined) {
				discardsReceived += iface.discardsReceived;
				hasDiscardsReceived = true;
			}
		}
		return {
			txRate: hasTxRate ? txRate : null,
			rxRate: hasRxRate ? rxRate : null,
			txBytes: hasTxTotal ? txBytes : null,
			rxBytes: hasRxTotal ? rxBytes : null,
			errorsSent: hasErrorsSent ? errorsSent : null,
			errorsReceived: hasErrorsReceived ? errorsReceived : null,
			discardsSent: hasDiscardsSent ? discardsSent : null,
			discardsReceived: hasDiscardsReceived ? discardsReceived : null
		};
	});

	const hasEvents = $derived(
		interfaces.some(
			([, iface]) =>
				(iface.errorsSent !== null && iface.errorsSent !== undefined) ||
				(iface.errorsReceived !== null && iface.errorsReceived !== undefined) ||
				(iface.discardsSent !== null && iface.discardsSent !== undefined) ||
				(iface.discardsReceived !== null && iface.discardsReceived !== undefined)
		)
	);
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
							{#if hasEvents}
								<th scope="col" class="is-right" title={t('system.networkEventsTooltip')}>
									{t('system.errors')} ↑ / ↓
								</th>
								<th scope="col" class="is-right" title={t('system.networkEventsTooltip')}>
									{t('system.discards')} ↑ / ↓
								</th>
							{/if}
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
								{#if hasEvents}
									<td class="is-right font-num">
										{formatCount(iface.errorsSent ?? 0)} / {formatCount(iface.errorsReceived ?? 0)}
									</td>
									<td class="is-right font-num">
										{formatCount(iface.discardsSent ?? 0)} / {formatCount(
											iface.discardsReceived ?? 0
										)}
									</td>
								{/if}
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
								{#if hasEvents}
									<td class="is-right font-num">
										{formatCount(totals.errorsSent)} / {formatCount(totals.errorsReceived)}
									</td>
									<td class="is-right font-num">
										{formatCount(totals.discardsSent)} / {formatCount(totals.discardsReceived)}
									</td>
								{/if}
							</tr>
						</tfoot>
					{/if}
				</table>
			</div>
		</div>
	</SystemSection>
{/if}
