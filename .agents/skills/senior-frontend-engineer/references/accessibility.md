# Accessibility Standards

Use this guide during every UI implementation—accessibility is a baseline quality requirement built in from the start, never a cosmetic pass added at the end.

## 1. Core Approach (WCAG & Semantic HTML First)

- Target **WCAG 2.1/2.2 Level AA** compliance as the practical baseline.
- **Always prefer native semantic HTML before ARIA**:
  - Use `<button type="button">` for actions, `<a href="...">` for navigation, `<header>`, `<nav>`, `<main>`, `<section>`, `<aside>`, `<footer>`, `<table>`/`<thead>`/`<tbody>`/`<th scope>`, and `<label for="...">`.
  - Never attach click handlers to `<div>` or `<span>` as substitutes for `<button>` or `<a>`.
  - Remember the first rule of ARIA: no ARIA is better than bad or redundant ARIA. Add ARIA attributes only when native HTML cannot express the widget semantics or dynamic state (e.g., `aria-expanded`, `aria-controls`, `aria-live`, custom combobox/tabs).

## 2. Essential Accessibility Checklist

### Keyboard Navigation & Focus Management
- Every interactive control must be reachable and operable via keyboard alone (`Tab`, `Shift+Tab`, `Enter`, `Space`, `Escape`, and arrow keys for composite widgets like tabs/menus/radiogroups).
- Preserve a logical DOM and tab order—avoid positive `tabindex` values (`tabindex="1"`, etc.).
- Maintain clear, high-contrast `:focus-visible` outlines on all interactive elements (never `outline: none` without an accessible replacement).
- Manage focus intentionally on dynamic changes:
  - **Dialogs / Modals / Drawers**: Move focus into the dialog on open, trap focus inside while open, close on `Escape` (unless explicitly blocked), and **restore focus to the trigger element** on close.
  - **Route / View changes & deletions**: Ensure focus does not get stranded on removed DOM elements.
  - Provide a "Skip to main content" link on multi-link navigation shells.

### Screen Reader Compatibility & Live Regions
- Maintain a clean heading hierarchy (`<h1>`–`<h6>`) without skipping levels arbitrarily.
- Provide descriptive accessible names for icon-only buttons (`aria-label` or visually hidden text) and meaningful regions (`aria-label` / `aria-labelledby` when multiple `<nav>` or `<section>` landmarks exist).
- Announce asynchronous status updates, toast notifications, and inline error summaries using `aria-live="polite"` (or `role="alert"` / `aria-live="assertive"` only for urgent failures).
- Ensure decorative icons and spacers use `aria-hidden="true"` so screen readers do not announce noise.

### Forms & Validation Feedback
- Associate every form control with a visible `<label>` (placeholder text is **not** a label).
- Group related controls (`radio`, `checkbox`, address fields) with `<fieldset>` and `<legend>`.
- Link helper text and error messages programmatically via `aria-describedby`, and mark invalid fields with `aria-invalid="true"`.
- Never rely on color alone to indicate required fields or errors—pair color with text, icons, or clear labels.

### Color Contrast, Media & Motion
- Meet contrast ratios: at least **4.5:1** for normal text and **3:1** for large text, UI components, and focus indicators.
- Provide concise, context-appropriate `alt` text for meaningful images, and empty `alt=""` for purely decorative images.
- Ensure text remains readable and layouts stay functional up to **200% browser zoom** and user font-size scaling.
- Respect `prefers-reduced-motion: reduce` across CSS transitions, animations, and auto-playing media; avoid auto-playing audio/video or provide explicit pause controls.
