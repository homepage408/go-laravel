# Frontend Design, Motion, Responsiveness, and SEO

Use this guide when designing new pages or flows, refining visual hierarchy, implementing motion, ensuring responsive cross-browser behavior, or configuring metadata and SEO.

## 1. Core Design Philosophy

**Minimalist, elegant, lightweight, intentional, and product-oriented.**

Prioritize usability, clarity, and visual hierarchy over decorative complexity. Minimalism does **not** mean stripping away essential information, controls, or context—it means every visual element earns its place.

### Visual Principles
- Use whitespace intentionally to group related content and give primary actions room to breathe.
- Maintain consistent spacing, typography scale, and grid/alignment across all pages and components.
- Establish an unmistakable visual hierarchy (primary vs. secondary vs. tertiary information and actions).
- Use color purposefully and consistently (status, focus, hierarchy, brand)—not as arbitrary decoration.
- Prefer clean, well-composed layouts over heavy visual containers.
- Apply borders, shadows, and surface backgrounds only when they clarify structure or elevation.
- Follow the existing brand identity and design system whenever present; **never invent a new design system** if the project already has one.
- Keep design language coherent across pages, modals, forms, and empty/error states.

### Anti-AI-Slop Rules
Actively avoid generic AI-generated visual clichés. Do **not** automatically introduce:
- Excessive gradients or gradient backgrounds.
- Unnecessary glassmorphism, backdrop blurs, or glowing/neon effects.
- Decorative elements without functional or structural purpose.
- Excessive cards, badges, pills, tags, and drop shadows wrapping simple text.
- Repetitive uniform layouts where every section uses the exact same card grid.
- Arbitrary icons or stock-style illustrations next to every heading or bullet.
- Unnecessary animations or micro-interactions that distract from reading/acting.
- Generic SaaS dashboard templates unrelated to the actual product workflow.
- Visual filler added merely to occupy empty space.

Do not apply the same visual template to every project. Let the product domain, user workflow, and existing brand dictate the UI.

### 6-Step Design Decision Process
Before building or redesigning a page, explicitly answer:
1. **Purpose**: What problem does this page or view solve?
2. **User**: Who is using it, in what context (frequency, urgency, device)?
3. **Primary action**: What is the single most important action or task?
4. **Visual priority**: What data or controls must be scannable first, second, and third?
5. **Existing conventions**: Which layout, token, and component patterns already exist in the project?
6. **Necessary elements**: Which visual elements are genuinely required—and what can be simplified or omitted?

## 2. Motion and Interaction

Motion must be **subtle, purposeful, and lightweight**—guiding attention and confirming state transitions without slowing down the user.

### Appropriate Uses
- Subtle page or view entrance transitions.
- Carefully controlled scroll-reveal only when it aids orientation without hiding critical above-the-fold content.
- Natural modal, drawer, popover, and dropdown open/close transitions.
- Immediate, crisp interaction feedback (hover, active press, toggle, validation state).
- Lightweight loading, skeleton, and async transition states.
- Unobtrusive navigation transitions (e.g., View Transitions API or framework router transitions) when supported.

### Motion Requirements
- **Always respect `prefers-reduced-motion: reduce`**: disable or simplify non-essential transforms/animations cleanly.
- Prefer CSS transitions/animations and native browser capabilities before adding JavaScript animation code.
- Introduce animation libraries only when justified by complex, product-critical requirements—never solely for decorative flair.
- Avoid excessive animations and expensive scroll event listeners (prefer `IntersectionObserver` or CSS when scroll-linked behavior is genuinely needed).
- Keep durations and easing curves consistent across the interface (typically short, snappy transitions such as 150–250ms for UI controls).
- **Never** delay essential content visibility or block user interaction while an animation finishes.

## 3. Responsive Design & Cross-Browser Compatibility

Build interfaces that adapt gracefully across **desktop, tablet, and mobile** viewports and orientations:
- Base breakpoints and layout shifts on **actual content needs** (where tables, navigation, or multi-column forms naturally wrap or overflow), not rigid device-brand widths.
- Avoid unnecessary fixed pixel widths/heights that clip text or break zoom; prefer fluid grids, `minmax()`, flex wrapping, and container-aware sizing.
- Handle **long text, localized strings, empty values, and dynamic content** (truncation with full access, wrapping, `min-w-0` inside flex/grid items, scrollable data tables).
- Support touch and pointer ergonomics (adequate tap target sizes, no hover-only critical actions).
- Use **mobile-first** CSS when it fits the workflow (e.g., consumer/public flows), but do not treat it as an unconditional dogma—dense desktop-first internal tools may legitimately design for large viewports first while remaining usable on smaller screens.
- Target the project's supported browsers; verify CSS/JS feature support and avoid experimental browser APIs without progressive enhancement or fallback.

## 4. SEO and Product Experience (Contextual)

Apply SEO practices **only where search indexing and public sharing matter**:
- **Public / marketing / content / e-commerce pages**:
  - Clean semantic document outline (single clear `<h1>`, logical heading hierarchy).
  - Accurate, unique `<title>` and meta descriptions per route.
  - Proper canonical URLs, crawlable links (`<a href>`), robots/sitemap alignment, and SSR/SSG HTML availability.
  - Structured data (JSON-LD) and Open Graph / social sharing metadata when appropriate.
- **Internal dashboards, admin panels, and authenticated workflows**:
  - Do **not** waste effort adding marketing SEO schemas, keyword metadata, or public structured data. Focus on clear page titles for browser tabs/accessibility, fast navigation, and predictable URL/filter state.
