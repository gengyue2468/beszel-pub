import { createJSONStorage, persist } from 'zustand/middleware';
import { createStore } from 'zustand/vanilla';
import { detectBrowserLocale, type Locale } from '../config/locales/index.js';
import { siteConfig, type ThemeMode } from '../config/site.js';
import type { SidebarSortDir, SidebarSortField } from '../utils/navigation.js';
import type { ChartRangeId } from '../utils/system-detail.js';

export type CpuViewMode = 'overall' | 'cores';
export type { SidebarSortDir, SidebarSortField, Locale, ThemeMode, ChartRangeId };

export interface AppPersistedState {
	theme: ThemeMode;
	locale: Locale;
	fullWidth: boolean;
	sidebarOpen: boolean;
	sidebarSortField: SidebarSortField;
	sidebarSortDir: SidebarSortDir;
	collapsedGroups: Record<string, boolean>;
	preferredRange: ChartRangeId;
	cpuViewMode: CpuViewMode;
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
	setCpuViewMode: (next: CpuViewMode) => void;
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
			cpuViewMode: 'overall',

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
			setCpuViewMode: (next) => set({ cpuViewMode: next })
		}),
		{
			name: APP_STORAGE_KEY,
			version: 5,
			migrate: (persisted) => {
				const state = (persisted ?? {}) as Partial<AppPersistedState>;
				return {
					...state,
					locale: state.locale ?? detectBrowserLocale(),
					preferredRange: state.preferredRange ?? 'live',
					cpuViewMode: state.cpuViewMode ?? 'overall'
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
				cpuViewMode: state.cpuViewMode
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
	}
}

export const appState = new ReactiveAppState();
