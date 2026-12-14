<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLTdAttributes } from 'svelte/elements';

	interface Props extends Omit<HTMLTdAttributes, 'class' | 'align'> {
		align?: 'left' | 'right' | 'center';
		numeric?: boolean;
		muted?: boolean;
		nowrap?: boolean;
		class?: string;
		children?: Snippet;
	}

	let {
		align = 'left',
		numeric = false,
		muted = false,
		nowrap = true,
		class: className = '',
		children,
		...rest
	}: Props = $props();

	const alignClass = $derived(
		align === 'right' ? 'text-right' : align === 'center' ? 'text-center' : 'text-left'
	);
</script>

<td
	{...rest}
	class="px-3 py-2 first:pl-3.5 last:pr-3.5 {alignClass} {nowrap
		? 'whitespace-nowrap'
		: ''} {numeric ? 'font-num tabular-nums' : ''} {muted
		? 'text-ink-secondary'
		: 'text-ink'} {className}"
>
	{@render children?.()}
</td>
