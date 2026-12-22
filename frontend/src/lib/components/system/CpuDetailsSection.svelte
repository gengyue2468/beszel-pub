<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatPercent, usageBadgeClass } from '#lib/utils/format.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	interface BreakdownItem {
		label: string;
		val: number | null;
		color: string;
		neutral?: boolean;
	}

	const breakdownItems = $derived.by<BreakdownItem[]>(() => {
		const b = node?.cpuBreakdown;
		if (!b) return [];
		return [
			{ label: t('system.user'), val: b.userPercent, color: '#529cca' },
			{ label: t('system.kernelTime'), val: b.systemPercent, color: '#4dab9a' },
			{ label: t('system.iowait'), val: b.iowaitPercent, color: '#ffa344' },
			{ label: t('system.steal'), val: b.stealPercent, color: '#ff7369' },
			{ label: t('system.nice'), val: b.nicePercent, color: '#9a6dd7' },
			{ label: t('system.irq'), val: b.irqPercent, color: '#e255a1' },
			{ label: t('system.softirq'), val: b.softirqPercent, color: '#cb912f' },
			{
				label: t('system.idle'),
				val: b.idlePercent,
				color: 'var(--color-line)',
				neutral: true
			}
		];
	});

	const breakdownTotal = $derived(
		breakdownItems.reduce((sum, item) => sum + Math.max(0, item.val ?? 0), 0)
	);

	function coreBarColor(pct: number | null): string {
		if (pct === null) return 'var(--color-line-subtle)';
		if (pct >= 85) return '#ff7369';
		if (pct >= 65) return '#ffa344';
		return '#529cca';
	}
</script>

{#if node && (node.cpuBreakdown || (node.cpuCorePercents && node.cpuCorePercents.length > 0))}
	<SystemSection title={t('system.cpuDetailsTitle')} ariaLabel={t('system.cpuDetails')}>
		<div class="grid grid-cols-1 gap-3 md:grid-cols-2">
			{#if node.cpuBreakdown}
				<div class="rounded-md border border-line-subtle bg-surface-secondary/35 p-3.5">
					<h3 class="mb-2.5 text-xs font-medium text-ink">
						{t('system.timeBreakdown')}
					</h3>
					{#if breakdownTotal > 0}
						<div
							class="mb-3 flex h-2.5 w-full overflow-hidden rounded-xs bg-surface-hover"
							role="img"
							aria-label={t('system.timeBreakdown')}
						>
							{#each breakdownItems as item (item.label)}
								{@const widthPct = ((Math.max(0, item.val ?? 0) / breakdownTotal) * 100).toFixed(2)}
								{#if !item.neutral && (item.val ?? 0) > 0}
									<Tooltip text="{item.label}: {formatPercent(item.val)}" side="top">
										{#snippet trigger({ props })}
											<div
												{...props}
												class="h-full transition-[width] duration-300"
												style="width: {widthPct}%; background-color: {item.color};"
											></div>
										{/snippet}
									</Tooltip>
								{/if}
							{/each}
						</div>
					{/if}
					<div class="grid grid-cols-2 gap-2 sm:grid-cols-4">
						{#each breakdownItems as item (item.label)}
							<div
								class="flex items-center justify-between gap-1.5 rounded bg-surface px-2 py-1 text-xs"
							>
								<span class="inline-flex min-w-0 items-center gap-1.5 text-[11px] text-ink-muted">
									{#if !item.neutral}
										<span
											class="inline-block h-2 w-0.5 shrink-0 rounded-full"
											style="background-color: {item.color};"
										></span>
									{/if}
									<span class="truncate">{item.label}</span>
								</span>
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
					<div class="grid grid-cols-4 gap-2 sm:grid-cols-8">
						{#each node.cpuCorePercents as pct, idx (idx)}
							{@const clamped = Math.max(0, Math.min(100, pct ?? 0))}
							<Tooltip text="C{idx}: {formatPercent(pct)}" side="top">
								{#snippet trigger({ props })}
									<div
										{...props}
										class="flex flex-col items-center gap-1 rounded bg-surface px-1.5 py-1.5 text-xs"
									>
										<div
											class="flex h-12 w-full items-end overflow-hidden rounded-xs bg-surface-hover"
										>
											<div
												class="w-full rounded-xs transition-[height,background-color] duration-300"
												style="height: {clamped}%; background-color: {coreBarColor(pct)};"
											></div>
										</div>
										<span class="font-num text-[10px] leading-none text-ink-muted">C{idx}</span>
										<span
											class="font-num text-[10px] leading-none font-medium text-ink tabular-nums"
										>
											{pct !== null ? `${Math.round(pct)}%` : '—'}
										</span>
									</div>
								{/snippet}
							</Tooltip>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	</SystemSection>
{/if}
