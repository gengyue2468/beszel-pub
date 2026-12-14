<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		class?: string;
		children?: Snippet;
	}

	let { class: className = '', children }: Props = $props();
</script>

<tbody class="divide-y divide-line-subtle {className}">
	{@render children?.()}
</tbody>
