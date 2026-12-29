<script lang="ts">
	import type { Snippet } from 'svelte';
	import CanonicalIcon from '#lib/ui/icon/CanonicalIcon.svelte';

	interface Props {
		title: string;
		id?: string;
		ariaLabel?: string;
		icon?: string;
		children: Snippet;
	}

	let { title, id, ariaLabel = title, icon, children }: Props = $props();
</script>

<section {id} class="system-section dashboard-card system-detail-card" aria-label={ariaLabel}>
	<h2 class="dashboard-card__title">
		{#if icon}<CanonicalIcon name={icon} size={24} />{/if}
		{title}
	</h2>
	{@render children()}
</section>
