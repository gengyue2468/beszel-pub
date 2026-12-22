<script lang="ts">
	import SystemSection from './SystemSection.svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';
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
		if (c >= 75) return 'bg-status-error-bg text-status-error';
		if (c >= 60) return 'bg-status-warn-bg text-status-warn';
		return 'bg-surface-hover text-ink';
	}
</script>

{#if entries.length > 0}
	<SystemSection title={t('system.temperatures')}>
		<div class="rounded-md border border-line-subtle bg-surface-secondary/35 p-3">
			<div class="grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-4">
				{#each entries as [sensor, val] (sensor)}
					<div
						class="flex min-w-0 items-center justify-between gap-2 rounded bg-surface px-2.5 py-1.5 text-xs"
					>
						<Tooltip text={sensor} side="top">
							{#snippet trigger({ props })}
								<span {...props} class="truncate font-mono text-[11px] text-ink-muted">
									{sensor}
								</span>
							{/snippet}
						</Tooltip>
						<span
							class="shrink-0 rounded-sm px-1.5 py-0.5 font-num text-[11px] font-medium tabular-nums {tempBadgeClass(
								val
							)}"
						>
							{val.toFixed(1)} °C
						</span>
					</div>
				{/each}
			</div>
		</div>
	</SystemSection>
{/if}
