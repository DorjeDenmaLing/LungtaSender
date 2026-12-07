---
title: Explore
section: Analytics
level: advanced
summary: Chart the opens, clicks, bounces and complaints of chosen campaigns and automations, hour by hour or day by day, and see which links people clicked.
where: /admin/campaigns/analytics Analytics → Explore
needs: campaigns:get_analytics
covers: analytics.explore
---

[[go /admin/campaigns/analytics Analytics → Explore]] looks closely at one campaign or several, side by side.

1. Under **Campaigns and automations** (or **Campaigns**), choose what to look at. Automations that send e-mail show as "Automation: name".
2. Choose the dates from and to, in your computer's time zone.
3. Choose [[ui globals.buttons.view]].

A name on [campaign and automation reports](/docs/reports) or [audience](/docs/audience) opens it here with its dates set.

## What it shows

- [[ui campaigns.views]]: opens, by day or by hour for a short range.
- [[ui campaigns.clicks]]: clicks on its links.
- [[ui globals.terms.bounces]]: hard and soft bounces, in two colours.
- **Complaints**: each complaint in the period, the latest 500, with when and which e-mail. Roles that can see bounces and every list also see who, linked to their contact, except for automations.
- [[ui analytics.links]]: each link, with how many people clicked it.

With several chosen, the opens and clicks charts stack them in colours, and a ring beside each chart shows how they compare. The **?** beside each heading says what it counts.

::: figure explore.webp
Two campaigns over three days, by hour: their opens stacked in two colours, and the ring comparing them.
:::

A range of a week or more is shown by day, a shorter one by hour, in your center's time zone (Config), which may not be yours.

::: note
Opens are approximate: e-mail apps that block images aren't counted, and Apple Mail opens most e-mails by itself. If the hub doesn't track each person, opens and clicks count every one, and the page says so.
:::
