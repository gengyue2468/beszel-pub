<script lang="ts">
	import UpdatedAt from '#lib/components/UpdatedAt.svelte';
	import ServerName from '#lib/components/ServerName.svelte';
	import { t, type BeszelNode } from '#lib';
	import { formatPercent, statusLabel } from '#lib/utils/format.js';
	import { summarizeCpu } from '#lib/utils/system-detail.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		displayName: string;
		node: BeszelNode | null;
	}

	let { displayName, node }: Props = $props();

	const specItems = $derived.by<Array<{ id: string; label: string; value: string }>>(() => {
		if (!node) return [];
		const list: Array<{ id: string; label: string; value: string }> = [];
		if (node.os) list.push({ id: 'os', label: t('system.system'), value: node.os });
		if (node.kernel) list.push({ id: 'kernel', label: t('preview.kernel'), value: node.kernel });
		const cpu = summarizeCpu(node);
		if (cpu) list.push({ id: 'cpu', label: t('system.cpu'), value: cpu });
		if (node.arch) list.push({ id: 'arch', label: t('preview.arch'), value: node.arch });
		return list;
	});
</script>

<section class="system-section">
	<div class="detail-header">
		<div class="detail-header__main">
			<h1 class="detail-header__name"><ServerName name={displayName} /></h1>
			{#if node}
				{@const batteryPct = node.battery?.percent ?? null}
				<span class="system-status system-status--{node.status}">{statusLabel(node.status)}</span>
				{#if batteryPct !== null}
					<span
						class="system-header-meta"
						title="{t('system.battery')}: {formatPercent(batteryPct)}"
					>
						{t('system.battery')}
						{Math.round(batteryPct)}%
					</span>
				{/if}
				{#if node.status !== 'up' && node.updatedAt}
					<span
						class="detail-header__meta"
						title={formatLastSeen(node.updatedAt, { seconds: true })}
					>
						{t('system.lastSeen')}
						{formatLastSeen(node.updatedAt)}
					</span>
				{/if}
			{/if}
		</div>

		<UpdatedAt value={node?.updatedAt} />
	</div>

	{#if specItems.length > 0}
		<dl class="system-specs">
			{#each specItems as item (item.id)}
				<div class="system-specs__item">
					<dt>{item.label}</dt>
					<dd>{item.value}</dd>
				</div>
			{/each}
		</dl>
	{/if}
</section>
