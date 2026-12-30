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

	function tone(c: number): string {
		if (c >= 75) return 'tone-error';
		if (c >= 60) return 'tone-warn';
		return '';
	}
</script>

{#if entries.length > 0}
	<SystemSection title={t('system.temperatures')}>
		<dl class="kv-grid">
			{#each entries as [sensor, val] (sensor)}
				<div title={sensor}>
					<dt class="mono">{sensor}</dt>
					<dd class="num {tone(val)}">{val.toFixed(1)} °C</dd>
				</div>
			{/each}
		</dl>
	</SystemSection>
{/if}
