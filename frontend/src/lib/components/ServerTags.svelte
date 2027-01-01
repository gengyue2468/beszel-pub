<script lang="ts">
	interface Props {
		tags?: string[] | null;
		max?: number;
		selected?: string[];
		onTagClick?: (tag: string) => void;
		hrefFor?: (tag: string) => string;
	}

	let { tags = [], max = 2, selected = [], onTagClick, hrefFor }: Props = $props();

	let expanded = $state(false);

	const list = $derived((tags ?? []).map((tag) => tag.trim()).filter(Boolean));
	const visible = $derived(expanded ? list : list.slice(0, max));
	const overflow = $derived(Math.max(0, list.length - max));
	const fullTitle = $derived(list.join(', '));

	$effect(() => {
		void tags;
		expanded = false;
	});
</script>

{#if list.length > 0}
	<span class="server-tags" title={fullTitle}>
		{#each visible as tag (tag)}
			{#if hrefFor}
				<a
					class="server-tag server-tag--link"
					class:is-active={selected.includes(tag)}
					href={hrefFor(tag)}
					title={tag}
				>
					{tag}
				</a>
			{:else if onTagClick}
				<button
					type="button"
					class="server-tag server-tag--button"
					class:is-active={selected.includes(tag)}
					aria-pressed={selected.includes(tag)}
					title={tag}
					onclick={() => onTagClick(tag)}
				>
					{tag}
				</button>
			{:else}
				<span class="server-tag">{tag}</span>
			{/if}
		{/each}
		{#if overflow > 0}
			<button
				type="button"
				class="server-tag server-tag--more"
				aria-expanded={expanded}
				title={fullTitle}
				onclick={() => (expanded = !expanded)}
			>
				{expanded ? '−' : `+${overflow}`}
			</button>
		{/if}
	</span>
{/if}
