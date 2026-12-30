<script lang="ts">
	import type { BeszelNetworkMonitor } from '#lib/api/beszel.js';
	import { t } from '#lib/stores/i18n.svelte.js';

	interface Props {
		monitor: BeszelNetworkMonitor;
	}

	let { monitor }: Props = $props();

	const title = $derived.by(() => {
		const parts: string[] = [];
		if (monitor.intervalSeconds) {
			parts.push(t('monitors.intervalTooltip', { seconds: monitor.intervalSeconds }));
		}
		if (monitor.ipVersion === 4 || monitor.ipVersion === 6) {
			parts.push(t('monitors.ipVersionTooltip', { version: monitor.ipVersion }));
		}
		if (monitor.protocol === 'http' && monitor.statusCodes) {
			parts.push(t('monitors.statusCodesTooltip', { codes: monitor.statusCodes }));
		}
		return parts.join(' / ') || undefined;
	});
</script>

<span class="mono muted" {title}>
	{monitor.protocol ?? '—'}{#if monitor.port}:{monitor.port}{/if}
</span>
