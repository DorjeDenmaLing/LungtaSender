---
title: Audience
section: Analytics
level: basics
summary: How many people your center reaches, how that changes, and how each mailbox provider's people read your e-mail.
where: /admin/analytics/audience Analytics → Audience
needs: campaigns:get_analytics
covers: analytics.audience
---

[[go /admin/analytics/audience Analytics → Audience]] shows your audience over a period: the last 7, 30 or 90 days, the last 12 months, the year so far, or dates you choose.

Analytics needs the permission above. This page also needs permission to see contacts. Audience growth needs `bounces:get` too, and mailbox providers `campaigns:get`.

## Audience growth

::: figure audience-growth.webp
Audience growth over 90 days: each week's new contacts above the line, and those who unsubscribed, bounced or complained below it.
:::

| Figure | What it counts |
|---|---|
| **Subscribed** | Contacts who get your e-mail now: enabled, and subscribed to at least one list. Someone who hasn't yet confirmed a double opt-in list isn't counted, nor someone only sent a campaign through the sending API, who hasn't consented |
| **New** | Contacts added in the period and subscribed to a list, counted as Subscribed is. An import counts on the day it ran |
| **Unsubscribed** | People who unsubscribed in the period. Bounces aren't counted here |
| **Bounced or complained** | People taken off after a bounce or a spam complaint |
| **Net change** | New, less those who unsubscribed, bounced or complained |

Beside each figure but Subscribed, how many more or fewer than in the period before. Hover over a figure's name for what it counts.

## Mailbox providers

How the people at each mailbox provider read your campaigns in the period. The providers are Gmail, Microsoft (Outlook, Hotmail, Live), Yahoo / AOL, Apple iCloud, and Other, which includes organizations' own domains.

::: figure mailbox-providers.webp
Mailbox providers: ⚠ marks an open rate under half of everyone else's.
:::

| Column | What it counts |
|---|---|
| **Subscribed** | Its subscribed contacts now |
| **Received** | The e-mails its people received, from the latest 20 campaigns in the period that count opens. Someone who got three counts three times |
| **Open rate** and **Click rate** | Their share of the e-mails received |
| **Unsubscribed** | How many of its people unsubscribed in the period |

Choose a provider to see each campaign it received. A ⚠ marks a provider, or one of its campaigns, whose open rate was less than half of everyone else's, once enough e-mails went out to compare. It can mean the provider put your e-mail in spam.

::: note
Apple Mail opens e-mails by itself for most of its users, so Apple iCloud's open rate runs high. It's marked *, and never marked ⚠.
:::

A campaign's name opens it on [Explore](/docs/explore).
