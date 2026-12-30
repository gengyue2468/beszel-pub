<script lang="ts">
	import type { BeszelNetworkMonitor } from '#lib/api/beszel.js';

	interface Props {
		monitor: BeszelNetworkMonitor;
	}

	let { monitor }: Props = $props();

	const displayName = $derived(monitor.name?.trim() || monitor.target || monitor.id);
</script>

<a
	href={`/monitors/${encodeURIComponent(monitor.target || monitor.id)}`}
	class="link-strong monitor-target-link"
	title={monitor.name && monitor.target ? monitor.target : undefined}
>
	<span>{displayName}</span>
	{#if monitor.name && monitor.target}
		<span class="monitor-target-link__target">{monitor.target}</span>
	{/if}
</a>
