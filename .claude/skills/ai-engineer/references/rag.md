# Retrieval-Augmented Generation

RAG finds relevant text and puts it in the prompt. Most "the AI is wrong" problems in RAG are search problems.

If the whole corpus fits comfortably in context and rarely changes, skip RAG and send it, with prompt caching. If the data is structured, query it with SQL.

## Pipeline

**Ingest:** parse → clean → chunk → add metadata → embed → index.
**Query:** authorize → rewrite if needed → retrieve → rerank → assemble → generate with citations → verify.

## Decisions

- **Parsing** matters most. Lost tables and headings cannot be recovered later. Inspect the parsed text by eye.
- **Chunking:** split on structure (headings, clauses), not at blind character counts. Start around 300 to 800 tokens, prefix the document title and section path, then tune by measurement.
- **Retrieval:** combine keyword (BM25 or full-text) and vector search. Vectors miss codes, names, and numbers; keywords miss paraphrase. Merge with reciprocal rank fusion.
- **Reranking:** retrieve 30 to 100, rerank to the best 5 to 10. Often the largest single quality gain.
- **Store:** `pgvector` if PostgreSQL is already there. Choose a dedicated vector database for scale, filtering, or tenancy needs you have measured.
- **Embedding model:** test on your language and domain. Changing it means re-embedding everything, so store its name and version with each vector.

## Access control

Filter by the user's permissions inside the retrieval query. Filtering after generation is too late. Propagate source deletions and permission changes to the index.

## Grounded answers

Instruct the model to answer only from supplied passages, cite passage IDs, and say when the answer is absent. Check in code that cited IDs exist among those supplied.

## Diagnosis

Test each stage alone, using questions with known source passages:

| Symptom | Look at |
| --- | --- |
| Right passage not in the top 50 | Parsing, chunking, missing hybrid search, wrong filter |
| In the top 50 but not the top 5 | Reranking |
| In context but answer wrong | Prompt, conflicting passages, too much context |
| Answers when it should not | No "not found" examples or evaluation cases |
| Outdated answer | Re-indexing and version metadata |

Measure retrieval (recall@k, MRR) separately from generation (faithfulness, correctness).
