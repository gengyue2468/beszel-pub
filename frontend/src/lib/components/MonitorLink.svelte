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
	class="monitor-target-link"
	title={displayName}
>
	<span>{displayName}</span>
</a>
