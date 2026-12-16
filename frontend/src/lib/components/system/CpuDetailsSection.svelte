<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatPercent, usageBadgeClass } from '#lib/utils/format.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();
</script>

{#if node && (node.cpuBreakdown || (node.cpuCorePercents && node.cpuCorePercents.length > 0))}
	<SystemSection title={t('system.cpuDetailsTitle')} ariaLabel={t('system.cpuDetails')}>
		<div class="grid grid-cols-1 gap-3 md:grid-cols-2">
			{#if node.cpuBreakdown}
				{@const b = node.cpuBreakdown}
				<div class="rounded-md border border-line-subtle bg-surface-secondary/35 p-3.5">
					<h3 class="mb-2.5 text-xs font-medium text-ink">
						{t('system.timeBreakdown')}
					</h3>
					<div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
						{#each [{ label: t('system.user'), val: b.userPercent }, { label: t('system.kernelTime'), val: b.systemPercent }, { label: t('system.iowait'), val: b.iowaitPercent }, { label: t('system.steal'), val: b.stealPercent }, { label: t('system.nice'), val: b.nicePercent }, { label: t('system.irq'), val: b.irqPercent }, { label: t('system.softirq'), val: b.softirqPercent }, { label: t('system.idle'), val: b.idlePercent, neutral: true }] as item (item.label)}
							<div
								class="flex items-center justify-between gap-1.5 rounded bg-surface px-2 py-1 text-xs"
							>
								<span class="truncate text-[11px] text-ink-muted">{item.label}</span>
								<span
									class="shrink-0 rounded-sm px-1 font-num text-[11px] font-medium tabular-nums {item.neutral
										? 'bg-surface-hover text-ink'
										: usageBadgeClass(item.val)}"
								>
									{formatPercent(item.val)}
								</span>
							</div>
						{/each}
					</div>
				</div>
			{/if}

			{#if node.cpuCorePercents && node.cpuCorePercents.length > 0}
				<div class="rounded-md border border-line-subtle bg-surface-secondary/35 p-3.5">
					<h3 class="mb-2.5 text-xs font-medium text-ink">
						{t('system.perCore', { count: node.cpuCorePercents.length })}
					</h3>
					<div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
						{#each node.cpuCorePercents as pct, idx (idx)}
							<div class="flex items-center justify-between rounded bg-surface px-2 py-1 text-xs">
								<span class="font-num text-[11px] text-ink-muted">C{idx}</span>
								<span
									class="rounded-sm px-1 font-num text-[11px] font-medium tabular-nums {usageBadgeClass(
										pct
									)}"
								>
									{formatPercent(pct)}
								</span>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	</SystemSection>
{/if}
