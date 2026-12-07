---
title: Contacts
section: Contacts
level: basics
summary: Everyone your center has, how to see who gets your e-mail, and what each status means.
where: /admin/subscribers Contacts → All contacts
covers: subscribers.all, subscribers.subscribed, subscribers.blocklisted
---

*Contacts* are everyone your center has, whatever their status. *Subscribed* contacts are the ones who get your e-mails. The three views under Contacts in the sidebar show them in different ways.

## The views

| View | Shows |
|---|---|
| [[go /admin/subscribers Contacts → All contacts]] | Everyone: subscribed, unsubscribed and blocklisted |
| Contacts → Subscribers | Only those who get your e-mails |
| Contacts → Blocklisted | Only those who are blocklisted |

The number beside the page's title is how many contacts match the view and any search you've made. Search, bulk actions and export work on whatever the page is showing.

A contact is subscribed when all of these are true:

- They aren't blocklisted.
- They're on at least one list and haven't unsubscribed from it.
- On a double opt-in list, they've confirmed.

::: note
Someone who is only on a list the sending API made for a single campaign isn't counted as subscribed.
:::

## Statuses

Each contact has a status of their own, and a status on each list they're on.

| Status | What it means |
|---|---|
| [[ui subscribers.status.enabled]] | The contact can get e-mail |
| [[ui subscribers.status.blocklisted]] | The contact gets no e-mail, on any list |
| [[ui subscribers.status.unconfirmed]] (on a list) | On a double opt-in list, they haven't confirmed yet and get nothing from it. On a single opt-in list this shows as a dash, and they get its e-mails |
| [[ui subscribers.status.confirmed]] (on a list) | They've confirmed the list's opt-in |
| [[ui subscribers.status.unsubscribed]] (on a list) | They've left the list |

See the blocklist for why people end up there, and [unsubscribes](/docs/unsubscribes) for what happens when someone unsubscribes.

## Reading the list

Each row shows the contact's e-mail and their first two lists. Icons show a status: beside the e-mail if they aren't enabled, and beside a list that's double opt-in or that they unsubscribed from. Point at an icon to see what it means. Choose a list's name to see only that list's contacts.

The columns are [[ui subscribers.email]], [[ui globals.fields.name]], [[ui globals.fields.createdAt]] and [[ui globals.fields.updatedAt]]. With no sort chosen, the most recently updated contacts come first. Choose a column's heading to sort by it, and again to reverse it.

A contact's Updated date changes when their details or their status change.

::: figure contacts-list.webp
Contacts: blocklisted contacts, and the lists people have left, are marked in red.
:::

## Opening a contact

Choose a contact's e-mail or name to open them. Their page has four tabs:

- [[ui globals.terms.subscriber]]: their details. See [adding and editing a contact](/docs/adding-a-contact).
- [[ui globals.terms.lists]]: each list they're on, its opt-in and their status on it.
- [[ui subscribers.activity]]: what they've opened and clicked, and the e-mails sent to them.
- [[ui globals.terms.bounces]]: their bounces, if your role can see them.

::: figure contacts-one.webp
A contact's Lists tab: each list they're on, its opt-in and whether they've confirmed.
:::

If a contact unsubscribed, or marked your e-mail as spam, their page says so, with the date when it's known.

## Next

- [Add one contact](/docs/adding-a-contact), or [import many](/docs/importing-contacts).
- [Give contacts tags](/docs/tags).
- [Find contacts](/docs/searching-contacts) and [change many at once](/docs/changing-many-contacts).
