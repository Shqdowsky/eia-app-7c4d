// Scans the page that is currently open in playwright-cli: DOM tree, boxes and key styles
// at two viewport widths. Run:  playwright-cli --raw run-code --filename=scan.js > scan.json
// shortcut: caps at 400 nodes per viewport and depth 9, raise MAX_NODES/MAX_DEPTH for huge pages.
async page => {
	const MAX_NODES = 400;
	const MAX_DEPTH = 9;
	const SKIP = new Set(['SCRIPT', 'STYLE', 'NOSCRIPT', 'SVG', 'PATH', 'LINK', 'META']);

	const scanAt = async (width, height) => {
		await page.setViewportSize({ width, height });
		await page.waitForTimeout(400);
		return page.evaluate(
			({ MAX_NODES, MAX_DEPTH, SKIP }) => {
				const skip = new Set(SKIP);
				const rows = [];
				const root = document.querySelector('main') || document.body;
				const walk = (el, depth, parentStyle) => {
					if (rows.length >= MAX_NODES || depth > MAX_DEPTH) return;
					if (skip.has(el.tagName.toUpperCase())) return;
					const r = el.getBoundingClientRect();
					if (r.width === 0 || r.height === 0) return;
					const cs = getComputedStyle(el);
					if (cs.display === 'none' || cs.visibility === 'hidden') return;
					const style = {};
					// layout props always matter; inherited ones only when they change
					if (cs.display !== 'block') style.display = cs.display;
					if (cs.display.includes('flex')) Object.assign(style, { dir: cs.flexDirection, gap: cs.gap, justify: cs.justifyContent, align: cs.alignItems });
					if (cs.display.includes('grid')) Object.assign(style, { cols: cs.gridTemplateColumns, gap: cs.gap });
					for (const k of ['fontSize', 'fontWeight', 'color', 'fontFamily']) {
						if (cs[k] !== parentStyle[k]) style[k] = cs[k];
					}
					if (cs.backgroundColor !== 'rgba(0, 0, 0, 0)') style.bg = cs.backgroundColor;
					if (cs.borderRadius !== '0px') style.radius = cs.borderRadius;
					if (cs.borderTopWidth !== '0px') style.border = `${cs.borderTopWidth} ${cs.borderTopStyle} ${cs.borderTopColor}`;
					if (cs.padding !== '0px') style.padding = cs.padding;
					const own = [...el.childNodes].filter(n => n.nodeType === 3).map(n => n.textContent.trim()).join(' ').slice(0, 60);
					rows.push({
						depth,
						tag: el.tagName.toLowerCase(),
						cls: (el.getAttribute('class') || '').split(/\s+/).filter(Boolean).slice(0, 3).join('.'),
						role: el.getAttribute('role') || undefined,
						text: own || undefined,
						box: [Math.round(r.x), Math.round(r.y + scrollY), Math.round(r.width), Math.round(r.height)],
						style,
					});
					const inherited = { fontSize: cs.fontSize, fontWeight: cs.fontWeight, color: cs.color, fontFamily: cs.fontFamily };
					for (const child of el.children) walk(child, depth + 1, inherited);
				};
				const body = getComputedStyle(document.body);
				walk(root, 0, { fontSize: body.fontSize, fontWeight: body.fontWeight, color: body.color, fontFamily: body.fontFamily });
				return rows;
			},
			{ MAX_NODES, MAX_DEPTH, SKIP: [...SKIP] },
		);
	};

	const out = { url: page.url(), title: await page.title() };
	out.desktop = await scanAt(1280, 900);
	out.mobile = await scanAt(390, 844);
	await page.setViewportSize({ width: 1280, height: 900 });
	return out;
}
