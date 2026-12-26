<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		id?: string;
		ariaLabel?: string;
		children: Snippet;
	}

	let { title, id, ariaLabel = title, children }: Props = $props();
</script>

<section {id} class="system-section dashboard-card system-detail-card" aria-label={ariaLabel}>
	<h2 class="dashboard-card__title">{title}</h2>
	{@render children()}
</section>
