<script lang="ts">
	import SystemSection from './SystemSection.svelte';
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
				color: 'var(--vf-color-border-low-contrast)',
				neutral: true
			}
		];
	});

	const breakdownTotal = $derived(
		breakdownItems.reduce((sum, item) => sum + Math.max(0, item.val ?? 0), 0)
	);
	const breakdownGradient = $derived.by(() => {
		if (breakdownTotal <= 0) return 'var(--vf-color-border-low-contrast)';
		let offset = 0;
		const stops = breakdownItems.map((item) => {
			const start = offset;
			offset += (Math.max(0, item.val ?? 0) / breakdownTotal) * 100;
			return `${item.color} ${start}% ${offset}%`;
		});
		return `conic-gradient(${stops.join(', ')})`;
	});

	function coreBarColor(pct: number | null): string {
		if (pct === null) return 'var(--vf-color-border-low-contrast)';
		if (pct >= 85) return '#ff7369';
		if (pct >= 65) return '#ffa344';
		return '#529cca';
	}
</script>

{#if node && (node.cpuBreakdown || (node.cpuCorePercents && node.cpuCorePercents.length > 0))}
	<SystemSection title={t('system.cpuDetailsTitle')} ariaLabel={t('system.cpuDetails')}>
		<div class="system-grid system-grid--auto system-cpu-grid">
			{#if node.cpuBreakdown}
				<div class="panel">
					<h3 class="panel__title">{t('system.timeBreakdown')}</h3>
					<div class="system-cpu-summary">
						<div
							class="overview-gauge"
							style:background={breakdownGradient}
							role="img"
							aria-label={t('system.timeBreakdown')}
						>
							<span>{formatPercent(node.cpuPercent)}</span>
						</div>
						<div class="breakdown-grid">
							{#each breakdownItems as item (item.label)}
								<div class="breakdown-item">
									<span class="breakdown-item__label">
										<i class="dashboard-dot" style:background-color={item.color}></i>
										<span>{item.label}</span>
									</span>
									<span
										class="font-num {item.neutral
											? 'p-badge tone-default'
											: usageBadgeClass(item.val)}"
									>
										{formatPercent(item.val)}
									</span>
								</div>
							{/each}
						</div>
					</div>
				</div>
			{/if}

			{#if node.cpuCorePercents && node.cpuCorePercents.length > 0}
				<div class="panel system-cpu-cores">
					<h3 class="panel__title">
						{t('system.perCore', { count: node.cpuCorePercents.length })}
					</h3>
					<div class="core-grid">
						{#each node.cpuCorePercents as pct, idx (idx)}
							{@const clamped = Math.max(0, Math.min(100, pct ?? 0))}
							<div class="core-tile" title="C{idx}: {formatPercent(pct)}">
								<div
									class="core-tile__donut"
									style:--core-value="{clamped}%"
									style:--core-color={coreBarColor(pct)}
									role="img"
									aria-label="C{idx}: {formatPercent(pct)}"
								>
									<span>{pct !== null ? `${Math.round(pct)}%` : '—'}</span>
								</div>
								<span class="core-tile__label">C{idx}</span>
							</div>
						{/each}
					</div>
				</div>
			{/if}
		</div>
	</SystemSection>
{/if}
