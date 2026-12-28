# Frontend Performance and SEO

Measure first. Field data shows whether there is a problem; lab tools (Lighthouse, DevTools) show why.

## Core Web Vitals (75th percentile targets)

| Metric | Good | Usual causes and fixes |
| --- | --- | --- |
| LCP, main content visible | ≤ 2.5 s | Slow server response, late-discovered hero image, render-blocking resources. Cache HTML, put the image in initial HTML with high priority, never lazy-load it. |
| INP, response to interaction | ≤ 200 ms | Long tasks. Break up work, cut re-renders, defer third-party scripts, virtualize lists. |
| CLS, unexpected movement | ≤ 0.1 | Images without dimensions, font swaps, injected banners. Reserve space. |

## JavaScript

- Best optimization: do not ship it. Render on the server and keep client boundaries small.
- Inspect with a bundle analyzer. Look for date libraries, icon sets, editors, and charts.
- Load heavy, below-the-fold, or on-demand features dynamically.
- Audit tag managers and chat widgets; they often outweigh the application.

## Network

- Remove waterfalls: parallel requests, data fetched on the server.
- Images: modern formats, correct `sizes`, lazy below the fold.
- Fonts: self-host, subset, preload one or two, and use a metric-matched fallback.
- Immutable caching for hashed assets; short or revalidated for HTML.

## SEO

- Important content and links are in the server HTML. Links are real `<a href>`.
- Unique title and description, one canonical URL, sitemap, sensible robots rules.
- Correct status codes: a missing product returns 404, not a 200 page.
- Structured data that matches visible content. `hreflang` for language variants.

## Guard it

Set a bundle budget in CI and collect real-user vitals by route. Performance regresses one dependency at a time.
