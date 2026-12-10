<script lang="ts">
	import type { Snippet } from 'svelte';
	import { collapseFade } from '#lib/utils/ui.js';

	interface Props {
		title: string;
		id?: string;
		ariaLabel?: string;
		children: Snippet;
	}

	let { title, id, ariaLabel = title, children }: Props = $props();
</script>

<section transition:collapseFade {id} class="space-y-3" aria-label={ariaLabel}>
	<h2 class="text-xs font-medium tracking-wide text-ink-muted uppercase">
		{title}
	</h2>
	{@render children()}
</section>
