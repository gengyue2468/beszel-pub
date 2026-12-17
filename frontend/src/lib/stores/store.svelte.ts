import { createJSONStorage, persist } from 'zustand/middleware';
import { createStore } from 'zustand/vanilla';
import type { BeszelStatsType } from '../api/beszel.js';
import { detectBrowserLocale, type Locale } from '../config/locales/index.js';
import { siteConfig, type ThemeMode } from '../config/site.js';
import type { SidebarSortDir, SidebarSortField } from '../utils/navigation.js';
import type { ChartMetricId, ChartRangeId, YScaleMode } from '../utils/system-detail.js';

export type CpuViewMode = 'overall' | 'cores';
export type {
	SidebarSortDir,
	SidebarSortField,
	Locale,
	ThemeMode,
	ChartMetricId,
	ChartRangeId,
	YScaleMode,
	BeszelStatsType
};

export interface AppPersistedState {
	theme: ThemeMode;
	locale: Locale;
	fullWidth: boolean;
	sidebarOpen: boolean;
	sidebarSortField: SidebarSortField;
	sidebarSortDir: SidebarSortDir;
	collapsedGroups: Record<string, boolean>;
	preferredRange: ChartRangeId;
	preferredMetric: ChartMetricId;
	preferredYScale: YScaleMode;
	cpuViewMode: CpuViewMode;
	tableSortField: SidebarSortField;
	tableSortDir: SidebarSortDir;
	preferredOs: string;
	previewRange: BeszelStatsType;
	monitorRange: BeszelStatsType;
}

export interface AppStoreState extends AppPersistedState {
	setTheme: (next: ThemeMode) => void;
	setLocale: (next: Locale) => void;
	setFullWidth: (next: boolean) => void;
	toggleFullWidth: () => void;
	setSidebarOpen: (next: boolean) => void;
	toggleSidebarOpen: () => void;
	setSidebarSort: (field: SidebarSortField, dir: SidebarSortDir) => void;
	toggleGroupCollapsed: (groupId: string) => void;
	setPreferredRange: (next: ChartRangeId) => void;
	setPreferredMetric: (next: ChartMetricId) => void;
	setPreferredYScale: (next: YScaleMode) => void;
	setCpuViewMode: (next: CpuViewMode) => void;
	setTableSort: (field: SidebarSortField, dir: SidebarSortDir) => void;
	setPreferredOs: (next: string) => void;
	setPreviewRange: (next: BeszelStatsType) => void;
	setMonitorRange: (next: BeszelStatsType) => void;
}

export const APP_STORAGE_KEY = 'beszel:state';

const memoryStorage: Storage = {
	length: 0,
	clear() {},
	getItem() {
		return null;
	},
	key() {
		return null;
	},
	removeItem() {},
	setItem() {}
};

export const appStore = createStore<AppStoreState>()(
	persist(
		(set) => ({
			theme: siteConfig.defaults.theme,
			locale: detectBrowserLocale(),
			fullWidth: false,
			sidebarOpen: true,
			sidebarSortField: 'name',
			sidebarSortDir: 'asc',
			collapsedGroups: {},
			preferredRange: 'live',
			preferredMetric: 'cpu',
			preferredYScale: 'zero',
			cpuViewMode: 'overall',
			tableSortField: 'name',
			tableSortDir: 'asc',
			preferredOs: '__all__',
			previewRange: '1m',
			monitorRange: '1m',

			setTheme: (next) => set({ theme: next }),
			setLocale: (next) => set({ locale: next }),
			setFullWidth: (next) => set({ fullWidth: next }),
			toggleFullWidth: () => set((s) => ({ fullWidth: !s.fullWidth })),
			setSidebarOpen: (next) => set({ sidebarOpen: next }),
			toggleSidebarOpen: () => set((s) => ({ sidebarOpen: !s.sidebarOpen })),
			setSidebarSort: (field, dir) => set({ sidebarSortField: field, sidebarSortDir: dir }),
			toggleGroupCollapsed: (groupId) =>
				set((s) => ({
					collapsedGroups: {
						...s.collapsedGroups,
						[groupId]: !s.collapsedGroups[groupId]
					}
				})),
			setPreferredRange: (next) => set({ preferredRange: next }),
			setPreferredMetric: (next) => set({ preferredMetric: next }),
			setPreferredYScale: (next) => set({ preferredYScale: next }),
			setCpuViewMode: (next) => set({ cpuViewMode: next }),
			setTableSort: (field, dir) => set({ tableSortField: field, tableSortDir: dir }),
			setPreferredOs: (next) => set({ preferredOs: next }),
			setPreviewRange: (next) => set({ previewRange: next }),
			setMonitorRange: (next) => set({ monitorRange: next })
		}),
		{
			name: APP_STORAGE_KEY,
			version: 7,
			migrate: (persisted) => {
				const state = (persisted ?? {}) as Partial<AppPersistedState>;
				return {
					...state,
					locale: state.locale ?? detectBrowserLocale(),
					preferredRange: state.preferredRange ?? 'live',
					preferredMetric: state.preferredMetric ?? 'cpu',
					preferredYScale: state.preferredYScale ?? 'zero',
					cpuViewMode: state.cpuViewMode ?? 'overall',
					tableSortField: state.tableSortField ?? 'name',
					tableSortDir: state.tableSortDir ?? 'asc',
					preferredOs: state.preferredOs ?? '__all__',
					previewRange: state.previewRange ?? '1m',
					monitorRange: state.monitorRange ?? '1m'
				};
			},
			storage: createJSONStorage(() =>
				typeof window !== 'undefined' ? window.localStorage : memoryStorage
			),
			partialize: (state): AppPersistedState => ({
				theme: state.theme,
				locale: state.locale,
				fullWidth: state.fullWidth,
				sidebarOpen: state.sidebarOpen,
				sidebarSortField: state.sidebarSortField,
				sidebarSortDir: state.sidebarSortDir,
				collapsedGroups: state.collapsedGroups,
				preferredRange: state.preferredRange,
				preferredMetric: state.preferredMetric,
				preferredYScale: state.preferredYScale,
				cpuViewMode: state.cpuViewMode,
				tableSortField: state.tableSortField,
				tableSortDir: state.tableSortDir,
				preferredOs: state.preferredOs,
				previewRange: state.previewRange,
				monitorRange: state.monitorRange
			})
		}
	)
);

class ReactiveAppState {
	state = $state<AppStoreState>(appStore.getState());

	constructor() {
		appStore.subscribe((next) => {
			this.state = next;
		});

		if (typeof window !== 'undefined') {
			window.addEventListener('storage', (event) => {
				if (event.key === APP_STORAGE_KEY) {
					void appStore.persist.rehydrate();
				}
			});
		}
	}
}

export const appState = new ReactiveAppState();
