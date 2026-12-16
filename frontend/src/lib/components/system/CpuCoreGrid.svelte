<script lang="ts">
	import { formatPercent } from '#lib/utils/format.js';

	export interface CoreHistorySample {
		ts: number;
		cores: Array<number | null>;
	}

	interface Props {
		samples: CoreHistorySample[];
		coreCount: number;
		windowSeconds?: number;
		height?: number;
	}

	let { samples, coreCount, windowSeconds = 120, height = 320 }: Props = $props();

	const W = 200;
	const H = 64;

	const gridColsClass = $derived.by(() => {
		if (coreCount <= 1) return 'grid-cols-1';
		if (coreCount <= 4) return 'grid-cols-2';
		if (coreCount <= 16) return 'grid-cols-2 sm:grid-cols-4';
		return 'grid-cols-4 sm:grid-cols-8';
	});
	const compact = $derived(coreCount > 8);
	const needsScroll = $derived(coreCount > 48);

	const coreIndexes = $derived(Array.from({ length: coreCount }, (_, i) => i));
	const firstTs = $derived(samples.length > 0 ? samples[0].ts : 0);
	const latestTs = $derived(samples.length > 0 ? samples[samples.length - 1].ts : 0);
	const spanSec = $derived(Math.max(1, latestTs - firstTs));

	function buildPaths(coreIdx: number): { line: string; area: string; latest: number | null } {
		if (samples.length === 0) return { line: '', area: '', latest: null };

		const pts: Array<{ x: number; y: number }> = [];
		let latest: number | null = null;

		for (const sample of samples) {
			const val = sample.cores[coreIdx];
			if (val === null || val === undefined || Number.isNaN(val)) continue;
			latest = val;
			const clamped = Math.max(0, Math.min(100, val));
			const ratio = samples.length === 1 ? 0 : (sample.ts - firstTs) / spanSec;
			const x = Math.max(0, Math.min(W, ratio * W));
			const y = H - (clamped / 100) * H;
			pts.push({ x, y });
		}

		if (pts.length === 0) return { line: '', area: '', latest };
		if (pts.length === 1) {
			const p = pts[0];
			const x1 = Math.min(W, p.x + 2);
			const line = `M${p.x.toFixed(1)},${p.y.toFixed(1)} L${x1.toFixed(1)},${p.y.toFixed(1)}`;
			const area = `${line} L${x1.toFixed(1)},${H} L${p.x.toFixed(1)},${H} Z`;
			return { line, area, latest };
		}

		const line = pts
			.map((p, i) => `${i === 0 ? 'M' : 'L'}${p.x.toFixed(1)},${p.y.toFixed(1)}`)
			.join(' ');
		const first = pts[0];
		const last = pts[pts.length - 1];
		const area = `${line} L${last.x.toFixed(1)},${H} L${first.x.toFixed(1)},${H} Z`;
		return { line, area, latest };
	}
</script>

<div
	class="grid {gridColsClass} {compact ? 'gap-1.5' : 'gap-2'} {needsScroll
		? 'sidebar-scroll overflow-y-auto pr-0.5'
		: 'auto-rows-fr overflow-hidden'}"
	style="height: {height}px;"
>
	{#each coreIndexes as idx (idx)}
		{@const pathData = buildPaths(idx)}
		<div
			class="flex min-h-0 flex-col overflow-hidden rounded border border-line-subtle bg-surface/80 {needsScroll
				? 'h-16'
				: ''}"
		>
			<div
				class="flex shrink-0 items-center justify-between px-2 leading-none {compact
					? 'pt-1 pb-0.5 text-[10px]'
					: 'pt-1.5 pb-1 text-[11px]'}"
			>
				<span class="font-num text-ink-muted">C{idx}</span>
				<span class="font-num font-medium text-ink tabular-nums">
					{formatPercent(pathData.latest)}
				</span>
			</div>
			<div class="relative min-h-0 flex-1 px-1 pb-1">
				<svg
					viewBox="0 0 {W} {H}"
					preserveAspectRatio="none"
					class="block h-full w-full"
					aria-hidden="true"
				>
					<!-- Subtle Task Manager style grid -->
					<g stroke="currentColor" class="text-line-subtle" stroke-width="0.75" opacity="0.65">
						<line x1="0" y1={H * 0.25} x2={W} y2={H * 0.25} />
						<line x1="0" y1={H * 0.5} x2={W} y2={H * 0.5} />
						<line x1="0" y1={H * 0.75} x2={W} y2={H * 0.75} />
						<line x1={W * 0.25} y1="0" x2={W * 0.25} y2={H} />
						<line x1={W * 0.5} y1="0" x2={W * 0.5} y2={H} />
						<line x1={W * 0.75} y1="0" x2={W * 0.75} y2={H} />
					</g>
					{#if pathData.area}
						<path d={pathData.area} fill="rgba(82, 156, 202, 0.16)" />
					{/if}
					{#if pathData.line}
						<path
							d={pathData.line}
							fill="none"
							stroke="#529cca"
							stroke-width="1.5"
							vector-effect="non-scaling-stroke"
							stroke-linejoin="round"
							stroke-linecap="round"
						/>
					{/if}
				</svg>
			</div>
		</div>
	{/each}
</div>
