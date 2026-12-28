# React

## Mental model

UI is a function of state. Setting state schedules a render: React calls the component, compares the new tree with the previous one, then commits the differences to the DOM. A render is a function call, not a DOM update.

- Each render sees its own snapshot of props and state. That is why a value logged right after `setState` is the old one, and why closures go stale.
- State belongs to a position in the tree. A different type or `key` at that position resets it. `key={user.id}` on a form is the clean way to reset it.
- A component re-renders when its state changes, its parent renders, or a consumed context changes.
- Rendering must be pure. Strict Mode double-invokes in development to expose impurity.

## Where state goes

| Kind | Place |
| --- | --- |
| Computable from existing data | Calculate during render |
| Filters, tabs, page, sort | URL |
| One component's interaction | `useState`, or `useReducer` for linked transitions |
| Shared by siblings | Nearest common parent |
| Server data | Framework loader, TanStack Query, or SWR |
| Rarely changing, widely read | Context |
| Complex client-only shared state | A store such as Zustand |

## Effects

An effect synchronizes with something outside React: a subscription, a timer, a browser API, a third-party widget. Not for deriving values, and not for responding to a click; use the event handler.

- Include all dependencies. If that causes a loop, fix the design rather than silencing the lint rule.
- Return cleanup. For fetches in an effect, abort or ignore stale responses, or use a data library that does.

## Performance

Measure with the Profiler first. Then, in order: move state down, pass expensive parts as `children`, virtualize long lists, defer with `useTransition` or `useDeferredValue`. Use `memo`, `useMemo`, and `useCallback` for a measured problem; if React Compiler is enabled, most manual memoization is unnecessary.

## Common bugs

- Array index as `key` on lists that reorder or delete.
- Mutating state. Create new objects and arrays.
- `count && <List />` rendering `0`.
- `setCount(count + 1)` twice adding one; use the updater form.
- Switching an input between controlled and uncontrolled (`value={undefined}`).
- New object literals as a context value, re-rendering all consumers.

## Composition

Prefer `children` and slots over many boolean props. Extract a hook to share behavior, a component to share UI. Wait for the third real use before abstracting. Put error boundaries around independent regions.
