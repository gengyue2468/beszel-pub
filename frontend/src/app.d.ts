// See https://svelte.dev/docs/kit/types#app.d.ts
// for information about these interfaces
declare global {
	interface ImportMetaEnv {
		readonly VITE_BESZEL_API_BASE?: string;
	}

	namespace App {
		interface Error {
			message: string;
			code?: string;
			status?: number;
		}
	}
}

export {};
