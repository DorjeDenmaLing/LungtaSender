---
title: Lists
section: Lists
level: basics
summary: Make, change, archive and delete the lists your contacts are on, and read their counts.
where: /admin/lists Lists → All lists
covers: lists.all, lists.archived
---

A list is a group of contacts you e-mail together. A contact can be on several lists, and a campaign goes to the lists you choose for it.

::: figure lists-page.webp
The Lists page: each list's type, opt-in and contacts, and how many are subscribed, unsubscribed and blocklisted.
:::

## Making a list

1. Open [[go /admin/lists Lists → All lists]].
2. Choose [[ui globals.buttons.new]].
3. Type a [[ui globals.fields.name]], and a [[ui globals.fields.description]] if you like.
4. Choose its [[ui lists.type]] and [[ui lists.optin]], described below.
5. Choose [[ui globals.buttons.save]].

::: figure lists-new.webp
A new list: its name, type, opt-in and a description.
:::

Making a list needs permission to manage all lists. Changing one needs permission to manage that list, which your center's admins give under [[go /admin/users/roles/lists Users → List roles]]. See [roles](/docs/roles).

::: note
Lists have no tags. Tags belong to contacts: see [tags](/docs/tags).
:::

## Public or private

Lists start as [[ui lists.types.private]]. Make one [[ui lists.types.public]] only to offer it on your public [sign-up form](/docs/sign-up-forms).

## Single or double opt-in

- [[ui lists.optins.single]]: a contact is on the list as soon as they're added.
- [[ui lists.optins.double]]: the person confirms by e-mail first, and campaigns go only to those who have.

Double opt-in is how a sign-up form proves the person asked for your e-mails. See [opt-in e-mails](/docs/opt-in-emails) for when one is sent.

## Changing a list

Open the list by its name, change it and choose [[ui globals.buttons.save]]. Renaming a list changes its name in campaigns that were sent to it.

## Archiving a list

Archive a list you no longer use, so it stays out of the way without losing anything.

1. Open the list.
2. Turn on [[ui lists.archived]] and choose [[ui globals.buttons.save]].

An archived list isn't offered when you make a campaign or a form. [[go /admin/lists?status=archived Lists → Archived]] shows the archived lists. To bring one back, open it, turn [[ui lists.archived]] off and save.

## What the counts mean

The [[ui denma.contacts]] column counts everyone who has a place on the list, whatever their status. The figures beside it:

| Figure | Counts |
|---|---|
| [[ui subscribers.status.subscribed]] | Those who get the list's e-mails: not blocklisted, haven't unsubscribed from it and, on a double opt-in list, have confirmed |
| [[ui subscribers.status.unsubscribed]] | Those who have left the list |
| [[ui subscribers.status.blocklisted]] | Those who are blocklisted and get no e-mail. Unsubscribing blocklists someone in your center, so most are counted as unsubscribed too |
| [[ui subscribers.status.confirmed]], [[ui subscribers.status.unconfirmed]] | On a double opt-in list, those who have confirmed and those who haven't yet |

A figure of 0 isn't shown. Choose a number to see those contacts. A campaign to the list goes to its subscribed contacts.

::: note
When the hub saves time by keeping slow counts, the Lists page and the dashboard say so with a *. Their counts are then brought up to date on a schedule, not as they change.
:::

## Deleting a list

1. In the list's row, open its menu (**⋮**) and choose [[ui globals.buttons.delete]]. To delete several, tick them and use the menu above the table.
2. Confirm.

::: warn
Deleting a list takes every contact off it and can't be undone. The contacts themselves stay, and may then be on no list. Campaigns already sent keep the list's name in their record.
:::

A list an automation or a sign-up webhook uses can't be deleted. The message names what uses it: change or delete that first.

::: ask-superadmins
A list used by a Server webhook is changed by the hub's superadmins.
:::

## Other things in a list's menu

The same menu has [[ui globals.terms.import]], to import contacts into the list, and [[ui campaigns.newCampaign]], to start a campaign to it.
