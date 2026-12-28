# UI and UX

## Start from the task

Name the user, the main action, and what they must see to do it. Give that action the strongest visual weight and let everything else step back. If all elements shout, there is no hierarchy.

## Visual system

- **Type:** one or two families and four to six sizes. Body around 16px with 1.5 line height; line length 45 to 75 characters. Build hierarchy with size, weight, and color, not all three at once.
- **Space:** one scale (4 or 8px base). Space inside a group is smaller than space between groups; this does more than borders do.
- **Color:** neutrals carry most of the interface, one accent marks actions, semantic colors mean state. Name tokens by role (`surface`, `text-muted`), not by hue.
- **Depth:** pick border, background shift, or shadow. Do not stack all three.

## Avoiding the generated look

Check for: purple-to-blue gradients, icon-title-text cards in threes, pill badges above headings, emoji as icons, invented statistics, vague copy such as "Unlock your potential". Replace them with choices drawn from the subject: real content, a layout shaped by the data, copy that says what the product does. If the project has a design system, follow it.

## States

- **Loading:** skeletons for known layout, nothing for very short waits, progress for long ones. Keep old data visible while refreshing.
- **Empty:** say why, and offer the next step. "No results" differs from "nothing here yet".
- **Error:** what happened, what to do, and keep the user's input.
- **Destructive actions:** prefer undo; otherwise confirm by naming the object and the action.

## Forms

- Visible labels, not placeholder-only. One column. Correct `type`, `inputmode`, and `autocomplete`.
- Validate on blur or submit, then live once a field has an error. Put the message beside the field, link it with `aria-describedby`, and focus the first error.
- Keep submit enabled and explain what is missing; disable only while sending.

## Data-heavy screens

Align numbers right with tabular figures. Keep filters visible and stored in the URL. Paginate on the server. Lead a dashboard with the question it answers, then the detail. On mobile, choose the essential columns or change the layout; do not just shrink the table.

## Accessibility (WCAG 2.2 AA)

- Contrast 4.5:1 for text, 3:1 for large text and UI components.
- Everything works by keyboard, in logical order, with visible focus.
- Dialogs trap focus, close with Escape, and return focus. Use native `dialog` or a proven headless library.
- Native elements before ARIA. Icon buttons need a name. Do not rely on color alone.
- Pointer targets at least 24×24 CSS px; aim for 44 on touch.
- Respect `prefers-reduced-motion`. Test at 200% zoom and 320px width.
- Automated tools catch only part of this. Walk through with a keyboard and a screen reader.
