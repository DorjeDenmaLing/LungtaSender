---
title: Complaints
section: Analytics
level: advanced
summary: Follow your center's spam complaint rate day by day, as Amazon SES and Gmail count it, and why it matters to every center.
where: /admin/analytics/complaints Analytics → Complaints
needs: bounces:get
covers: analytics.complaints
---

A complaint is someone marking your e-mail as spam. Mail providers watch how often it happens. Too many, and they send all of it to spam, or Amazon SES, which sends every center's mail, stops sending. So complaints at one center put every center's e-mail at risk.

[[go /admin/analytics/complaints Analytics → Complaints]] shows your center's complaint rates over the period you choose. Seeing it needs the permission above and access to every list, as the [bounces](/docs/bounces) do.

## The rates

- **Amazon SES's rate**: complaints over the e-mails SES counted, those to providers that report complaints, such as Outlook and Yahoo. Keep it under 0.1%. At 0.5% SES may stop sending.
- **Gmail's rate**: the share of your mail in Gmail inboxes that Gmail users reported as spam, from Gmail's Postmaster Tools, which can be 2 to 4 days behind. Keep it under 0.1%, and never let it reach 0.3%: Gmail then sends more of it to spam.

The page gives each rate over the period, Gmail's worst day, and a chart of each day's rates with a line at 0.1%. **By day** lists each day with anything sent or reported. Days are UTC days, as SES and Gmail count them.

::: note
A day's SES rate is drawn only when SES counted 100 or more e-mails that day. Complaints come in for days after a send, so one complaint over a handful of e-mails would look huge.
:::

::: ask-superadmins
The rates come from your center's own sending domains. A domain shared with other centers isn't counted here, and Gmail's figures need the hub connected to Gmail's Postmaster Tools.
:::

## Keeping it low

- Send only to people who asked for your e-mail, and recently. See [consent](/docs/consent).
- Make the subject and the sender plain, so people know who you are.
- Send old or unknown lists a little at a time. See [choosing who gets it](/docs/choosing-who-gets-it).
- Look at who complained after a campaign: [Explore](/docs/explore) lists each complaint.

Someone who complains is blocklisted for good in your center. See [the blocklist](/docs/the-blocklist).
