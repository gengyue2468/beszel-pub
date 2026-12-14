<script lang="ts">
	import type { Snippet } from 'svelte';
	import type { HTMLAttributes } from 'svelte/elements';

	interface Props extends Omit<HTMLAttributes<HTMLTableRowElement>, 'class'> {
		header?: boolean;
		class?: string;
		children?: Snippet;
	}

	let { header = false, class: className = '', children, ...rest }: Props = $props();
</script>

<tr
	{...rest}
	class="{header
		? 'border-b border-line-subtle text-[11px] text-ink-muted'
		: 'group/row transition-colors hover:bg-surface-secondary'} {className}"
>
	{@render children?.()}
</tr>
