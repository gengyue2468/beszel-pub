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

<fieldset {id} class="box" aria-label={ariaLabel}>
	<legend>{title}</legend>
	{@render children()}
</fieldset>
