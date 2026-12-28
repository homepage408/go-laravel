# AI Evaluation

Without evaluation, prompt changes are guesses. Build a small set before tuning.

## Dataset

- Start with 20 to 50 real cases; grow it from production failures.
- Include normal, edge, adversarial, and "should decline" cases, in realistic proportions, and report slices separately.
- Keep a holdout you do not tune against.
- Expected results come from a domain expert. If two experts disagree often, the task definition is the problem.

## Choose the cheapest valid grader

1. **Code:** exact match, schema, numeric tolerance, citation exists, test passes.
2. **LLM judge:** for open-ended quality.
3. **Human:** to calibrate the judge, and for high-stakes samples.

### LLM judges

- One criterion at a time, pass/fail with a written rubric and examples. Vague 1-to-10 scores drift.
- Compare against human labels before trusting it, checking agreement on failures separately.
- Known biases: longer answers, first position, its own style. Randomize order in comparisons.

## Metrics by task

| Task | Measure |
| --- | --- |
| Extraction | Precision and recall per field |
| Classification | Confusion matrix, per-class recall |
| Retrieval | recall@k, MRR |
| Grounded answers | Faithfulness, correctness, correct refusal |
| Agent | Task success, steps, cost, unsafe actions |

Always record latency and cost beside quality.

## Reading results

On 50 cases, two points of difference is noise. Repeat runs, compare case by case, and read the failures. Grouping failures by cause tells you what to fix next.

## Release and operation

- Run evaluation in CI for changes to prompt, model, retrieval, or tools, with thresholds agreed in advance.
- Roll out with shadow or limited traffic.
- In production, watch validation failures, edits by users, escalation, refusals, and input drift. Feed samples back into the dataset.

## Reducing hallucination

In rough order of effect: supply the right source → permit "not found" → require citations and check them → narrow the task → validate in code → human review where errors are costly. It can be reduced and contained, never declared eliminated.
