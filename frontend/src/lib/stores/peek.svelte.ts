class SidePeekStore {
	open = $state(false);
	systemId = $state<string | null>(null);

	openSystem(systemId: string) {
		this.systemId = systemId;
		this.open = true;
	}

	close() {
		this.open = false;
	}
}

export const sidePeek = new SidePeekStore();
