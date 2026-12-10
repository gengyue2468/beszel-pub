<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const entries = $derived(
		node?.temperaturesCelsius
			? Object.entries(node.temperaturesCelsius).filter(([, v]) => v !== null)
			: []
	);
</script>

{#if entries.length > 0}
	<SystemSection title={t('system.temperatures')}>
		<div class="flex flex-wrap gap-2">
			{#each entries as [sensor, val] (sensor)}
				<div
					class="inline-flex items-center gap-2 rounded-md border border-line-subtle bg-surface-secondary/40 px-3 py-1.5 text-xs"
				>
					<span class="text-ink-muted">{sensor}</span>
					<span class="font-num font-medium text-ink tabular-nums">
						{val !== null ? `${val.toFixed(1)} °C` : '—'}
					</span>
				</div>
			{/each}
		</div>
	</SystemSection>
{/if}
