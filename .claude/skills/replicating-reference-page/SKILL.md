---
name: replicating-reference-page
description: Use when the owner asks to make a page or block look like an official Eneba page (or any live reference site), says "looks bad, check how Eneba does it", or asks to match a layout, block positions or styles from a live page using only our own data.
---

# Replicating a reference page

## Why this exists

The product page took four rounds. The first version was built from the shape of our API, and the owner said it "looks bad". It only felt right once block **positions** matched Eneba's and every block was backed by data we really have. So: scan the reference first, compare with our data second, build third.

## Steps

1. **Scan** (reference page open in `playwright-cli`; set a scratchpad dir first, never write into the repo root):
   ```bash
   playwright-cli open <reference-url>
   playwright-cli --raw run-code --filename=<repo>/.claude/skills/replicating-reference-page/scripts/scan.js > <scratchpad>/scan.json
   playwright-cli screenshot --filename=<scratchpad>/ref-desktop.png
   playwright-cli resize 390 844 && playwright-cli screenshot --filename=<scratchpad>/ref-mobile.png
   ```
   `scan.json` holds, per viewport (1280 and 390 px): DOM tree depth, tag, classes, text, box `[x, y, w, h]` and key styles (layout, font, colors, radius, padding). Read it for **block order, column widths, gaps and type scale**, not for class names (Eneba's are hashed and change).
   - Do not click cookie banners on external sites (an auto-mode classifier blocks it). Scan around them.
   - If the user's description is cut off mid-sentence, ask for the rest before scanning.
2. **Write the block map** in the scratchpad: each top-level block, its column and row, and its size. Example: `cover 200px | info 1fr | price card 350px`, offers list below.
3. **Gap table.** For every block or field, compare with `api/openapi.yaml` and a real response (or the mock):

   | Element | Our data | Action |
   |---|---|---|
   | name, price, platform | yes | build |
   | discount %, cashback, countdown, watchers, reviews | no | drop, placeholder, or ask team-lead for a backend field |
   | needs a rule the backend only has in code (e.g. country → region) | partly | build, and flag the duplication to the team-lead |

   Nothing is hardcoded that a backend module should return.
4. **Stop and discuss when the table has any `no` or `partly` row.** Show the owner the table and options (drop / placeholder / backend change) and wait. If every row is `yes`, say so in one line and build.
5. **Build** using our tokens (`app/shared/styles/tokens.css`) and the `organizing-frontend-features` skill. Do not copy Eneba images, logos or text, unless the owner explicitly asks. Then record the override for the team-lead.
6. **Compare.** Screenshot our page at 1280 and 390 px with the same commands and set it next to the reference. Check block order and column widths first, spacing and type second. No live backend? Use `playwright-cli route "**/api/..." --body=...` fixtures.
7. Run lint, typecheck, tests and build. Update `status/frontend.md`.

## Common mistakes

- Building from the API's field order instead of the reference's block order.
- Adding blocks we have no data for (fake discount, fake reviews) so the page "looks complete".
- Copying hashed class names. Copy the structure, not the names.
- Leaving screenshots or JSON in the repo root. Use the scratchpad.

## This skill evolves

Add new cases here as they come up: new gaps in the table, a better scan field, a different reference site. Keep `scripts/scan.js` small; its caps (400 nodes, depth 9) are noted in the file.

## Learned from the search bar (2026-12-11)

- `scan.js` walks `<main>` (or `<body>` if there is none), so a header or an open dropdown is outside it. For those, run a small `run-code` script that dumps the subtree around the element (the input's form, the `[role=listbox]` parent) and read boxes from that.
- Our Tailwind spacing unit is 5px, not 4px (`h-14` is 70px, `px-5` is 20px... check `--spacing` in `tokens.css`). Convert the reference's pixel boxes with that unit, or use arbitrary values such as `h-[3.5625rem]`, and re-measure our boxes with `getBoundingClientRect` after building.
- On the live site a loaded page may still show a spinner: wait, then screenshot.
- Dropdowns are a state to scan too: open them (focus, type) before scanning.
