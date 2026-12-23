<script lang="ts">
	import { SkeletonBox } from 'skullet/svelte';
	import MetricChart from '#lib/components/MetricChart.svelte';
	import Tabs from '#lib/ui/tabs/Tabs.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import type { TabItem } from '#lib/ui/tabs/tabs-motion.js';
	import {
		appState,
		appStore,
		beszelStore,
		fetchBeszelSystemStats,
		formatError,
		isCancelError,
		t,
		type BeszelStatsType,
		type BeszelSystemStatsResponse
	} from '#lib';
	import {
		formatBytes,
		formatLoad,
		formatPercent,
		formatRate,
		formatUptime,
		statusBadgeClass,
		statusLabel,
		usageBadgeClass
	} from '#lib/utils/format.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		systemId: string;
		chartHeight?: number;
	}

	let { systemId, chartHeight = 180 }: Props = $props();

	const RANGES: TabItem[] = [
		{ id: '1m', label: '1h' },
		{ id: '10m', label: '12h' },
		{ id: '20m', label: '24h' }
	];

	const VALID_PREVIEW_RANGES = new Set<string>(RANGES.map((item) => item.id));
	const range = $derived<BeszelStatsType>(
		VALID_PREVIEW_RANGES.has(appState.state.previewRange) ? appState.state.previewRange : '1m'
	);
	let response = $state<BeszelSystemStatsResponse | null>(null);
	let loading = $state(true);
	let error = $state<string | null>(null);
	let reloadTick = $state(0);

	const currentSystemId = $derived(systemId);
	const node = $derived(beszelStore.nodeById.get(currentSystemId) ?? null);
	const displayName = $derived(node?.name?.trim() || currentSystemId);
	const timestamps = $derived(
		(response?.points ?? []).map((point) => Math.floor(new Date(point.createdAt).getTime() / 1000))
	);
	const cpuSeries = $derived([
		{
			label: t('preview.cpu'),
			color: '#529cca',
			fill: 'rgba(82, 156, 202, 0.14)',
			values: (response?.points ?? []).map((point) => point.cpuPercent)
		}
	]);
	const swapPercent = $derived(
		node && node.swapTotalBytes && node.swapTotalBytes > 0
			? Math.max(0, Math.min(100, ((node.swapUsedBytes ?? 0) / node.swapTotalBytes) * 100))
			: null
	);

	$effect(() => {
		const id = currentSystemId;
		const type = range;
		void reloadTick;

		const controller = new AbortController();
		response = null;
		loading = true;
		error = null;

		void fetchBeszelSystemStats(id, type, 120, controller.signal)
			.then((res) => {
				if (controller.signal.aborted) return;
				response = res;
				loading = false;
			})
			.catch((err: unknown) => {
				if (controller.signal.aborted || isCancelError(err)) return;
				error = formatError(err, t('preview.loadFailed'));
				loading = false;
			});

		return () => controller.abort();
	});

	function rangeLabel(): string {
		return RANGES.find((item) => item.id === range)?.label ?? '1h';
	}
</script>

