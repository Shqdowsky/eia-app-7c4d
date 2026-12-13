import { useParams } from 'react-router';
import { useGetOrderQuery } from '../api/api';
import { LightPage, OrderDetails, OrderState } from '../features/orders';

export default function OrderPage() {
	const { id = '' } = useParams();
	const { currentData: order, error, refetch } = useGetOrderQuery(id);

	return (
		<LightPage>
			<h1 className="sr-only">Order {id}</h1>
			{order ? <OrderDetails order={order} /> : <OrderState error={error} onRetry={() => void refetch()} />}
		</LightPage>
	);
}
