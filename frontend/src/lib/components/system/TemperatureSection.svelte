<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import { t, type BeszelNode } from '#lib';

	interface Props {
		node: BeszelNode | null;
	}

	let { node }: Props = $props();

	const entries = $derived(
		node?.temperaturesCelsius
			? Object.entries(node.temperaturesCelsius)
					.filter((entry): entry is [string, number] => entry[1] !== null)
					.sort(([a], [b]) => a.localeCompare(b, undefined, { numeric: true }))
			: []
	);

	function tempBadgeClass(c: number): string {
		if (c >= 75) return 'tone-error';
		if (c >= 60) return 'tone-warn';
		return 'tone-default';
	}
</script>

{#if entries.length > 0}
	<SystemSection title={t('system.temperatures')} icon="status">
		<div class="panel">
			<div class="temp-grid">
				{#each entries as [sensor, val] (sensor)}
					<div class="temp-item" title={sensor}>
						<span class="temp-item__sensor">{sensor}</span>
						<span class="p-badge font-num {tempBadgeClass(val)}">{val.toFixed(1)} °C</span>
					</div>
				{/each}
			</div>
		</div>
	</SystemSection>
{/if}
