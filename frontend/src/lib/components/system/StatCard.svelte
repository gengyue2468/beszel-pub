<script lang="ts">
	import type { Snippet } from 'svelte';
	import { SkeletonBox } from 'skullet/svelte';
	import Tooltip from '#lib/ui/tooltip/Tooltip.svelte';

	interface Props {
		label: string;
		title?: string;
		skeletonWidth?: string;
		loading?: boolean;
		children: Snippet;
	}

	let { label, title = '', skeletonWidth = '48px', loading = false, children }: Props = $props();
</script>

<Tooltip text={title} disabled={loading || !title} side="top">
	{#snippet trigger({ props })}
		<div {...props} class="px-3.5 py-2.5">
			<p class="text-[11px] text-ink-muted uppercase">{label}</p>
			<p class="mt-1 flex h-5 items-center font-num text-sm font-semibold text-ink tabular-nums">
				{#if loading}
					<SkeletonBox width={skeletonWidth} height="14px" radius="4px" />
				{:else}
					{@render children()}
				{/if}
			</p>
		</div>
	{/snippet}
</Tooltip>
