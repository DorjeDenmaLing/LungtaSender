---
title: Campaigns
section: Campaigns
level: basics
summary: Find your center's campaigns, read where each one is, and pause, cancel, copy or delete one.
where: /admin/campaigns Campaigns → All campaigns
needs: campaigns:get
covers: campaigns.all
---

A campaign is one e-mail sent to your lists: a newsletter, an invitation, an announcement. [[go /admin/campaigns Campaigns → All campaigns]] lists your center's campaigns, newest first.

Each row shows the campaign's name, with its subject beneath if it's different, the lists and tags it goes to, its figures and its dates. Choose a status or a label in a row to see only those campaigns, or search by name or subject.

::: figure campaigns-list.webp
Your campaigns, with each one's status, lists, figures and dates.
:::

## Where a campaign is

| Status | What it means |
|---|---|
| [[ui campaigns.status.draft]] | Being written. It goes to nobody until it's started |
| [[ui campaigns.status.scheduled]] | It starts by itself at the date and time set |
| [[ui campaigns.status.running]] | It's being sent now |
| [[ui campaigns.status.paused]] | Sending stopped part way. It can go on, or be cancelled |
| [[ui campaigns.status.finished]] | Sending is over. Any it couldn't send are listed on its page |
| [[ui campaigns.status.cancelled]] | Stopped for good. Those not yet sent it never will be |

## The figures

- **Opened** and **Clicked** count people: someone who opened it three times counts once. A campaign sent without tracking each person shows [[ui campaigns.views]] and [[ui campaigns.clicks]] instead, which count times.
- [[ui campaigns.sent]] is how many it has been sent to, out of how many it goes to.
- [[ui globals.terms.bounces]] are the e-mails that came back. Choose the number to see them.
- **Not sent** appears when some e-mails couldn't be sent. See [testing and sending](/docs/testing-and-sending).

A campaign's full report is under [[ui globals.terms.analytics]] in its menu (**⋮**). See [campaign and automation reports](/docs/reports).

## A campaign's menu

The menu (**⋮**) on each row offers what fits the campaign's status:

::: figure campaigns-menu.webp
A draft's menu.
:::

- [[ui campaigns.preview]] shows the e-mail as it's sent.
- [[ui globals.buttons.edit]] opens it.
- [[ui campaigns.start]] or [[ui campaigns.schedule]], for a draft that's ready. See [testing and sending](/docs/testing-and-sending).
- [[ui campaigns.pause]] stops a running campaign for now, and [[ui campaigns.send]] goes on with a paused one.
- [[ui globals.buttons.cancel]] stops a running or paused campaign for good.
- [[ui globals.buttons.clone]] makes a new draft from it, to send something like it again.
- [[ui globals.buttons.delete]] removes it. To delete several, tick them and use the menu above the table.

::: warn
Deleting a campaign also deletes its opens, clicks and report. Its bounces are kept. To keep a record of what was sent, leave it, or cancel it instead.
:::

## Who can do what

What you can see and change depends on your role:

- Seeing campaigns needs `campaigns:get`, for campaigns to the lists you can see, or `campaigns:get_all`, for all of them.
- Writing, testing and deleting them needs `campaigns:manage`, for campaigns to the lists you manage, or `campaigns:manage_all`.
- Starting, scheduling, pausing and cancelling needs `campaigns:send` too. These e-mail people.

To start one, see [writing a campaign](/docs/writing-a-campaign).
