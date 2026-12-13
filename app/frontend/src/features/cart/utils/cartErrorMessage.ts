const messages: Record<string, string> = {
	quantity_limit: 'You cannot add more of this item.',
	out_of_stock: 'This item is out of stock.',
	cart_full: 'Your cart is full.',
};

export function cartErrorCode(error: unknown) {
	return (error as { data?: { error?: { code?: string } } } | undefined)?.data?.error?.code;
}

export function cartErrorMessage(error: unknown) {
	return messages[cartErrorCode(error) ?? ''] ?? 'Could not update the cart. Try again.';
}
