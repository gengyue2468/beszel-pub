<script lang="ts">
	import flags from './country-flags.json';

	let { name }: { name: string } = $props();

	const match = $derived(name.match(/^([\u{1F1E6}-\u{1F1FF}]{2})/u));
	const code = $derived(
		match
			? Array.from(match[1], (char) =>
					String.fromCharCode(char.codePointAt(0)! - 0x1f1e6 + 97)
				).join('')
			: ''
	);
	const flag = $derived((flags as Record<string, number[]>)[code]);
</script>

{#if match && flag}
	<span
		class="server-flag"
		role="img"
		aria-label={match[1]}
		style:--flag-x="{flag[0]}px"
		style:--flag-y="{flag[1]}px"
		style:--flag-width="{flag[2]}px"
		style:--flag-height="{flag[3]}px"
	></span>{name.slice(match[1].length)}
{:else}
	{name}
{/if}
