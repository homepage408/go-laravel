# Estimation

An estimate is a range with assumptions. Give a date only after agreeing on scope and capacity.

## Effort

1. Break work into pieces of one to three days. Anything larger hides unknowns.
2. Give optimistic, likely, and pessimistic values. `(O + 4L + P) / 6` is a reasonable expected value.
3. Add what is usually forgotten: environments, access requests, authentication, admin screens, data migration, error states, testing, security review, UAT fixes, deployment, documentation, handover, meetings.
4. Convert effort to calendar time using real availability, often 60 to 70 percent, and client response time.
5. Hold contingency openly, linked to named risks.

For an unknown integration or AI accuracy target, estimate a time-boxed spike first and the rest afterwards.

Confidence: idea stage −50% to +100%; after discovery ±30–50%; after design ±15–25%. State which stage you are at.

If the deadline is fixed, cut scope. Adding people late rarely helps, and cutting testing moves the cost.

## Infrastructure

Work from load, showing the arithmetic:

```
average rps = requests per day / 86,400
peak rps    = average × peak factor (often 5–10 for business apps)
storage     = items/day × size × retention × (replicas + backups)
```

Include non-production environments, egress, logs, backups, managed database, and support plans. Take prices from the official calculator, and note region and date.

## AI running cost

```
cost per item = OCR pages × page price + input tokens × price + output tokens × price
monthly       = items × cost per item × (1 + retry rate) + human review minutes × labor rate
```

Measure tokens on real samples. Human review is frequently the largest line, so accuracy is a cost lever.

## Presenting

| Item | Low | Likely | High | Main assumption |
| --- | --- | --- | --- | --- |

Separate one-time from recurring cost. List what is excluded.
