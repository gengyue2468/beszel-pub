<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		bordered?: boolean;
		class?: string;
		children?: Snippet;
	}

	let { bordered = true, class: className = '', children }: Props = $props();
</script>

<div
	class="overflow-hidden rounded-md bg-surface {bordered
		? 'border border-line-subtle'
		: ''} {className}"
>
	<div class="sidebar-scroll overflow-x-auto overscroll-x-contain">
		<table class="w-full border-collapse text-xs">
			{@render children?.()}
		</table>
	</div>
</div>
