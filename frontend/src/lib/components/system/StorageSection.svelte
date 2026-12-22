<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
	import { t, type BeszelNode } from '#lib';
	import {
		formatBytes,
		formatMs,
		formatPercent,
		formatRate,
		usageBadgeClass
	} from '#lib/utils/format.js';
	import { fsPercent } from '#lib/utils/system-detail.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const filesystems = $derived(node?.filesystems ?? []);

	function barColor(pct: number | null): string {
		if (pct === null) return 'var(--color-line-subtle)';
		if (pct >= 85) return '#ff7369';
		if (pct >= 65) return '#ffa344';
		return '#529cca';
	}
</script>

{#if node && (filesystems.length > 0 || node.diskIo)}
	<SystemSection title={t('system.storageTitle')} ariaLabel={t('system.storage')}>
		<div class="grid grid-cols-1 gap-3 lg:grid-cols-2">
			{#if filesystems.length > 0}
				<div class="min-w-0 overflow-hidden rounded-md border border-line-subtle">
					<div
						class="border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5 text-xs font-medium text-ink"
					>
						{t('system.filesystems')}
					</div>
					<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
						<table class="w-full border-collapse text-xs">
							<thead>
								<tr class="border-b border-line-subtle text-[11px] text-ink-muted">
									<th class="px-3.5 py-2 text-left font-medium whitespace-nowrap">
										{t('common.mount')}
									</th>
									<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
										{t('common.used')}
									</th>
									<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
										{t('system.free')}
									</th>
									<th class="px-2.5 py-2 text-right font-medium whitespace-nowrap">
										{t('common.total')}
									</th>
									<th class="px-3.5 py-2 text-right font-medium whitespace-nowrap">
										{t('common.usage')}
									</th>
								</tr>
							</thead>
							<tbody class="divide-y divide-line-subtle">
								{#each filesystems as fs (fs.name)}
									{@const pct = fsPercent(fs.usedBytes, fs.totalBytes)}
									{@const free =
										fs.totalBytes !== null && fs.usedBytes !== null
											? Math.max(0, fs.totalBytes - fs.usedBytes)
											: null}
									<tr class="hover:bg-surface-secondary">
										<td class="px-3.5 py-1.5 font-mono text-[11px] whitespace-nowrap text-ink">
											{fs.name}
										</td>
										<td
											class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
										>
											{formatBytes(fs.usedBytes)}
										</td>
										<td
											class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
										>
											{formatBytes(free)}
										</td>
										<td
											class="px-2.5 py-1.5 text-right font-num whitespace-nowrap text-ink-secondary tabular-nums"
										>
											{formatBytes(fs.totalBytes)}
										</td>
										<td class="px-3.5 py-1.5 text-right font-num whitespace-nowrap tabular-nums">
											<span class="inline-flex items-center justify-end gap-2">
												<span
													class="hidden h-1.5 w-16 overflow-hidden rounded-full bg-surface-hover sm:inline-block"
												>
													<span
														class="block h-full rounded-full transition-[width] duration-300"
														style="width: {Math.max(
															0,
															Math.min(100, pct ?? 0)
														)}%; background-color: {barColor(pct)};"
													></span>
												</span>
												<span class="rounded-sm px-1.5 py-0.5 {usageBadgeClass(pct)}">
													{formatPercent(pct)}
												</span>
											</span>
										</td>
									</tr>
								{/each}
							</tbody>
						</table>
					</div>
				</div>
			{/if}

			{#if node.diskIo}
				{@const io = node.diskIo}
				{@const rwText = `${formatRate(io.readBytesPerSecond)} / ${formatRate(io.writeBytesPerSecond)}`}
				{@const totalRwText = `${formatBytes(io.readBytesTotal)} / ${formatBytes(io.writeBytesTotal)}`}
				<div class="min-w-0 overflow-hidden rounded-md border border-line-subtle">
					<div
						class="border-b border-line-subtle bg-surface-secondary/70 px-3.5 py-1.5 text-xs font-medium text-ink"
					>
						{t('system.diskIo')}
					</div>
					<div class="grid grid-cols-2 gap-x-4 gap-y-2.5 p-3.5 text-xs sm:grid-cols-4">
						<Tooltip text={rwText} side="top">
							{#snippet trigger({ props })}
								<div {...props} class="min-w-0">
									<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
										{t('system.readWrite')}
									</p>
									<p
										class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
									>
										{rwText}
									</p>
								</div>
							{/snippet}
						</Tooltip>
						<Tooltip text={totalRwText} side="top">
							{#snippet trigger({ props })}
								<div {...props} class="min-w-0">
									<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
										{t('system.totalRW')}
									</p>
									<p
										class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
									>
										{totalRwText}
									</p>
								</div>
							{/snippet}
						</Tooltip>
						<div class="min-w-0">
							<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
								{t('system.utilization')}
							</p>
							<p
								class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
							>
								{formatPercent(io.utilizationPercent)}
							</p>
						</div>
						<div class="min-w-0">
							<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
								{t('system.queueDepth')}
							</p>
							<p
								class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
							>
								{io.queueDepth !== null ? io.queueDepth.toFixed(2) : '—'}
							</p>
						</div>
						<div class="min-w-0">
							<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
								{t('system.readTime')}
							</p>
							<p
								class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
							>
								{formatPercent(io.readTimePercent)}
							</p>
						</div>
						<div class="min-w-0">
							<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
								{t('system.writeTime')}
							</p>
							<p
								class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
							>
								{formatPercent(io.writeTimePercent)}
							</p>
						</div>
						<div class="min-w-0">
							<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
								{t('system.readAwait')}
							</p>
							<p
								class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
							>
								{formatMs(io.readAwaitMs)}
							</p>
						</div>
						<div class="min-w-0">
							<p class="truncate text-[11px] whitespace-nowrap text-ink-muted">
								{t('system.writeAwait')}
							</p>
							<p
								class="mt-0.5 truncate font-num font-medium whitespace-nowrap text-ink tabular-nums"
							>
								{formatMs(io.writeAwaitMs)}
							</p>
						</div>
					</div>
				</div>
			{/if}
		</div>
	</SystemSection>
{/if}
