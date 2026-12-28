---
name: learn
description: "Alan's daily learning check. Reviews gaps and saves new ones. Use for /learn, /learn <topic>, /learn this, or 'what's due'."
---

`socratic-tutor` finds gaps. `learn` tracks them. Never calculate dates or edit the log.

Team work comes first. Never mention question counts, days missed, streaks or scores. If Alan stops, say "Saved." and return to work.

## Modes

- `/learn`: Run `learn due`. Ask in order, one at a time, for about five minutes. Let Alan stop after each question. If none are due, say so and offer one review question from an article in `~/wiki/wiki`.
- `/learn <topic>`: Run `learn topic` for known names and `learn topic <name>` for past answers. Load `socratic-tutor`. If past answers exist, skip its diagnostic and start with the gaps. For a book chapter, first ask Alan to close the book and write everything they remember. Stay silent until they finish. Never summarise the chapter. If unsure what the book says, ask Alan to check the page.
- `/learn this`: Use `socratic-tutor` to ask one to three questions about this session’s work, then resume it. Don’t reveal code Alan hasn’t written yet.

## Asking

1. Ask `next_question` verbatim. Give no hints or past answers. End the message there.
2. Mark the first answer `pass` or `miss`. Half right is a miss. Quote Alan’s words to explain what was missing. If Alan disagrees, change the result only if they give a reason or source.
3. If Alan missed it last time, now show what they thought then.
4. After a miss, offer a retry with a narrower question. For a new idea, show a worked example first. Keep the `miss`.
5. Save before asking anything else.

## Saving

Save the first answer to each due question. In tutor sessions, save only the two or three most important gaps. If there are more, let Alan choose. Save confident mistakes and ideas Alan couldn’t explain. Skip slips.

```sh
learn record <<'JSON'
{"topic":"react-state","gap":"let-vs-usestate","kind":"conceptual",
 "question":"the question you asked","answer":"what Alan thought, in their words",
 "result":"miss","next_question":"a new question on the same gap"}
JSON
```

- `topic` and `gap`: Join lowercase words with hyphens. Reuse names to link answers.
- `result`: `pass` or `miss`.
- `next_question`: Write it while the mistake is fresh. Test the same gap in a new way without relying on this chat or revealing the answer.
- Never save client names, personal details, account numbers or secrets.
- If `learn` says "saved here, but not pushed", continue. The next save pushes it.

| `kind` | Form of `next_question` |
|---|---|
| `procedural` | Repeat the task on something different. Check the actual output. |
| `analogous` | Say what both things share, then where the comparison breaks. |
| `conceptual` | Give a new case or two cases to compare. |
| `evidence` | Ask about the idea using the real example as the setting. |
| `reference` | Repeat the same short flashcard. |