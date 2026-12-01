---
title: The sending API
section: Connecting other systems
level: advanced
summary: Let another system, such as a member database or a booking system, send e-mail through your center with a key of its own.
where: /admin/center/api Config → API
needs: center:manage
covers: config.api
---

The sending API lets another system send e-mail through your center: a receipt or a password reset, or a campaign to addresses it gives. Each center has its own API and its own keys, made on [[go /admin/center/api Config → API]].

The API only sends. It never subscribes anyone: [sign-up webhooks](/docs/website-sign-up-webhooks) do that.

## Making a key

Give each system its own key, allowed only what it needs.

1. Open [[go /admin/center/api Config → API]] and choose [[ui "Add key"]].
2. Name it for the system that will use it, such as "Member database".
3. Under *What it can do*, tick what it needs:
   - send transactional e-mails;
   - send campaigns;
   - read events, which are the unsubscribes, complaints and bounces of the people it sends to.
4. For a key that sends, set its sender, its daily limit and its link domains (below).
5. Under *Used from*, list the IP addresses or host names it works from. A key then works nowhere else. This is recommended.
6. Choose [[ui "Save"]], then copy the key into the other system.

::: warn
The key is shown once. If it's lost, make a new one with [[ui "New key"]]: you choose how long the old one keeps working, from at once to a week, so the other system has time to change over.
:::

## What a sending key is held to

- **Its sender.** Every e-mail it sends comes from the key's sender, which the other system can't change. Left empty, it's your center's sender.
- **Reply-to.** The other system may give a reply-to address, but only one at your center's domains. Without one, your center's default reply-to is used.
- **Link domains.** Every link and image in what it sends must point to your center's own domains or to a domain you list under *Link domains*. A request with a link anywhere else is refused.
- **Its daily limit.** The most e-mails it can send in 24 hours. It also limits how many addresses the key can give and how many campaigns it can make in that time. Set it a little above what the system needs: your admins are told when it's reached.
- **An expiry date** is optional. The key stops at the end of that day, and your admins are reminded before.

::: ask-superadmins
A sender has to be one of the addresses the hub has given your center on a verified sending domain. Ask the hub's superadmins for another address or domain. The hub also sets the daily limit and send rate that every center shares.
:::

## Who it reaches

- **Transactional e-mails** (receipts, password resets) still go to people who unsubscribed, as they aren't marketing. They don't go to anyone who complained, bounced, or whose address can't receive mail.
- **Campaigns** skip everyone who unsubscribed, as well as those.
- **People it adds** are added to your center as contacts with no consent to your own e-mails. They can't join any list but the campaign's own until they sign up themselves and confirm. Tag campaigns and automations leave them out, and their contact page says so.
- Someone who unsubscribes from a campaign sent through the API unsubscribes from your whole center.

The other system must have its people's consent for the campaigns it sends, as your center would. Send what people need, whether or not they get newsletters, as transactional e-mails.

Requests name a template: the *Templates* card on the page lists the ones the API can use. Make them under [[go /admin/templates Campaigns → Templates]].

## Keeping an eye on it

The *Sending* card shows how many e-mails the center sent in the last 24 hours, and what was sent through the API on each day of the last week. What each key does is in the [[go /admin/activity Activity]] log, by key.

A key can also be given a *Notifications* address, which is told how its campaigns go and, if it reads events, of unsubscribes, complaints and bounces. Its signing secret is shown once.

If the center's hard bounces or complaints get too high, all its sending pauses by itself: its campaigns are paused, its automations wait, and the API's e-mails are refused. Password resets and other notices still go. The page says why.

::: ask-superadmins
Only the hub's superadmins resume it.
:::

## If a key may have leaked

Choose the bin button on its row. Its key stops working at once, and it can be restored for [[limit api_key_restore_days]] days. Tick [[ui "It may have leaked"]] to cancel its campaigns that haven't finished too. A restored key that leaked gets a new key: the old one never works again.

Without that tick, the campaigns it started carry on.

## For developers

[[ui "Reference, for developers"]] at the foot of the page describes the requests as OpenAPI 3.1, for Postman or a generated client.
