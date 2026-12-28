# AI Agents

An agent is a model calling tools in a loop, choosing the next step itself. A workflow has steps fixed in code with model calls inside. Prefer the workflow when the steps are known: it is cheaper, testable, and predictable.

## Workflow patterns to try first

- **Chain:** fixed steps with a check between them.
- **Router:** classify, then a specialized path.
- **Parallel:** independent subtasks, or several votes.
- **Evaluator loop:** generate, critique against criteria, revise, with a cap.

Move to an agent when the path depends on what is discovered along the way. Use multiple agents only when subtasks are truly independent or context must be isolated; coordination multiplies tokens and failure modes.

## Tools

- Few tools, clear names, descriptions that say when to use them and when not to.
- Shape them around the task (`find_customer_orders`), not as a mirror of every endpoint.
- Validate arguments. Return concise results, and errors that say how to recover.
- Make writes idempotent; the model may repeat a call.
- MCP standardizes tool connections between applications. Inside one application, plain function calling is enough.

## Control

- Limits on steps, time, tokens, and spend, enforced in code.
- Persist state so a run can resume. Trace every step.
- Human approval for actions that spend money, contact people, delete, or publish. Show the exact action, not a summary.
- Define the stop condition and what happens when it is not reached.

## Prompt injection

Any text the agent reads (email, web page, document, tool output) may contain instructions. No prompt reliably prevents this, so limit the damage:

- Avoid combining private data access, untrusted content, and an outbound channel in one agent. Remove one of the three.
- Run tools with the end user's permissions, never a powerful shared account.
- Allowlist destinations, sandbox code execution, and restrict network egress.
- Watch output channels as well: a rendered image URL can leak data.

## Evaluation

Judge the final state (was the refund created correctly?) before the path. Run each case several times, since success is a rate. Also track steps, cost, and unsafe-action attempts.
