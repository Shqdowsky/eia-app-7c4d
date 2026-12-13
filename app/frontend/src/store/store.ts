import { configureStore } from '@reduxjs/toolkit';
import { api } from '../api/api';
import { cartPanelSlice } from '../features/cart';

export function makeStore() {
	return configureStore({
		reducer: { [api.reducerPath]: api.reducer, [cartPanelSlice.name]: cartPanelSlice.reducer },
		middleware: (getDefaultMiddleware) => getDefaultMiddleware().concat(api.middleware),
	});
}
