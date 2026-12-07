---
title: Campaign and automation reports
section: Analytics
level: basics
summary: How each campaign and automation did: delivered, opened, clicked, unsubscribed, bounced and complained.
where: /admin/analytics/campaigns Analytics → Campaigns
needs: campaigns:get_analytics
covers: analytics.campaigns, analytics.automations
---

[[go /admin/analytics/campaigns Analytics → Campaigns]] has a row for each campaign sent in the period you choose. [[go /admin/analytics/automations Analytics → Automations]] has one for each automation that sent e-mail, and a row for each e-mail of a series.

::: figure campaign-reports.webp
Campaign reports for 90 days, with a total for the period.
:::

## The columns

| Column | What it shows |
|---|---|
| **Sent** | Campaigns: the day it started. Automations: the e-mails sent |
| **Recipients** | Campaigns: the e-mails sent |
| **People** | Automations: the people its e-mails went to |
| **Delivered** | The share of e-mails that didn't bounce |
| **Opens** | People who opened it, and their share of those delivered |
| **Clicks** | People who clicked a link, and their share |
| **Click-to-open** | Of those who opened it, how many clicked |
| **Unsubscribes** | People who unsubscribed from this e-mail |
| **Bounces** | Hard and soft bounces |
| **Complaints** | People who marked it as spam, as a share of the e-mails counted for complaints (below) |

Hover over Click-to-open, Unsubscribes, Bounces or Complaints for what it counts. Someone who opened an e-mail three times counts once. An older campaign that didn't count opens shows —.

::: note
If the hub doesn't track each person's opens and clicks, opens and clicks count every one, not people.
:::

## Complaints

Only some providers, such as Outlook, Hotmail, Yahoo, AOL and Comcast, tell your center when someone marks an e-mail as spam. Gmail doesn't. So the complaint rate is complaints over the e-mails sent to those providers, as Amazon SES counts it. It should stay under 0.1%.

A rate marked * is over everything delivered (for an automation, over the people it went to), as its providers are no longer known: they're kept 90 days. It can't be set beside the 0.1%.

See [complaints](/docs/complaints) for your center's rate over time.

## Opening one

A campaign's or automation's name opens it on [Explore](/docs/explore), with its opens and clicks over time and each link's clicks. The link beside it opens the campaign or automation itself.

::: note
Opens are approximate: e-mail apps that block images aren't counted, and Apple Mail opens most e-mails by itself.
:::
