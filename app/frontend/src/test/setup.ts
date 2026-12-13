import '@testing-library/jest-dom/vitest';
import { cleanup } from '@testing-library/react';
import { afterEach, vi } from 'vitest';

// Node's Request rejects relative URLs such as "/healthz"; browsers resolve them.
const NodeRequest = Request;
globalThis.Request = class extends NodeRequest {
	constructor(input: RequestInfo | URL, init?: RequestInit) {
		super(typeof input === 'string' ? new URL(input, window.location.origin) : input, init);
	}
};

// jsdom has no modal dialogs.
HTMLDialogElement.prototype.showModal = function () {
	this.open = true;
};
HTMLDialogElement.prototype.close = function () {
	this.open = false;
	this.dispatchEvent(new Event('close'));
};

// No real sockets in tests; a test that needs messages stubs its own fake.
globalThis.WebSocket = class {
	close() {}
} as unknown as typeof WebSocket;

// Testing Library only cleans up by itself when Vitest globals are on.
afterEach(() => {
	cleanup();
	localStorage.clear();
	vi.unstubAllGlobals();
});
