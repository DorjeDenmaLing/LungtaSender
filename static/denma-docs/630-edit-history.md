---
title: Edit history
section: Templates and automations
level: advanced
summary: See every save of a campaign, template or automation, what each changed, and go back to an earlier one; and what happens when two people edit at once.
---

Every campaign, template and automation keeps its saves. [[ui "History"]], at the top of its editor, lists them, newest first: when, who, and what each save changed. The one in use now is marked **Current**.

::: figure edit-history-list.webp
A template's saves, newest first, with the current one marked.
:::

## Seeing a save

Choose a save to see what it changed from the one before: each field before and after, and the content line by line.

- [[ui "View"]] shows a campaign or template as it was at that save.
- [[ui "Restore"]] saves it again as a new save. Nothing after it is lost: the saves in between stay in the history. It isn't offered on the current save, or on a campaign that can no longer be changed.

A save made by your center itself, such as images or the footer being updated, says "automatic". One made by an AI assistant names its [MCP key](/docs/ai-assistants-and-mcp-keys).

## Two people editing at once

If someone else is editing the same campaign, template or automation, its editor says so. So does your own second window. If they save while you're editing, it says that too.

Your save never undoes theirs:

- What only they changed is kept, and what only you changed is added. The admin saves both together, without asking.
- Where you both changed the same thing, such as the subject or the content, it shows both and asks which to keep. Yours is chosen unless you pick theirs.

The one not kept stays in the history, so nothing is lost. An edit of yours not kept is marked "Edit not kept".

## How long it's kept

- Each item keeps its last [[limit edit_versions_max]] saves.
- A campaign's history is kept until [[limit edit_versions_sent_days]] days after it's finished or cancelled.
- A template's or automation's is kept for a year, and its newest save always.

Deleting an item deletes its history.
