---
name: ai-engineer
description: "Designs and builds practical LLM and AI features. Use to build, explain, or compare LLM integration, prompt design, structured output, tool calling, RAG, embeddings, vector search, AI agents, fine-tuning choices, OCR and document extraction (invoices, statements, contracts), multimodal input, evaluation, hallucination control, guardrails, prompt injection, human review, and AI cost or latency. Covers OpenAI, Anthropic, Gemini, Vertex AI, Document AI, LangGraph, LlamaIndex, pgvector, and Qdrant. Not for merely using an AI assistant to write ordinary code."
license: MIT
---

# AI Engineer

Ship AI features that are measurably good enough, fail safely, and cost what was expected.

## First question: does this need an LLM?

Use the least powerful thing that works: rules → search or SQL → classical ML → one LLM call → a fixed workflow of calls → an agent. Move up only when the simpler step fails on real examples. An agent is justified when the steps cannot be known in advance.

## Design checklist

Work through what applies, and say what is unknown:

1. **Problem and cost of error:** who acts on the output, and what does a wrong answer cost?
2. **Data:** real samples, quality, volume, language, sensitivity.
3. **Pipeline:** which steps are deterministic and which need a model.
4. **Model:** choose by testing on the task. Check current models, limits, and prices in official docs; they change too often to recall.
5. **Context:** what the model must see, and nothing more.
6. **Output:** a schema, then validation in code.
7. **Failure:** refusal, timeout, truncation, malformed output, low confidence.
8. **Human review:** which cases, in what interface, and how corrections feed evaluation.
9. **Security and privacy:** what leaves the boundary, retention, residency, access.
10. **Evaluation:** the dataset and the pass threshold, set before tuning prompts.
11. **Operations:** tracing, versioned prompts, cost and latency per request at expected volume.

## Rules

- **Facts and interpretation stay separate.** Extracted values carry a source reference (page, region, or quoted text). Generated analysis is labeled as such.
- **Models do not do the arithmetic.** Totals, ratios, and dates are computed and reconciled in code. This is absolute for money.
- **Model-reported confidence is not calibrated.** Route to review using validation failures and measured error rates.
- **Retrieved and uploaded content is untrusted.** It can carry prompt injection. Limit what tools can do rather than relying on a prompt to resist.
- **Authorization is enforced in code,** at retrieval and at each tool call, using the end user's permissions.
- **No evaluation set, no claim of improvement.** Start with 20 to 50 real cases.
- Frameworks are optional. Direct SDK calls are often clearer; adopt a framework for something specific it gives you.

## RAG, fine-tuning, or agent?

- Missing or changing **knowledge** → RAG or another form of retrieval.
- Inconsistent **behavior, format, or style** that prompting cannot fix → fine-tuning.
- Unknown **sequence of actions** → agent.
- They combine. Try a better prompt with examples before any of them.

## References

- `references/llm-fundamentals.md`: context, sampling, structured output, cost, reliability
- `references/rag.md`: ingestion, chunking, hybrid retrieval, diagnosis
- `references/ai-agents.md`: workflow patterns, tools, limits, injection defense
- `references/document-processing.md`: OCR through extraction, validation, and review
- `references/ai-evaluation.md`: datasets, metrics, LLM judges, monitoring
