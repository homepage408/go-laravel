# Backend and API Integration

Use this guide when integrating frontend views with REST APIs, GraphQL APIs, backend-rendered endpoints, Server Actions, or real-time channels.

## 1. Mandatory API Integration Rules

1. **Inspect contracts first**: Read existing OpenAPI/Swagger specs, GraphQL schemas, backend route/controller code, DTOs, or generated types before writing any integration code.
2. **Reuse existing clients and conventions**: Use the project's existing HTTP wrapper, fetch helper, query client, GraphQL client, or Inertia/Livewire transport—never create a parallel client without justification.
3. **Avoid duplicating request logic**: Centralize endpoint calls, serialization, and error normalization in dedicated API/data modules rather than scattering raw `fetch`/`axios` calls inside UI components.
4. **Separate presentation from data fetching**: Keep UI components focused on rendering states and interactions; isolate request orchestration, caching, and response mapping.
5. **Handle errors consistently**: Map network failures, timeouts, `4xx` validation/auth errors, and `5xx` server errors into predictable, user-friendly UI feedback.
6. **Never trust HTTP `2xx` blindly**: Validate or guard expected payload shapes—an HTTP `200` response may still return empty data, partial payloads, or business error envelopes.
7. **Never hardcode credentials or environment URLs**: Load public base URLs from the project's established runtime/build configuration.
8. **Never invent endpoints or payload fields**: If an endpoint, filter parameter, or response field does not exist in verified backend code/docs, confirm or coordinate it instead of guessing.
9. **Verify contracts end-to-end**: Cross-check request/response types, date/currency formats, nullability, and pagination envelopes against the actual backend interface.
10. **Coordinate missing backend capabilities**: When the existing API cannot support a required feature (e.g., missing filter, missing field, wrong permission check), document the exact gap and coordinate the backend change.

## 2. Monolith vs. API-Driven Integration

- **Fullstack Monoliths** (e.g., Laravel Blade/Livewire/Inertia, Rails ERB/Hotwire, Next.js Server Components/Server Actions):
  - Prefer direct server-side access to application services, route props, form submissions, or Server Actions when idiomatic.
  - **Do not introduce unnecessary HTTP API endpoints or client fetch layers** inside a monolith solely to mimic a separate SPA.
- **Separate Frontend & Backend**:
  - Consume the backend's REST/GraphQL/WebSocket contracts cleanly, handle CORS/credentials consistently, and avoid chatty N+1 client request waterfalls.

## 3. UI States & Operational Patterns

Every async or interactive data flow must account for **all four UI states**:
- **Loading**: Non-jarring skeletons, spinners, or disabled submit buttons with clear feedback (avoid layout shift).
- **Empty**: Helpful empty state explaining why nothing is shown and what action (if any) the user can take next.
- **Error**: Actionable error message (field-level for validation, banner/inline for request failures) with a safe retry path when appropriate—never silent failure or raw stack traces.
- **Success**: Updated UI state, clear confirmation where needed, and predictable focus/navigation behavior.

### Common Integration Capabilities
- **Pagination, Filtering & Sorting**: Synchronize query/filter/page state with URL search params where shareability or browser-back navigation matters; debounce rapid search inputs and cancel/ignore stale out-of-order responses (`AbortController` or query keys).
- **File Uploads & Downloads**: Track upload progress, support cancellation/retry where useful, validate size/type for UX before upload, and handle blob/signed-URL downloads safely.
- **Caching & Invalidation**: Use the project's cache/revalidation mechanism (`revalidatePath`/`revalidateTag`, TanStack Query invalidation, Apollo cache, Turbo/Inertia reload) so mutations keep visible data fresh without redundant full-page reloads.
- **Optimistic Updates**: Apply only when rollback on failure is clean, deterministic, and non-destructive (e.g., toggles/likes/reordering); avoid optimistic success for irreversible or payment/security-critical actions.
- **Retries & Idempotency**: Retry only safe, idempotent reads (`GET`) or operations backed by an idempotency key—never blindly auto-retry non-idempotent mutations (`POST` payments/orders).
- **Real-Time Communication** (WebSockets, SSE, polling): Handle connection lifecycle, exponential backoff reconnection, cleanup on unmount/navigation, and stale-state reconciliation on reconnect.
