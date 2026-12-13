import { configureStore } from '@reduxjs/toolkit';
import { api } from '../api/base';
import { cartPanelSlice } from '../features/cart';
import { socketMiddleware } from './socketMiddleware';

export function makeStore() {
	return configureStore({
		reducer: { [api.reducerPath]: api.reducer, [cartPanelSlice.name]: cartPanelSlice.reducer },
		middleware: (getDefaultMiddleware) => getDefaultMiddleware().concat(api.middleware, socketMiddleware),
	});
}
