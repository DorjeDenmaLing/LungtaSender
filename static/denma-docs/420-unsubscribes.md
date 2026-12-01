---
title: Unsubscribes
section: Consent and unsubscribes
level: basics
summary: What happens when someone unsubscribes, and why only they can subscribe again.
---

Unsubscribing takes back consent. So when someone unsubscribes, they leave your whole center, not one list.

## What happens

Any unsubscribe does the same thing: the unsubscribe link in a campaign or an automation, the button on the unsubscribe page, and the one-click unsubscribe button that Gmail and Yahoo show on your e-mails. The person is:

- blocklisted in your center, and
- taken off every list your center has.

Other centers aren't affected. Someone who unsubscribes from you still gets another center's e-mail.

Their contact stays. Their page says "Unsubscribed" with the date, and their status can't be set back to Enabled.

## Coming back

Only the person can subscribe again. They do it in two steps:

1. They sign up again: on your [sign-up form](/docs/sign-up-forms), or on a website form that feeds your lists.
2. They confirm the e-mail they're sent.

That e-mail goes at most once a day to an address, and its link works for [[limit resubscribe_days]] days. When they confirm, they're subscribed to the lists they signed up for, not all the ones they left. An automation on those lists may still add them to another.

If someone asks you to add them back, point them to your center's sign-up form. It sends that e-mail.

::: note
A system such as Retreat Guru can also bring someone back, when their registration ticks the newsletter box. That is their new consent. A center's limit applies: past [[limit webhook_resub_per_day]] people a day, they're sent the e-mail instead, and your admins are told.
:::

::: ask-superadmins
Systems that sign people up for your center are set up by the hub's superadmins.
:::

## What nobody can do

An admin, an import, a bulk action or another system's API call can't subscribe someone who unsubscribed. Superadmins can't either.

Deleting the contact and adding them again doesn't work. Your center remembers that they opted out, even after the contact is gone, so they come back blocklisted and no e-mail is sent.

## E-mails they still get

Transactional e-mails, such as receipts and password resets, still reach people who unsubscribed, because they aren't marketing. They don't reach anyone who marked an e-mail as spam, whose address bounced, or whose domain can't receive mail.

See [the blocklist](/docs/the-blocklist) for the other ways a contact ends up blocklisted.
