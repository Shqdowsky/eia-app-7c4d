import { useEffect, useId, useRef, useState } from 'react';
import { Link, useLocation } from 'react-router';
import { useLogoutMutation } from './api/authApi';
import { Chevron } from '../../shared';
import { useUser } from './useUser';

const BUTTON = 'flex h-7 items-center justify-center text-[0.9375rem] font-extrabold';
const ITEM = 'block w-full cursor-pointer px-4 py-2 text-left hover:text-accent';

export default function AccountMenu() {
	const { user, isLoading } = useUser();
	const { pathname, search } = useLocation();
	const [open, setOpen] = useState(false);
	const [logout, { isLoading: loggingOut, isError }] = useLogoutMutation();
	const root = useRef<HTMLDivElement>(null);
	const button = useRef<HTMLButtonElement>(null);
	const menuId = useId();

	useEffect(() => {
		if (!open) return;
		function onPointerDown(event: PointerEvent) {
			if (!root.current?.contains(event.target as Node)) setOpen(false);
		}
		function onKeyDown(event: KeyboardEvent) {
			if (event.key !== 'Escape') return;
			setOpen(false);
			button.current?.focus();
		}
		document.addEventListener('pointerdown', onPointerDown);
		document.addEventListener('keydown', onKeyDown);
		return () => {
			document.removeEventListener('pointerdown', onPointerDown);
			document.removeEventListener('keydown', onKeyDown);
		};
	}, [open]);

	if (isLoading) return null;

	const query = `?${new URLSearchParams({ ref: pathname + search })}`;
	const icon = (
		<svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" className="size-[1.5625rem] shrink-0">
			<circle cx="12" cy="7" r="4.5" />
			<path d="M3.5 22c0-5 3.8-8 8.5-8s8.5 3 8.5 8" />
		</svg>
	);

	// Signed out, desktop shows the two links in the header; mobile keeps them behind the icon.
	return (
		<div ref={root} className="relative flex items-center">
			{!user && (
				<div className="hidden items-center whitespace-nowrap text-sm font-semibold lg:flex">
					{icon}
					<Link to={`/login${query}`} className="py-2 pr-1 pl-2 hover:text-accent">
						Log in
					</Link>
					<span aria-hidden="true">|</span>
					<Link to={`/register${query}`} className="py-2 pl-1 hover:text-accent">
						Register
					</Link>
				</div>
			)}
			<button
				ref={button}
				type="button"
				aria-label={user ? `Account: ${user.email}` : 'Account'}
				aria-expanded={open}
				aria-controls={open ? menuId : undefined}
				onClick={() => setOpen(!open)}
				className={`flex h-10 min-w-10 cursor-pointer items-center justify-center gap-2 text-sm font-semibold hover:text-accent ${user ? '' : 'lg:hidden'}`}
			>
				{icon}
				{user && (
					<>
						<span className="hidden max-w-48 truncate lg:block">{user.email}</span>
						<Chevron className={`hidden lg:block ${open ? '' : 'rotate-180'}`} />
					</>
				)}
			</button>
			{open && !user && (
				<div id={menuId} className="absolute top-full right-0 z-30 flex w-60 flex-col gap-2 bg-surface-deep p-4 shadow-panel lg:hidden">
					<Link to={`/login${query}`} className={`${BUTTON} border border-fg hover:bg-fg/10`}>
						Log in
					</Link>
					<Link to={`/register${query}`} className={`${BUTTON} bg-accent text-on-accent`}>
						Register
					</Link>
				</div>
			)}
			{open && user && (
				<div id={menuId} className="absolute top-full right-0 z-30 w-56 bg-surface-deep py-2 shadow-panel">
					<p className="truncate border-b border-line px-4 pb-2 text-sm text-fg-secondary">{user.email}</p>
					<ul className="font-semibold">
						<li>
							<Link to="/orders" onClick={() => setOpen(false)} className={ITEM}>
								My orders
							</Link>
						</li>
						<li>
							<button type="button" disabled={loggingOut} onClick={() => void logout().then((result) => !result.error && setOpen(false))} className={ITEM}>
								Log out
							</button>
						</li>
					</ul>
					{isError && (
						<p role="alert" className="mx-4 bg-danger px-2 py-1 text-sm">
							Could not log out. Try again.
						</p>
					)}
				</div>
			)}
		</div>
	);
}
