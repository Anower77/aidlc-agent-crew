---
name: wireframe-html
description: Conventions for low-fidelity clickable wireframes in plain HTML/CSS/JS. Used by ui-ux-designer only.
---

# wireframe-html

## Folder
```
design/
  index.html        # screen map, links to every screen
  styles.css        # shared styles
  app.js            # optional, tiny helpers (toggle states, fake nav)
  screens.md        # screen table
  screens/
    <screen-name>.html
```

## Screen file rules
- Filename: lowercase kebab-case, e.g. `ride-request.html`.
- First line inside `<body>`: `<!-- R-IDs: R-02, R-03 -->`.
- Link `../styles.css`. No external fonts, CDNs, or libraries.
- Container width 360px, centered. Grayscale only.
- Images: gray box with a label, e.g. `<div class="ph">Map</div>`.
- Fake data, hardcoded.
- Standard elements: header with title, main content, optional bottom nav.
- Each form field has a visible label. Buttons use real `<button>` or `<a>`.

## States
For each key screen, show three states in the same file, switchable by a query param or tabs:
- `default`
- `empty` (no data)
- `error` (failed action)

Implementation: a small `data-state` attribute on a wrapper, toggled by `app.js`. Keep it under 20 lines of JS.

## screens.md format
```markdown
| Screen | File | Purpose | R-IDs | Key elements |
|--------|------|---------|-------|--------------|
| Login | screens/login.html | Sign in | R-01 | email, password, submit, link to sign up |

## Flows
- J-01: login -> home -> ride-request -> ride-status
```

## Rules
- Every UI-related R-ID appears in at least one screen.
- Every screen is reachable from `index.html`.
- Do not add features missing from the PRD. Report gaps to product-owner via `handoff-report`.
- No persistence, no real requests.
