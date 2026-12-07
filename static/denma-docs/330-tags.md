---
title: Tags
section: Contacts
level: basics
summary: Group contacts by what they're interested in or have done, and send a campaign to everyone with a tag.
where: /admin/subscribers/tags Contacts → Tags
needs: subscribers:get_all
covers: subscribers.tags
---

A tag is a label on a contact, such as *volunteer* or *retreat-2026*. Unlike a list, nobody joins a tag: your center gives it. Contacts never see their tags.

Tags are your center's own. You add them on the Tags page first, then give them to contacts.

## The Tags page

[[go /admin/subscribers/tags Contacts → Tags]] lists every tag with two counts:

| Column | Counts |
|---|---|
| [[ui "Contacts"]] | Everyone with the tag, subscribed or not. Choose the number to see them |
| [[ui "A campaign reaches"]] | Those a campaign to the tag would reach: not blocklisted, and subscribed to a list |

::: figure tags-page.webp
Each tag's contacts, and how many a campaign to it would reach.
:::

## Adding a tag

1. Open [[go /admin/subscribers/tags Contacts → Tags]] and choose [[ui "Add tag"]].
2. Type its name, in lowercase, such as *volunteer*.
3. Choose [[ui "Add tag"]].

## Giving contacts a tag

- **One contact:** open them, pick the tag under Tags, and choose [[ui globals.buttons.save]].
- **Many contacts:** tick them on [[go /admin/subscribers Contacts → All contacts]], or search for them, then choose [[ui "Tags"]] in the menu above the table. Choose [[ui globals.buttons.add]] or [[ui globals.buttons.remove]], pick the tags, and save.

Imports and sign-up webhooks can give tags too. Only tags your center already has can be given: the admin refuses others, and imports and webhooks leave them out, unless a superadmin let a webhook add tags. An import's preview offers to add a file's new tags first.

## Sending to a tag

When you make a campaign, pick tags under **Subscriber tags**. The campaign goes to its lists and to subscribed contacts with any of those tags, once each. See [choosing who gets it](/docs/choosing-who-gets-it).

[Automations](/docs/automations) can start when someone is given a tag.

::: note
A campaign's **Labels** are a different thing: they sort your campaigns, and have nothing to do with contacts.
:::

## Renaming and deleting

In a tag's menu (**⋮**):

- [[ui "Rename"]] gives every contact with the tag the new name, and campaigns not yet sent too. If the new name is already a tag, the two become one.
- [[ui "Other names"]] lets other systems give the tag by their own name for it. See [other names for a tag](/docs/other-names-for-tags).
- [[ui globals.buttons.delete]] takes the tag off every contact and off campaigns not yet sent, along with its other names. A tag an automation uses can't be deleted: take it off the automation first.

::: figure tags-menu.webp
A tag's menu: Rename, Other names and Delete.
:::

Renaming and deleting also change the tag in sign-up webhooks.

::: warn
Deleting a tag can't be undone. The contacts stay; only the tag goes.
:::

## Who can change tags

Seeing tags needs the permission above. Giving contacts tags needs `subscribers:manage`, for the contacts you change. Adding, renaming and deleting tags also need permission to manage every list, since a tag reaches people on any list; so does sending a campaign to tags.
