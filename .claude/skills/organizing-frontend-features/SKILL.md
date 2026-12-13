---
name: organizing-frontend-features
description: Use when creating a new folder under app/frontend/src/features, adding files to an existing one, deciding where a new component, hook or type belongs, or when code in one feature needs something from another feature.
---

# Organizing frontend features

## Overview

Each feature under `app/frontend/src/features/` is a closed box: outside code
imports it only through its `index.ts`, and it never imports another
feature directly. Cross-feature code lives in `app/frontend/src/shared/`.
This is the only layout app/frontend/src/features uses — this skill is the
place to record a new case, not a one-off decision to make again by hand.

## When to use

- Adding a new feature folder, or a new file to an existing one.
- Unsure whether something is "small" (stays flat) or "big" (split into
  subfolders).
- A component in feature A needs something from feature B (icon, hook, type).
- `src/features` has drifted and needs re-sorting.

Not for `app/shared/` (cross-app constants and design tokens shared with the
backend) or for `src/api/`, which holds only `base.ts`: the shared RTK Query
`createApi` and its helpers. Neither is a "feature".

## API endpoints

Each feature owns its endpoints in `features/<name>/api/<name>Api.ts`, added to
the base with `api.injectEndpoints`, next to their types and tests. Endpoints
and types that several features use (one product, the filter options) live in
`src/shared/api/`. A component folder that is not a feature keeps its API file
beside the component (`components/layout/healthApi.ts`).

## Core pattern

A small feature stays flat, one file per concern, plus `index.ts`:

```
features/categories/
  index.ts              # export { default as CategoriesMenu } from './CategoriesMenu';
  CategoriesMenu.tsx
  CategoriesMenu.test.tsx
  menu.ts
```

A big feature splits into only the subfolders it actually needs —
`api/`, `components/`, `hooks/`, `store/` (a Redux slice), `utils/`:

```
features/store/
  index.ts
  components/   # FilterSidebar, ProductCard, ProductGrid, ... + their tests
  hooks/         # useStoreParams + its test
  utils/         # formatPrice
```

`store` here also has `api/` for its endpoints, but no `store/` subfolder: it
owns no Redux slice — "only what's needed" means dropping subfolders a
feature doesn't use, not adding them pre-emptively.

`index.ts` exports exactly what outside code uses, and nothing else:

```ts
// features/store/index.ts
export { default as FilterSidebar } from './components/FilterSidebar';
export { default as ProductGrid } from './components/ProductGrid';
export { parseStoreParams, useStoreParams } from './hooks/useStoreParams';
// FilterGroup, FilterBlock, CountrySelect, PriceInput, formatPrice: internal only, not exported.
```

Outside code (pages, Header, other features' tests) imports only the barrel:

```ts
// good
import { FilterSidebar, useStoreParams } from '../features/store';
// bad — reaches past the barrel into the feature's internals
import FilterSidebar from '../features/store/components/FilterSidebar';
```

Files *inside* a feature import each other by direct relative path, never
through the feature's own `index.ts` — going through your own barrel risks a
circular import the moment something in `index.ts` is itself imported back.

## Shared code

The moment a second feature needs the same piece — an icon, a formatter, a
type — that piece moves to `src/shared/`, and both features import it from
there. A feature must never import a file from inside another feature's
folder.

```
src/shared/
  index.ts        # export { default as Chevron } from './Chevron';
  Chevron.tsx
```

## Quick reference

| Question | Answer |
|---|---|
| Does the feature fit in 3-5 files? | Keep it flat, just add `index.ts`. |
| Does it have UI, a hook, and a util that don't belong together? | Split into `components/`, `hooks/`, `utils/` (only the ones it needs). |
| Does it own an RTK Query slice or a Redux slice? | `api/` or `store/` subfolder respectively. |
| Is a file used only inside the feature? | Don't export it from `index.ts`. |
| Does feature A need something from feature B? | Move that thing to `src/shared/`; both import it from there. |
| Importing from inside your own feature? | Relative path to the file, not through `index.ts`. |
| Importing from outside the feature? | Only through that feature's `index.ts`. |

## Common mistakes

- **Shadowed barrel.** `src/shared.ts` (a file) and `src/shared/` (a folder)
  cannot coexist: a relative import of `'../shared'` resolves to the file
  before it looks inside the folder, so the folder's `index.ts` silently
  stops being reachable and `tsc` reports the import as missing, not
  shadowed. Before adding a `shared/` (or any barrel) folder, check `ls` for
  a same-named file next to it; fold the file's content in as one of the
  folder's modules instead of leaving both.
- **Re-exporting internals.** Don't export `FilterBlock`, `FilterGroup` or
  similar from `index.ts` just because they exist — only what code outside
  the feature actually imports.
- **Forgetting the external callers.** After moving a file, `grep` for the
  old relative path across `src/` (e.g. `features/store/useStoreParams`) —
  pages, other features' tests, and `features/*/api/*.test.ts` can all hold a stale
  path.
- **Verify after every restructure:** `npm run lint`, `npm run typecheck`,
  `npm test`, `npm run build`, all from `app/frontend/`. A pure file move
  should change none of their results.

## This skill evolves

This project's features will take shapes this skill hasn't seen yet. When
one does, add the new case here — a new subfolder kind, a new shared-code
rule, a new mistake caught in review — instead of solving it ad hoc and
leaving the next pass to rediscover it.
