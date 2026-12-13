import { createSlice } from '@reduxjs/toolkit';

// Client-only UI state: the header and the product page both open the panel.
export const cartPanelSlice = createSlice({
	name: 'cartPanel',
	initialState: { open: false },
	reducers: {
		openCartPanel: (state) => {
			state.open = true;
		},
		closeCartPanel: (state) => {
			state.open = false;
		},
	},
	selectors: { selectCartPanelOpen: (state) => state.open },
});

export const { openCartPanel, closeCartPanel } = cartPanelSlice.actions;
export const { selectCartPanelOpen } = cartPanelSlice.selectors;
