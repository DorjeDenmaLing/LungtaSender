---
title: The blocklist
section: Consent and unsubscribes
level: advanced
summary: Why a contact is blocklisted, and which blocklistings can be undone, and by whom.
where: /admin/subscribers?status=blocklisted Contacts → Blocklisted
---

A blocklisted contact gets none of your center's campaigns or automations. [[go /admin/subscribers?status=blocklisted Contacts → Blocklisted]] lists them.

How a contact was blocklisted decides whether it can be undone. The rules follow consent: what the person decided, only they can change.

::: figure the-blocklist-page.webp
The blocklisted contacts, with the lists they've left.
:::

## Why, and who can undo it

| Why | Can it be undone? |
|---|---|
| They unsubscribed | Only by them: they sign up again and confirm the e-mail they're sent. See [unsubscribes](/docs/unsubscribes) |
| They marked an e-mail as spam | Never, in your center. Other centers aren't affected |
| Their address bounced hard, in any center | An admin can enable them in your center, on purpose. See [bounces](/docs/bounces) |
| Their domain can't receive mail | An admin can enable them in your center, but a later check blocklists them again until the domain works |
| An admin blocklisted them | An admin can enable them |

An admin blocklists someone by setting their status to [[ui subscribers.status.blocklisted]], with the [[ui import.blocklist]] action on Contacts, or by marking them unsubscribed from a list. An import can blocklist people too, recording one of these reasons. See [importing consent and opt-outs](/docs/importing-consent-and-opt-outs).

## Seeing why

A contact's page says so when they unsubscribed or complained, with the date when it's known. Someone blocklisted before your center recorded unsubscribes is taken as having unsubscribed.

::: figure the-blocklist-contact.webp
A contact who unsubscribed: when, and that only they can subscribe again.
:::

For a bounce or a domain that can't receive mail, their [[ui globals.terms.attribs]] record why and when, as `auto_blocklist_reason` and `auto_blocklist_time`.

## Enabling someone

Open the contact, set their status to [[ui subscribers.status.enabled]], and save. If only they can undo it, or nobody can, the option is off and the page says why.

Enabling doesn't put them back on their lists: blocklisting marked them unsubscribed from each one. On their [[ui globals.terms.lists]] tab, choose [[ui subscribers.reSubscribe]] in a list's menu (**⋮**), but only if they want your e-mail again.

## What stays true

- Deleting a contact and adding them again doesn't undo an unsubscribe or a complaint. Your center remembers them, even after the contact is gone.
- Blocklisted contacts can't be deleted together, so that nobody's opt-out is forgotten. One at a time is allowed.
- Transactional e-mails, such as receipts, still reach people who unsubscribed, but not anyone who complained or bounced, or whose domain can't receive mail.
