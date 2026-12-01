---
title: Opt-in e-mails
section: Consent and unsubscribes
level: advanced
summary: When your center e-mails someone to confirm their subscription, and why it only does so when they asked.
---

An opt-in e-mail asks someone to confirm that they want your e-mails. Its link confirms their subscription to your double opt-in lists, and your center records when.

An e-mail asking for consent is itself an e-mail the person must want. So your center sends one only to someone who asked.

## When one is sent

- **Someone signs up** to a double opt-in list, on your [sign-up form](/docs/sign-up-forms), a [website form](/docs/website-sign-up-webhooks), or another system that signs people up for your center.
- **Someone who unsubscribed signs up again.** They're sent a re-subscription e-mail instead, at most one a day. See [unsubscribes](/docs/unsubscribes).
- **You send it**, when someone has asked: open the contact and choose [[ui subscribers.sendOptinConfirm]] on their [[ui globals.terms.lists]] tab. See [adding and editing a contact](/docs/adding-a-contact).

The link works for [[limit resubscribe_days]] days. Until they use it, they get nothing from a double opt-in list.

## When none is sent

- Adding a contact, by hand or with Manage lists. They stay unconfirmed on a double opt-in list until they confirm.
- Imports, moves between lists, and changes made through a key.
- There are no opt-in campaigns: a campaign can't be sent to everyone unconfirmed to ask them, since they didn't ask for it.

## Limits

- One address gets at most [[limit optin_per_day]] of these e-mails a day, from all centers together. Re-subscription e-mails count too. Past that, no more go that day, and the sign-up's answer stays the same.
- Your center's admins can send at most [[limit admin_optin_per_day]] a day in all. Past that, the button is refused until the next day, and your center's admins and the hub's superadmins are told.
- Your center's website forms send at most [[limit form_consent_per_day]] a day together, and the other systems that sign people up for it another [[limit server_consent_per_day]].

::: note
Before an opt-in e-mail goes, the address's domain is checked. If it definitely can't receive mail, the contact is blocklisted and nothing is sent. Common providers, such as Gmail and Outlook, aren't looked up.
:::

## What they see

The e-mail and the page its link opens have your [center's design](/docs/the-center-design). Confirming subscribes them to the double opt-in lists they hadn't confirmed. Their contact then records when, under `consent_confirmed_at`. See [consent](/docs/consent).
