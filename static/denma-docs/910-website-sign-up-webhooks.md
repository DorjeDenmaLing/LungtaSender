---
title: Website sign-up webhooks
section: Connecting other systems
level: advanced
summary: Let a form on your website sign people up to your lists, and turn on a webhook shared by many centers.
where: /admin/center/webhooks Config → Webhooks
needs: center:manage
covers: config.webhooks
---

A sign-up webhook lets a website or another system sign people up to your lists. [[go /admin/center/webhooks Config → Webhooks]] shows the ones your center has, with how often each has been used.

| Kind | For | Who makes it |
|---|---|---|
| Form webhook | A sign-up form on your website. Everyone confirms by e-mail. | Your center's admins |
| Shared webhook | A system that signs people up at many centers, such as the Shambhala Database | Made by the hub; your admins turn it on |
| Server webhook | A system that already has people's consent, such as a registration form's newsletter box | Superadmins only |

## Making a Form webhook

1. Open [[go /admin/center/webhooks Config → Webhooks]] and choose [[ui "Add Form webhook"]].
2. Give it a name, such as "Newsletter form on our website".
3. Under [[ui "Lists"]], tick the lists the form signs people up to. Only double opt-in lists are offered, so everyone confirms first.
4. Choose any tags. *Tags for everyone* are given to everyone who signs up. *Tags a request may give* are the only tags the form may ask for.
5. Set *Sign-ups an hour* a little above what the form really gets.
6. Choose [[ui "Save"]], then copy the address that appears into the form.

::: warn
The address is shown once. If it's lost, or someone who shouldn't have it has seen it, give the webhook a new address and update the form: the old one stops working at once.
:::

The page has steps for setting up a form in Gravity Forms, under [[ui "Setting up a form"]]. Turn on the form's spam protection: otherwise bots can make your center e-mail strangers.

If your center has no double opt-in list yet, make one on [[go /admin/lists Lists → All lists]] first.

## What a sign-up does

- The person is sent the confirmation e-mail, and is subscribed once they click its link. A form can't say someone has agreed already.
- The answer is "check your e-mail" whether the address is new, already on the list or blocklisted. It never says which, or why. Another answer comes only when the request can't be used: an address that isn't valid or whose domain can't receive e-mail, a consent box left unticked, or a limit reached.
- Someone who unsubscribed is subscribed again only when they confirm the re-subscription e-mail they're sent. See [unsubscribes](/docs/unsubscribes).
- A name, attributes and tags the form gives are kept only when it adds a new contact. Someone who's already a contact keeps their record, and gets the lists and the webhook's *Tags for everyone*.
- Tags the form asks for must be among the ones you chose. A tag's [other names](/docs/other-names-for-tags) work here too.

## Limits

A Form webhook takes at most [[limit webhook_signups_hour]] sign-ups an hour to start with, and up to [[limit webhook_signups_max]] if you raise it. Past it, sign-ups are refused until the hour is over, and your admins are told once a day.

Your Form webhooks together can send at most [[limit form_consent_per_day]] confirmation e-mails a day. Past that, sign-ups are refused until tomorrow. Each address is also sent at most [[limit optin_per_day]] opt-in e-mails a day, by all centers together. See [what's limited](/docs/limits).

## Turning on a shared webhook

A shared webhook is made by the hub for a system that signs people up at many centers. It does nothing in your center until you turn it on and choose where it may sign people up.

1. Open [[go /admin/center/webhooks Config → Webhooks]]. Under [[ui "Shared webhooks you can turn on"]], choose [[ui "Turn on"]] beside it.
2. Tick the lists it signs people up to.
3. Choose its tags, as for a Form webhook.
4. Choose [[ui "Save"]].

You can change its lists and tags later with [[ui "Edit"]]. Its name, secret and whether it may add tags belong to the hub. To stop it, choose its bin button: it then can't sign anyone up in your center until you turn it on again.

Because the system vouches that people agreed, it can subscribe them without a confirmation e-mail. Your center's rules still apply:

- Someone who unsubscribed is subscribed again at once only if the system gives a record that they agreed since. This is done for at most [[limit webhook_resub_per_day]] people a day; the rest are sent the re-subscription e-mail, and your admins are told.
- It sends at most [[limit server_consent_per_day]] consent e-mails a day for your center.
- If it may add tags, it adds at most [[limit tags_created_per_day]] new tags a day, and only gives the tags it added itself, never another of your center's.
- Someone it signed up who later unsubscribes, complains, bounces or is blocklisted in your center is reported back to it.

::: ask-superadmins
Server webhooks, and the secret of a shared webhook, are made and changed only by the hub's superadmins. You see them here but can't change them.
:::

## For developers

[[ui "Reference, for developers"]] at the foot of the page describes each webhook's address and fields as OpenAPI 3.1.
