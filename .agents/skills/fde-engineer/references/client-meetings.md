# Client Meetings

## Question bank

Choose five to eight. Ask about the past and present, not hypotheticals.

**Problem**
- Walk me through the last time this happened. *Reveals the real process.*
- What does it cost you in time, money, or risk? *Establishes value.*
- What have you already tried? *Exposes constraints and history.*

**Process and data**
- Which exceptions take the most effort? *Exceptions drive the design.*
- Could we see 20 to 50 anonymized samples, including bad ones? *Tests feasibility.*
- How many per day, and at the busiest time? *Sizes the system.*

**Systems**
- Which systems hold this data, and who administers them? *Finds the gatekeeper.*
- Is there an API and a test environment? How long does access take? *A common cause of delay.*

**Constraints and decision**
- Where may the data be stored and processed? *Can rule out cloud or AI services.*
- What is behind the deadline? *Shows what can move.*
- Who signs off, and what would make them say no?
- In three months, what would make you call this a success?

## Agenda for a 60-minute discovery

5 min goals → 25 min their workflow → 15 min systems and data → 10 min constraints and success → 5 min recap and owners. Listen more than you present. Hold solutions back until the problem is restated and they agree.

## Hard questions

| They ask | Honest shape of the answer |
| --- | --- |
| "Is the AI 100% accurate?" | No system is. We measure on your documents, validate automatically, and send uncertain cases to a person. What error rate do you have today? |
| "How much will it cost?" | Give a range only if you have a basis, with its assumptions. Otherwise name what determines it and the date they will get a figure. |
| "Can it be done by next month?" | Offer what fits by then, and what would follow. |
| "Is our data safe?" | State where it goes, who can access it, and how long it is kept. Offer to go through it with their security team. |
| "Why not use ChatGPT or product X?" | Acknowledge where it fits, then name the specific gap: integration, controls, audit, or volume. If there is no gap, say so. |
| "Can it integrate with our system?" | Possibly. It depends on the interface and access. Who could show us the documentation? |
| "What if your team leaves?" | Code ownership, documentation, standard technology, handover plan. |

If you do not know: "I don't have a reliable answer now. I'll check X and reply by [day]." Write it down in front of them, and keep the date.

## Demo

Use their scenario and safe data. Rehearse on the actual network and carry a recording. Show one failure and how it is handled. Say clearly what is mocked.

## Follow-up, same day

```
Subject: <topic>: summary and next steps

Thank you for your time today. Our understanding:
Problem: ...
Decisions: ...
Actions: <what>, <owner>, <date>
Open questions: <question>, <owner>
Please correct anything we misunderstood.
```

## Difficult moments

- **Scope growth:** "We can include it. It would move X by about a week, or replace Y. Which do you prefer?"
- **Bad news:** fact, impact, options, recommendation. No blame, and before they discover it.
- **Conflicting stakeholders:** put both needs in writing and ask the decision owner to choose.
