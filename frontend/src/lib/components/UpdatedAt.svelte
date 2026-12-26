<script lang="ts">
	import { beszelStore, formatHktDateTime, formatHktTime, t } from '#lib';

	let { value }: { value?: string | null } = $props();
	const timestamp = $derived(Date.parse(value ?? beszelStore.lastUpdatedAt ?? ''));
</script>

{#if Number.isFinite(timestamp)}
	<span
		class="updated-at"
		title={formatHktDateTime(Math.floor(timestamp / 1000), { seconds: true })}
	>
		{t('layout.updatedAt')}
		{formatHktTime(Math.floor(timestamp / 1000))}
	</span>
{/if}
