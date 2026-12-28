---
name: learn
description: "Alan's daily learning check. Reviews gaps and saves new ones. Use for /learn, /learn <topic>, /learn this, or 'what's due'."
---

Team work comes first. Never mention counts, missed days, streaks or scores. Alan can stop anytime. Say “Saved.” and resume work.

## Modes

- `/learn` runs `learn due`. Ask in order, one at a time, for about five minutes.
- `/learn <topic>` runs `learn topic` for names and `learn topic <name>` for past answers. Load `socratic-tutor`. Start with past gaps if any, skipping its diagnostic. For a chapter, ask Alan to close the book and write everything they remember. Wait. Never summarise it. Mark against the chapter text in `~/wiki/books/` if it is there, and quote it only after Alan answers.
- `/learn this` loads `socratic-tutor` for one to three questions on the current work, then resumes it.

## Asking and saving

Ask `next_question` verbatim. Give no hints. Show the old answer only after Alan answers.

Save the first answer before asking the next question. Half right is a `miss`, even if a retry succeeds. In tutor sessions, save only the two or three most important gaps.

```sh
learn record <<'JSON'
{"topic":"react-state","gap":"let-vs-usestate","kind":"conceptual",
 "question":"the question you asked","answer":"what Alan thought, in their words",
 "result":"miss","next_question":"a new question on the same gap"}
JSON
```

Reuse existing topic and gap names. `next_question` must stand alone and test the same gap without giving away the answer.

- `procedural` — Repeat the task on something different. Check the output.
- `analogous` — Ask where the comparison holds and breaks.
- `conceptual` — Give a new case or two to compare.
- `evidence` — Test the idea using the real example.
- `reference` — Repeat the same short flashcard.

Never save client names, personal details or secrets. If `learn` says “saved here, but not pushed”, carry on.