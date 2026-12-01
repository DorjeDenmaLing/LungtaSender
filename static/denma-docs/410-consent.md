---
title: Consent
section: Consent and unsubscribes
level: basics
summary: What consent means for your center's e-mail, what your center records, and who can subscribe whom.
---

Canada's anti-spam law (CASL) lets a center e-mail people only with their consent. The person gives it, and the person can take it back. Your center has to be able to show when and how they gave it.

The admin follows these rules for you. This page explains what you will run into.

## What your center records

A contact's page keeps the dates and sources of their consent under [[ui globals.terms.attribs]]:

| Attribute | What it says |
|---|---|
| `consent_at` | When they first consented |
| `consent_source` | Where they first consented, such as a sign-up form |
| `consent_confirmed_at` | When they confirmed a double opt-in list |
| `consents` | One entry for each registration, when another system signs them up |
| `resubscribed_at` | When they subscribed again after unsubscribing |

You can read these, but you can't change them. Only your center sets them, and saving a contact leaves them as they were.

::: note
An import can keep the consent dates in its file, if you tick the box that says so. See [importing consent and opt-outs](/docs/importing-consent-and-opt-outs).
:::

## Who can subscribe whom

- **People subscribe themselves.** On a sign-up form, someone chooses your lists. On a double opt-in list they then confirm by e-mail. See [sign-up forms](/docs/sign-up-forms).
- **Another system can vouch for them.** A website or registration system can sign someone up through a sign-up webhook. See [website sign-up webhooks](/docs/website-sign-up-webhooks).
- **You can add contacts to lists.** Add and import only people who have agreed to hear from your center. You can't add anyone who [unsubscribed](/docs/unsubscribes), or who marked one of your e-mails as spam.

## Contacts added by the sending API

When another system sends an e-mail through [the sending API](/docs/the-sending-api), the people it sends to become contacts with no consent. Their page says "Added by the API".

Until they sign up themselves and confirm, they can't join any list except their own campaign's. Adding them to a list does nothing. Campaigns to tags and automations leave them out.

## Related pages

- [Unsubscribes](/docs/unsubscribes): what happens when someone opts out, and how they come back.
- [Opt-in e-mails](/docs/opt-in-emails): the e-mails that ask people to confirm.
- [The blocklist](/docs/the-blocklist): why a contact is blocklisted, and what can be undone.
