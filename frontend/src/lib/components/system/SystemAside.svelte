<script lang="ts">
	import { t, type BeszelNode } from '#lib';
	import { formatCount, statusTone, statusLabel } from '#lib/utils/format.js';
	import { summarizeCpu } from '#lib/utils/system-detail.js';
	import { formatLastSeen } from '#lib/utils/time.js';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const cpu = $derived(summarizeCpu(node));
	const lastSeen = $derived(node?.lastSeenAt ?? node?.updatedAt ?? '');
	const batteryPct = $derived(node?.battery?.percent ?? null);
</script>

{#if node}
	<aside class="rightinfo" aria-label={t('system.system')}>
		<fieldset class="box">
			<legend>{t('system.system')}</legend>
			<dl class="kv">
				<dt>{t('sort.status')}</dt>
				<dd class="tone-{statusTone(node.status)}">{statusLabel(node.status)}</dd>
				{#if node.os}
					<dt>OS</dt>
					<dd>{node.os}</dd>
				{/if}
				{#if node.kernel}
					<dt>{t('preview.kernel')}</dt>
					<dd>{node.kernel}</dd>
				{/if}
				{#if cpu}
					<dt>{t('system.cpu')}</dt>
					<dd>{cpu}</dd>
				{/if}
				{#if node.arch}
					<dt>{t('preview.arch')}</dt>
					<dd>{node.arch}</dd>
				{/if}
				{#if node.status !== 'up' && lastSeen}
					<dt>{t('system.lastSeen')}</dt>
					<dd title={formatLastSeen(lastSeen, { seconds: true })}>
						{formatLastSeen(lastSeen)}
					</dd>
				{/if}
				{#if batteryPct !== null}
					<dt>{t('system.battery')}</dt>
					<dd>{Math.round(batteryPct)}%</dd>
				{/if}
				{#if node.pve?.configured}
					<dt>{t('system.proxmoxGuests')}</dt>
					<dd
						title={t('system.proxmoxGuestsTooltip', {
							running: formatCount(node.pve.runningGuests),
							total: formatCount(node.pve.totalGuests)
						})}
					>
						{formatCount(node.pve.runningGuests)} / {formatCount(node.pve.totalGuests)}
					</dd>
				{/if}
				{#if node.containers}
					<dt>{t('system.containers')}</dt>
					<dd
						title={t('system.containersTooltip', {
							running: formatCount(node.containers.running),
							issues: formatCount(node.containers.issues)
						})}
					>
						{formatCount(node.containers.running)}
						{#if node.containers.issues && node.containers.issues > 0}
							<span class="tone-warn">/ {formatCount(node.containers.issues)}</span>
						{/if}
					</dd>
				{/if}
				{#if node.agentVersion}
					<dt>{t('preview.agent')}</dt>
					<dd>{node.agentVersion}</dd>
				{/if}
			</dl>
		</fieldset>
	</aside>
{/if}
