<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { chartColors } from '#lib/components/charts/chart-colors.js';
	import { t, type BeszelNode } from '#lib';
	import { formatPercent, usageTone } from '#lib/utils/format.js';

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
			{ label: t('system.user'), val: b.userPercent, color: chartColors.slate },
			{ label: t('system.kernelTime'), val: b.systemPercent, color: chartColors.sage },
			{ label: t('system.iowait'), val: b.iowaitPercent, color: chartColors.ochre },
			{ label: t('system.steal'), val: b.stealPercent, color: chartColors.brick },
			{ label: t('system.nice'), val: b.nicePercent, color: chartColors.plum },
			{ label: t('system.irq'), val: b.irqPercent, color: chartColors.rust },
			{ label: t('system.softirq'), val: b.softirqPercent, color: chartColors.olive },
			{ label: t('system.idle'), val: b.idlePercent, color: 'var(--muted)', neutral: true }
		];
	});
</script>

{#if node && (node.cpuBreakdown || (node.cpuCorePercents && node.cpuCorePercents.length > 0))}
	<SystemSection
		id="cpu-details"
		title={t('system.cpuDetailsTitle')}
		ariaLabel={t('system.cpuDetails')}
	>
		<div class="cols-2">
			{#if node.cpuBreakdown}
				<div>
					<h3 class="subhead">
						{t('system.timeBreakdown')} / {formatPercent(node.cpuPercent)}
					</h3>
					<ul class="breakdown-list">
						{#each breakdownItems as item (item.label)}
							<li>
								<i class="swatch" style:background-color={item.color}></i>
								<span class="grow">{item.label}</span>
								<span class="num {item.neutral ? 'muted' : `tone-${usageTone(item.val)}`}">
									{formatPercent(item.val)}
								</span>
							</li>
						{/each}
					</ul>
				</div>
			{/if}

			{#if node.cpuCorePercents && node.cpuCorePercents.length > 0}
				<div>
					<h3 class="subhead">{t('system.perCore', { count: node.cpuCorePercents.length })}</h3>
					<div class="core-grid">
						{#each node.cpuCorePercents as pct, idx (idx)}
							<div class="core-cell" title="C{idx}: {formatPercent(pct)}">
								<small>C{idx}</small>
								<span class="num tone-{usageTone(pct)}">{formatPercent(pct)}</span>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	</SystemSection>
{/if}
