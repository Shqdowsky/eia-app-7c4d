# Design notes

Values observed on eneba.com (home, store listing, product page) at 1440 px and 390 px wide, on 2026-12-10. Besides style values, the logo (`app/frontend/src/assets/eneba-logo.svg`), favicon and touch icon (`app/frontend/public/`) were taken from `static.eneba.games`, at the owner's request. Apart from the 404 page, no text was copied.

The tokens live in `app/shared/styles/tokens.css`. If you change a value, change both files.

## Colors

| Token | Value | Tailwind | Used for |
|---|---|---|---|
| `--color-page` | `#4618ac` | `bg-page` | Page and header background |
| `--color-surface` | `#5825cc` | `bg-surface` | Filter groups, offer box |
| `--color-surface-deep` | `#351183` | `bg-surface-deep` | Popovers, footer, chips |
| `--color-card` | `#1f0a4d` | `bg-card` | Product card background |
| `--color-line` | `#3c1395` | `border-line` | Dividers |
| `--color-fg` | `#ffffff` | `text-fg` | Main text |
| `--color-fg-secondary` | `#dcd8e6` | `text-fg-secondary` | Secondary text |
| `--color-fg-muted` | `#b3aac9` | `text-fg-muted` | Old price, hints |
| `--color-accent` | `#fad318` | `bg-accent`, `text-accent` | Primary buttons, text links, focus ring |
| `--color-on-accent` | `#000000` | `text-on-accent` | Text on yellow |
| `--color-badge` | `#63e3c2` | `bg-badge`, `border-badge` | Cashback badge, card border |
| `--color-region` | `#23c299` | `text-region` | Region label ("GLOBAL") |
| `--color-discount` | `#84e916` | `text-discount` | Discount percent, cashback amount |
| `--color-danger` | `#eb002e` | `bg-danger` | Alerts |

Contrast: `fg-muted` on `surface` is about 3.7:1, below 4.5:1 for small text. Use `fg-secondary` on `surface`.

## Typography

Eneba uses **Metropolis** (public domain). It is bundled from the `@fontsource/metropolis` package at weights 400, 600, 700 and 800. `--font-sans` is `Metropolis, Montserrat, 'Segoe UI', system-ui, Arial, sans-serif`; the later fonts are fallbacks.

Weights: 400 body, 600 controls, 700 headings, 800 prices and buttons.

| Token | Size | Line height | Used for |
|---|---|---|---|
| `--text-2xs` | 10 px | 1 | Tiny counters |
| `--text-xs` | 12 px | 1.5 | Card meta |
| `--text-sm` | 14 px | 1.5 | Card title, filter options |
| `--text-base` | 16 px | 1.5 | Body, nav, filter headers |
| `--text-lg` | 18 px | 1.25 | Section heading on product page |
| `--text-xl` | 20 px | 1.25 | Small headings |
| `--text-2xl` | 22 px | 1 | Card price |
| `--text-3xl` | 26 px | 1.25 | Product title (desktop) |
| `--text-4xl` | 30 px | 1.25 | Page heading (desktop; 24 px on mobile) |
| `--text-5xl` | 32 px | 1 | Offer box price |

## Spacing

Eneba works on a 5 px rhythm, so `--spacing` (the Tailwind step) is 5 px: `p-1` = 5 px, `p-4` = 20 px, `h-10` = 50 px.

| Token | Value |
|---|---|
| `--space-1` | 5 px |
| `--space-2` | 10 px |
| `--space-3` | 15 px |
| `--space-4` | 20 px |
| `--space-6` | 30 px |
| `--space-8` | 40 px |

## Radii and shadows

Cards, buttons and fields are square. Only small items are rounded.

| Token | Value | Used for |
|---|---|---|
| `--radius-sm` | 3 px | Checkboxes, small boxes |
| `--radius-md` | 10 px | Gift card tiles |
| `--radius-pill` | full | Filter chips, outline badges |
| `--shadow-field` | `inset 0 1px 3px 0 #1f0a4d` | Text inputs |
| `--shadow-dropdown` | `0 4px 4px 0 rgb(0 0 0 / 0.25)` | Dropdowns |
| `--shadow-panel` | `0 0 15px 0 rgb(0 0 0 / 0.4)` | Floating panels |

## Layout

| Token | Value |
|---|---|
| `--container-page` | 1240 px (1200 px of content plus a 20 px gutter each side), `max-w-page` |
| `--header-height` | 56 px; 97 px from 1024 px wide |

## Components

**404 page.** "Highscore! 404" at 61 px / 800 (37 px on mobile), one line of 21 px text (18 px), a 220 × 35 px white-outlined "Continue browsing" button, then the ghost artwork (1044 px wide, hidden under 1024 px) over a faint pixel-art background that also covers the header. The text and both images (`app/frontend/src/assets/not-found-*.png`) are Eneba's, at the owner's request.

**Header.** Logo about 155 × 48 px on desktop (30 px high on mobile). Desktop: logo, a wide search field with a 1 px white border (about 530 × 55 px), language and currency, wishlist, cart, sign in. Below it a 50 px category strip, darkened with 25 % black. Mobile (390 px): one 56 px row with a menu button, logo and icon buttons.

**Buttons.** About 35 px high, square, 15 px text at weight 800. Primary: yellow with black text. Secondary: transparent with a 1 px white border.

**Product card.** About 222 px wide with 20 px gaps, `card` background, 1 px `badge` border, portrait cover. Under the cover: platform strip, title (2 lines), region in `region` color, "From" with the struck-through old price and discount, price at 22 px / 800, cashback in `discount` color. Mobile: a horizontal row with a small cover on the left and an add-to-cart button on the right.

**Filter sidebar.** 220 px wide. Each group is a `surface` block with a 2 px `page`-colored divider and a 16 px / 800 header; an arrow on the right hides or opens it, with a yellow round badge for the number of checked values. Checkboxes are 20 px with a 2 px 70 % white border and 3 px radius, yellow with a dark tick when checked; 14 px / 600 labels, 70 % white counts, and a yellow "N more" link under long lists. Country is a dropdown: a 40 px sunken field with a `surface-deep` list (175 px high, 40 px rows, 12 px / 600). Price is two sunken 40 px fields with a dash between them. Active filters show as pill chips above the grid, with a yellow "Clear all". Mobile: the sidebar is replaced by a "Sort and filter" pill button.

**Price and badges.** Price: weight 800, white. Old price: `fg-muted`, struck through. Discount: `discount`. Cashback badge: `badge` background with dark text, over the cover. Offer box (product page): `surface` panel, 350 px wide, with a 32 px price, a full-width yellow button and a square add-to-cart button. Mobile: the offer box is full width under the title.
