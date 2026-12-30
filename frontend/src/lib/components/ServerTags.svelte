<script lang="ts">
	interface Props {
		tags?: string[] | null;
		max?: number;
	}

	let { tags = [], max = 2 }: Props = $props();

	const visible = $derived((tags ?? []).slice(0, max));
	const overflow = $derived(Math.max(0, (tags ?? []).length - visible.length));
	const fullTitle = $derived((tags ?? []).join(', '));
</script>

{#if visible.length > 0}
	<span class="server-tags" title={fullTitle}>
		{#each visible as tag (tag)}
			<span class="server-tag">{tag}</span>
		{/each}
		{#if overflow > 0}
			<span class="server-tag server-tag--more">+{overflow}</span>
		{/if}
	</span>
{/if}
