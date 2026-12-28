# LLM Fundamentals

## What the model does

An LLM predicts the next token from the tokens in its context. It has no memory between calls; a "conversation" is the history sent again. It has no built-in sense of what it does not know, so plausible and true look alike.

- **Tokens** are word pieces. Non-English text and code often use more. Count with the provider's tokenizer.
- **Context window** is a limit, not a target. Irrelevant context costs money and reduces accuracy. Put stable instructions first and the specific question near the end.
- **Temperature** controls randomness. Zero does not guarantee identical output. Some reasoning models ignore or reject it.

## Prompts that hold up

1. State the task, the audience, and what good output is.
2. Separate instructions from data with clear delimiters.
3. Give three to five varied examples, including a hard case and a "not found" case.
4. Give an explicit way out: "return null if the document does not state it".
5. Version prompts with the code and test each change against the evaluation set.

## Structured output

Use the provider's schema-constrained mode where available rather than asking for JSON. A schema guarantees shape, not truth, so validate values in code. Make unknowns nullable. Check the stop reason: truncated output can be invalid or incomplete.

## Reliability

- Handle rate limits, overload, timeouts, refusals, and truncation separately. Back off with jitter and honor `Retry-After`.
- On validation failure, retry once with the error included, then fall back or send to a person.
- Pin a model version where the provider allows it, and re-run evaluation before upgrading.
- Stream when a person is waiting.

## Cost

```
monthly = requests × (input_tokens × input_price + output_tokens × output_price) + retries + embeddings + OCR
```

Reduce it in this order: remove needless calls → trim context → use prompt caching for a stable prefix → route easy cases to a smaller model → batch non-urgent work → cap output. Get prices from the official page on the day of the estimate.

## Observability

Trace each call: prompt version, model, token counts, latency, cost, stop reason, validation result, and tool calls. Redact personal data and set retention before enabling content logging.
