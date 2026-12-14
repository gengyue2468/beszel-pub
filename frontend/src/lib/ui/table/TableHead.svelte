<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLThAttributes } from 'svelte/elements';

	interface Props extends Omit<HTMLThAttributes, 'class' | 'align'> {
		align?: 'left' | 'right' | 'center';
		class?: string;
		children?: Snippet;
	}

	let { align = 'left', class: className = '', children, ...rest }: Props = $props();

	const alignClass = $derived(
		align === 'right' ? 'text-right' : align === 'center' ? 'text-center' : 'text-left'
	);
</script>

<th
	{...rest}
	class="px-3 py-2 font-medium whitespace-nowrap first:pl-3.5 last:pr-3.5 {alignClass} {className}"
>
	{@render children?.()}
</th>