<div class="space-y-4">
	<header class="space-y-1">
		<div class="flex min-w-0 items-center gap-2">
			<h3 class="min-w-0 flex-1 truncate text-sm font-semibold tracking-tight text-ink">
				{displayName}
			</h3>
			{#if node}
				<span
					class="inline-flex shrink-0 items-center rounded-sm px-1.5 py-0.5 text-[10px] font-medium {statusBadgeClass(
						node.status
					)}"
				>
					{statusLabel(node.status)}
				</span>
			{/if}
		</div>
		{#if node && (node.os || node.cpuModel)}
			<p class="truncate text-[11px] text-ink-muted">
				{[node.os, node.cpuModel].filter(Boolean).join(' / ')}
			</p>
		{/if}
	</header>

	{#if node}
		<div
			class="grid grid-cols-2 divide-x divide-y divide-line-subtle overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/35"
		>
			<div class="flex items-baseline justify-between gap-2 px-2.5 py-1.5 text-xs">
				<span class="text-[11px] text-ink-muted">{t('preview.cpu')}</span>
				<span class="font-num font-medium text-ink tabular-nums">
					{formatPercent(node.cpuPercent)}
				</span>
			</div>
			<div class="flex items-baseline justify-between gap-2 px-2.5 py-1.5 text-xs">
				<span class="text-[11px] text-ink-muted">{t('preview.memory')}</span>
				<span class="font-num font-medium tabular-nums {usageBadgeClass(node.memoryPercent)}">
					{formatPercent(node.memoryPercent)}
				</span>
			</div>
			<div class="flex items-baseline justify-between gap-2 px-2.5 py-1.5 text-xs">
				<span class="text-[11px] text-ink-muted">{t('preview.disk')}</span>
				<span class="font-num font-medium tabular-nums {usageBadgeClass(node.diskPercent)}">
					{formatPercent(node.diskPercent)}
				</span>
			</div>
			<div class="flex items-baseline justify-between gap-2 px-2.5 py-1.5 text-xs">
				<span class="text-[11px] text-ink-muted">{t('preview.load')}</span>
				<span class="font-num font-medium text-ink tabular-nums">
					{formatLoad(node.loadAverage)}
				</span>
			</div>
		</div>

		<div class="overflow-hidden rounded-md border border-line-subtle bg-surface-secondary/25">
			<div
				class="flex items-center justify-between gap-2 border-b border-line-subtle px-2.5 pt-1.5"
			>
				<p class="text-[11px] font-medium text-ink-muted">
					{t('preview.cpuRange', { range: rangeLabel() })}
				</p>
				<Tabs
					items={RANGES}
					value={range}
					onChange={(id) => appStore.getState().setPreviewRange(id as BeszelStatsType)}
					ariaLabel={t('preview.previewRange')}
					bordered={false}
					compact
				/>
			</div>
			<div class="px-2 pt-2 pb-1.5">
				{#if error}
					<div class="flex h-32 flex-col items-center justify-center gap-1.5 text-center">
						<p class="text-[11px] text-status-error">{error}</p>
						<button
							type="button"
							onclick={() => reloadTick++}
							class="rounded border border-line px-2 py-0.5 text-[11px] text-ink-secondary hover:bg-surface-hover hover:text-ink"
						>
							{t('common.retry')}
						</button>
					</div>
				{:else if loading}
					<SkeletonBox width="100%" height="{chartHeight}px" radius="4px" />
				{:else if timestamps.length > 0}
					<MetricChart
						{timestamps}
						series={cpuSeries}
						format="percent"
						height={chartHeight}
						yScale="zero"
					/>
				{:else}
					<div
						class="flex items-center justify-center text-[11px] text-ink-muted"
						style="height: {chartHeight}px;"
					>
						{t('preview.noHistory')}
					</div>
				{/if}
			</div>
		</div>

		<dl class="space-y-1.5 text-[11px]">
			{#if node.status !== 'up' && node.updatedAt}
				<div class="flex items-baseline gap-3">
					<dt class="w-16 shrink-0 text-ink-muted">{t('system.lastSeen')}</dt>
					<Tooltip text={formatLastSeen(node.updatedAt, { seconds: true })} side="top">
						{#snippet trigger({ props })}
							<dd {...props} class="font-num text-ink-secondary tabular-nums">
								{formatLastSeen(node.updatedAt)}
							</dd>
						{/snippet}
					</Tooltip>
				</div>
			{:else}
				<div class="flex items-baseline gap-3">
					<dt class="w-16 shrink-0 text-ink-muted">{t('preview.uptime')}</dt>
					<dd class="font-num text-ink tabular-nums">{formatUptime(node.uptimeSeconds)}</dd>
				</div>
			{/if}
			<div class="flex items-baseline gap-3">
				<dt class="w-16 shrink-0 text-ink-muted">{t('preview.network')}</dt>
				<dd class="truncate font-num text-ink tabular-nums">
					↑ {formatRate(node.network.txBytesPerSecond)} / ↓ {formatRate(
						node.network.rxBytesPerSecond
					)}
				</dd>
			</div>
			<div class="flex items-baseline gap-3">
				<dt class="w-16 shrink-0 text-ink-muted">{t('preview.memory')}</dt>
				<dd class="truncate font-num text-ink tabular-nums">
					{formatBytes(node.memoryUsedBytes)} / {formatBytes(node.memoryTotalBytes)}
				</dd>
			</div>
			{#if swapPercent !== null}
				<div class="flex items-baseline gap-3">
					<dt class="w-16 shrink-0 text-ink-muted">{t('preview.swap')}</dt>
					<dd class="truncate font-num text-ink tabular-nums">
						{formatBytes(node.swapUsedBytes ?? 0)} / {formatBytes(node.swapTotalBytes)}
						<span class="text-ink-muted">({formatPercent(swapPercent)})</span>
					</dd>
				</div>
			{/if}
			<div class="flex items-baseline gap-3">
				<dt class="w-16 shrink-0 text-ink-muted">{t('preview.disk')}</dt>
				<dd class="truncate font-num text-ink tabular-nums">
					{formatBytes(node.diskUsedBytes)} / {formatBytes(node.diskTotalBytes)}
				</dd>
			</div>
			{#if node.kernel}
				<div class="flex items-baseline gap-3">
					<dt class="w-16 shrink-0 text-ink-muted">{t('preview.kernel')}</dt>
					<Tooltip text={node.kernel} side="top">
						{#snippet trigger({ props })}
							<dd {...props} class="truncate text-ink-secondary">{node.kernel}</dd>
						{/snippet}
					</Tooltip>
				</div>
			{/if}
			{#if node.arch}
				<div class="flex items-baseline gap-3">
					<dt class="w-16 shrink-0 text-ink-muted">{t('preview.arch')}</dt>
					<dd class="truncate text-ink-secondary">{node.arch}</dd>
				</div>
			{/if}
		</dl>
	{:else}
		<div class="space-y-2">
			<SkeletonBox width="100%" height="48px" radius="4px" />
			<SkeletonBox width="100%" height="{chartHeight}px" radius="4px" />
			<p class="text-center text-xs text-ink-muted">{t('preview.waiting')}</p>
		</div>
	{/if}
</div>
