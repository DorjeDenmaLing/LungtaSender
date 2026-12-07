---
title: Changing many contacts
section: Contacts
level: advanced
summary: Add many contacts to lists, move them, tag them, blocklist, export or delete them at once.
where: /admin/subscribers Contacts → All contacts
needs: subscribers:manage
---

On [[go /admin/subscribers Contacts → All contacts]], you can change many contacts in one go: those you tick, or everyone a search finds.

## Choosing who

1. Tick the contacts, or tick the box at the top of the table for the whole page.
2. When there are more than fit on a page, search first (see [searching contacts](/docs/searching-contacts)), tick the top box, then choose *Select all* in the menu above the table to take everyone the search finds.
3. Open the menu above the table and choose an action.

::: figure changing-many-contacts-menu.webp
With contacts ticked, the menu above the table acts on all of them.
:::

Export, Blocklist and Delete ask you to confirm, with how many contacts they change. Tags and Move say how many in their dialog.

## The actions

| Action | What it does |
|---|---|
| [[ui subscribers.export]] | Downloads them as a CSV file |
| [[ui subscribers.manageLists]] | Adds them to lists, removes them, or marks them unsubscribed (below) |
| [[ui "Tags"]] | Adds or removes tags. See [tags](/docs/tags) |
| [[ui "Move to list…"]] | Moves them from one list to another (below) |
| [[ui import.blocklist]] | Stops all e-mail to them and marks them unsubscribed from every list. It's an admin's blocklisting, which an admin can undo, but enabling them doesn't put them back on lists |
| [[ui globals.buttons.delete]] | Erases them from your center (below) |

## Adding to lists

In [[ui subscribers.manageLists]], choose [[ui globals.buttons.add]], pick the lists, and save. No opt-in e-mail is sent: on a double opt-in list they're unconfirmed until they confirm.

- [[ui subscribers.preconfirm]] marks them confirmed. Tick it only for people who have agreed to those lists.
- **Run the lists' automations** starts the lists' automations for them. It's off to start with, and its hint names the automations.

Blocklisted contacts get no e-mail, whatever lists they're on. Someone who unsubscribed themselves can't be subscribed again by anyone but themselves. See [unsubscribes](/docs/unsubscribes).

::: warn
[[ui subscribers.markUnsubscribed]] unsubscribes them from every list, not only those you pick, and blocklists them. An admin can undo it.
:::

## Moving between lists

[[ui "Move to list…"]] takes them off one list and puts them on another. It never gives anyone more than they had:

- They keep their status: anyone unsubscribed stays unsubscribed.
- Someone who hasn't confirmed a double opt-in list isn't moved to a single opt-in one: they stay where they are.
- On a double opt-in list, only those who confirmed a double opt-in list are confirmed, unless you tick **Confirm them on the new list**. Tick it only if they've agreed.
- Someone already on the new list keeps their status there.

**Run the new list's automations** is off to start with.

A contact's own menu (**⋮**) has [[ui "Move to list…"]] and [[ui "Remove from list…"]] for one person.

## Deleting

[[ui globals.buttons.delete]] erases the contacts and their history from your center. It can't be undone.

::: warn
Blocklisted contacts can't be deleted together. They include everyone who unsubscribed, and deleting them would forget that they opted out. Leave them out of the search (`-status:blocklisted`), or delete them one at a time.
:::

## Who can do this

Changing contacts needs the permission above, for the lists they're on. Moving needs permission to manage both lists.
