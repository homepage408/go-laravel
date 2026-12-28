# Document Processing

These are separate stages. Name which one is failing before changing a model.

| Stage | Question it answers |
| --- | --- |
| OCR | Which characters are on the page, and where? |
| Layout detection | Which regions are headings, tables, or stamps, and in what order? |
| Table extraction | Which cell belongs to which row and column? |
| Classification | What type of document is this? |
| Entity extraction | What is the value of each required field? |
| LLM reasoning | What does it mean? (interpretation) |
| Calculation | What do the numbers add up to? (code only) |
| Validation | Does it agree with the source and with itself? |

## Reference pipeline

1. **Intake:** check type, size, malware, encryption, and duplicates by hash. Store the original unchanged.
2. **Text layer check:** digital PDFs often need no OCR. Verify that the text is usable.
3. **Classify and split** mixed files.
4. **Extract** to a schema. Each field carries value, raw text, page, and location.
5. **Normalize** in code: dates, currencies, signs, and separators. `1.234,56` and `1,234.56` are the same amount in different locales; parentheses often mean negative; look for "in thousands".
6. **Validate** deterministically.
7. **Route:** pass, or human review with reasons.
8. **Interpret,** if needed, using validated values only.
9. **Audit:** keep the model and prompt version, the original value, and any correction with who and when.

## Choosing an extractor

- Stable digital format → parser or template.
- Common type with a supported pretrained processor → document AI service.
- Varied layouts → multimodal LLM, or OCR plus LLM.
- For figures that matter, comparing two independent methods is a strong signal: disagreement goes to review.

Test on the client's real documents, including phone photos, rotated scans, stamps, and handwriting. Check language, region, page limits, and pricing in current docs.

## Validation for financial documents

- Bank statement: opening balance + credits − debits = closing balance; running balance checks row by row; no missing pages or date gaps.
- Financial statements: assets = liabilities + equity; subtotals match line items; prior-year columns match the prior report.
- Use decimal arithmetic with an explicit rounding tolerance.
- Compute ratios in code from validated fields, and show the formula and inputs.
- A passing check does not prove correctness: two errors can cancel, and a real document may itself be inconsistent. Flag it; do not silently repair it.

## Human review

Show the source region beside the field, highlight only what needs attention, and make correction fast. Store corrections as evaluation data. Sample some auto-approved documents to measure the errors nobody flagged.

## Measure

Field-level precision and recall by document type, table row accuracy, straight-through rate, and error rate among auto-approved documents. The last one is the business risk.

## Privacy

Confirm data residency, retention, and whether the provider trains on inputs before sending customer documents. Mask what the step does not need.
