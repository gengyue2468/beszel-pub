<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';
	import {
		formatBytes,
		formatCount,
		formatMs,
		formatPercent,
		formatRate
	} from '#lib/utils/format.js';
	import { fsPercent } from '#lib/utils/system-detail.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const filesystems = $derived(node?.filesystems ?? []);

	function inodeInfo(
		index: number,
		used: number | null | undefined,
		total: number | null | undefined
	): { used: number | null; total: number | null; pct: number | null } {
		const resolvedUsed = used ?? (index === 0 ? (node?.inodesUsed ?? null) : null);
		const resolvedTotal = total ?? (index === 0 ? (node?.inodesTotal ?? null) : null);
		const pct =
			fsPercent(resolvedUsed, resolvedTotal) ??
			(index === 0 ? (node?.inodesPercent ?? null) : null);
		return { used: resolvedUsed, total: resolvedTotal, pct };
	}

	const hasInodeData = $derived(
		(node?.inodesPercent !== null && node?.inodesPercent !== undefined) ||
			filesystems.some(
				(fs) => fs.inodesTotal !== null && fs.inodesTotal !== undefined && fs.inodesTotal > 0
			)
	);
</script>

{#if node && (filesystems.length > 0 || node.diskIo || node.inodesPercent !== null)}
	<SystemSection
		id="storage-details"
		title={t('system.storageTitle')}
		ariaLabel={t('system.storage')}
	>
		{#if filesystems.length > 0}
			<div class="table-scroll">
				<table class="data-table">
					<thead>
						<tr>
							<th scope="col">{t('common.mount')}</th>
							<th scope="col" class="num">{t('common.used')}</th>
							<th scope="col" class="num">{t('system.free')}</th>
							<th scope="col" class="num">{t('common.total')}</th>
							<th scope="col" class="num">{t('common.usage')}</th>
							{#if hasInodeData}
								<th scope="col" class="num">{t('system.inodes')}</th>
							{/if}
						</tr>
					</thead>
					<tbody>
						{#each filesystems as fs, index (fs.name)}
							{@const pct = fsPercent(fs.usedBytes, fs.totalBytes)}
							{@const inodes = inodeInfo(index, fs.inodesUsed ?? null, fs.inodesTotal ?? null)}
							{@const free =
								fs.totalBytes !== null && fs.usedBytes !== null
									? Math.max(0, fs.totalBytes - fs.usedBytes)
									: null}
							<tr>
								<td class="mono">{fs.name}</td>
								<td class="num">{formatBytes(fs.usedBytes)}</td>
								<td class="num">{formatBytes(free)}</td>
								<td class="num">{formatBytes(fs.totalBytes)}</td>
								<td class="num">{formatPercent(pct)}</td>
								{#if hasInodeData}
									<td class="num" title="{formatCount(inodes.used)} / {formatCount(inodes.total)}">
										{formatPercent(inodes.pct)}
									</td>
								{/if}
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		{/if}

		{#if node.diskIo}
			{@const io = node.diskIo}
			{@const rwText = `${formatRate(io.readBytesPerSecond)} / ${formatRate(io.writeBytesPerSecond)}`}
			{@const totalRwText = `${formatBytes(io.readBytesTotal)} / ${formatBytes(io.writeBytesTotal)}`}
			<dl class="kv-grid">
				<div title={rwText}>
					<dt>{t('system.readWrite')}</dt>
					<dd>{rwText}</dd>
				</div>
				<div title={totalRwText}>
					<dt>{t('system.totalRW')}</dt>
					<dd>{totalRwText}</dd>
				</div>
				<div>
					<dt>{t('system.utilization')}</dt>
					<dd>{formatPercent(io.utilizationPercent)}</dd>
				</div>
				<div>
					<dt>{t('system.queueDepth')}</dt>
					<dd>{io.queueDepth !== null ? io.queueDepth.toFixed(2) : '—'}</dd>
				</div>
				<div>
					<dt>{t('system.readTime')}</dt>
					<dd>{formatPercent(io.readTimePercent)}</dd>
				</div>
				<div>
					<dt>{t('system.writeTime')}</dt>
					<dd>{formatPercent(io.writeTimePercent)}</dd>
				</div>
				<div>
					<dt>{t('system.readAwait')}</dt>
					<dd>{formatMs(io.readAwaitMs)}</dd>
				</div>
				<div>
					<dt>{t('system.writeAwait')}</dt>
					<dd>{formatMs(io.writeAwaitMs)}</dd>
				</div>
			</dl>
		{/if}
	</SystemSection>
{/if}
