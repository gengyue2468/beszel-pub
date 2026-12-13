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
				</table>
			</div>
		</div>
	</SystemSection>
{/if}
