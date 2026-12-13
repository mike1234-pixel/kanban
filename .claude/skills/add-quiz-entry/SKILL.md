---
name: add-quiz-entry
description: Add quiz questions to QUIZ.md, QUIZ_GO.md or QUIZ_SQL.md in the format the quiz app reads. Use when adding or rewriting quiz questions, or after adding an entry to a LEARNING*.md file.
---

# Add a quiz entry

Each `LEARNING*.md` file has a matching quiz file:

| Entry in | Questions go in |
| --- | --- |
| `LEARNING.md` | `QUIZ.md` |
| `LEARNING_GO.md` | `QUIZ_GO.md` |
| `LEARNING_SQL.md` | `QUIZ_SQL.md` |

## Steps

1. Read the entry the questions are for. If there's no entry yet, add a short one to the learning file first (with a Contents link).
2. Find the next number: the highest `**N.**` in that quiz file, plus 1. Numbers are per file.
3. Put the questions under the same `##` and `###` headings as the entry. Add the headings if they're missing, in the same order as the learning file.
4. Write 2–3 questions per entry, in the format below.
5. Check each question: exactly four options, exactly one `- [x]`, and a `<details>` block.

## Format

The quiz app (`quiz/`) parses this exactly, so keep it:

```markdown
### Topic name

**42.** Short question?

- [ ] Wrong option
- [x] Correct option
- [ ] Wrong option
- [ ] Wrong option

<details><summary>Answer</summary>

Why it's right, with a concrete example from this codebase. **The key idea in bold.**
</details>
```

## Rules

- Test recall of a concept, not predicting what a piece of code does.
- Wrong options are believable: common mistakes, including ones the user has made.
- All four options are a similar length. Vary where the correct one sits.
- The answer adds insight, not a repeat of the correct option: why it's right, with real values from this codebase (e.g. `ada@example.com`, `cards.version`, `409 LAST_OWNER`), in 2–4 lines.
- Put the one phrase that matters most in **bold**: the quiz app shows it highlighted.
- Plain, direct wording. No metaphors.
