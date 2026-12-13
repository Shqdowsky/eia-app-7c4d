import type { Middleware } from '@reduxjs/toolkit';
import { api } from '../api/base';
import { authApi } from '../features/auth';
import { events } from '../shared/constants';

const FIRST_DELAY = 1000;
const MAX_DELAY = 30_000;

// Keeps a socket to /ws open while signed in. Messages only say what to read again.
export const socketMiddleware: Middleware = (store) => {
	const selectMe = authApi.endpoints.getMe.select();
	let wanted = false;
	let socket: WebSocket | null = null;
	let retry: ReturnType<typeof setTimeout> | undefined;
	let delay = FIRST_DELAY;

	// shortcut: an expired cookie makes the handshake fail and retry every 30 s until getMe
	// reports 401; refetch getMe after failures if sessions ever expire during a visit.
	function connect() {
		socket = new WebSocket(`${location.protocol === 'https:' ? 'wss' : 'ws'}://${location.host}/ws`);
		socket.onopen = () => {
			delay = FIRST_DELAY;
			// Messages are not resent, so anything may have changed while there was no connection.
			store.dispatch(api.util.invalidateTags(['Cart', 'Orders']));
		};
		socket.onmessage = ({ data }) => {
			const type = messageType(data);
			if (type === events.cartInvalidated) store.dispatch(api.util.invalidateTags(['Cart']));
			if (type === events.ordersInvalidated) store.dispatch(api.util.invalidateTags(['Orders']));
		};
		socket.onclose = () => {
			retry = setTimeout(connect, delay);
			delay = Math.min(delay * 2, MAX_DELAY);
		};
	}

	function disconnect() {
		clearTimeout(retry);
		delay = FIRST_DELAY;
		if (!socket) return;
		// Without this, closing would schedule a reconnect.
		socket.onopen = socket.onmessage = socket.onclose = null;
		socket.close();
		socket = null;
	}

	return (next) => (action) => {
		const result = next(action);
		const { data, error } = selectMe(store.getState() as Parameters<typeof selectMe>[0]);
		const signedIn = !!data && !(error && 'status' in error && error.status === 401);
		if (signedIn !== wanted) {
			wanted = signedIn;
			if (signedIn) connect();
			else disconnect();
		}
		return result;
	};
};

function messageType(data: unknown): unknown {
	try {
		return JSON.parse(String(data))?.type;
	} catch {
		return undefined;
	}
}
