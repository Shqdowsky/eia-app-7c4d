import { createSlice } from '@reduxjs/toolkit';

// Client-only UI state: the header's dropdown, and the pop-up any "Add to cart" button opens.
export const cartPanelSlice = createSlice({
	name: 'cartPanel',
	initialState: { open: false, added: false },
	reducers: {
		openCartPanel: (state) => {
			state.open = true;
		},
		closeCartPanel: (state) => {
			state.open = false;
		},
		openCartAdded: (state) => {
			state.added = true;
		},
		closeCartAdded: (state) => {
			state.added = false;
		},
	},
	selectors: { selectCartPanelOpen: (state) => state.open, selectCartAdded: (state) => state.added },
});

export const { openCartPanel, closeCartPanel, openCartAdded, closeCartAdded } = cartPanelSlice.actions;
export const { selectCartPanelOpen, selectCartAdded } = cartPanelSlice.selectors;
