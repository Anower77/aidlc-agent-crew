---
name: wireframe-html
description: Conventions for low-fidelity clickable wireframes in plain HTML, CSS, and JS. Used by ui-ux-designer only.
---

# wireframe-html

## Steps
### 1. Create the folder
```
design/
  index.html        # screen map, links to every screen
  styles.css        # shared styles
  app.js            # optional, tiny helpers (toggle states, fake navigation)
  screens.md        # screen list
  screens/
    <screen-name>.html
```

### 2. Write each screen file
- Filename: lowercase kebab-case, for example `ride-request.html`.
- First line inside `<body>`: `<!-- R-IDs: R-02, R-03 -->`.
- Link `../styles.css`. No external fonts, CDNs, or libraries.
- Container width 360px, centered. Grayscale only.
- Images are a gray box with a label: `<div class="ph">Map</div>`.
- Data is fake and hardcoded.
- Layout: header with title, main content, optional bottom navigation.
- Every form field has a visible label. Buttons are real `<button>` or `<a>`.

### 3. Add three states to each key screen
- `default`, `empty` (no data), and `error` (a failed action).
- Same file. Switch with a `data-state` attribute on a wrapper, toggled by `app.js`.
- Keep the JS under 20 lines.

### 4. Write `design/screens.md`
- One block per screen, then the flows.

### 5. Check
- Every UI-related R-ID is on at least one screen.
- Every screen is reachable from `index.html`.

## Format: screens.md
```
## Login
- File: screens/login.html
- Purpose: sign in
- R-IDs: R-01
- Key elements: email, password, submit, link to sign up

## Flows
- J-01: login -> home -> ride-request -> ride-status
```

## MUST
- Keep one screen per file.
- Give every R-ID a screen.

## NEVER
- Add a feature that is not in the PRD.
- Add persistence or real requests.
- Use color, external assets, or libraries.
