---
title: Your first campaign
section: Getting started
level: basics
summary: Write a campaign, send yourself a test, and send it to a list, step by step.
needs: campaigns:manage, campaigns:send
---

This walks through one campaign from start to finish. Each step links to the page that says more.

## Before you start

- Your center's postal address, website and contact e-mail are on [[go /admin/center Config → General]]. Every campaign needs them in its footer. If they're missing, a notice says so: ask your center's admins. See [your center's details](/docs/center-details).
- You have a list with people on it. See [lists](/docs/lists).
- You're a contact of your center yourself, on a list you can see, for the test: add yourself if not. See [adding a contact](/docs/adding-a-contact).

## 1. Make the draft

1. Open [[go /admin/campaigns/new Campaigns → New campaign]].
2. Give it a [[ui globals.fields.name]], such as "October newsletter", and a [[ui campaigns.subject]].
3. Under [[ui globals.terms.lists]], choose the list it goes to.
4. Leave the [[ui campaigns.format]] as [[ui campaigns.contentType.visual]], and choose [[ui campaigns.continue]].

::: figure first-campaign-new.webp
A new campaign's name, subject, preview text and sender.
:::

The draft is saved, and its content opens. See [writing a campaign](/docs/writing-a-campaign).

## 2. Write it

The e-mail starts from your center's default template, with its look and footer. Click a block to change its text and settings. To add a block, hover between two blocks and choose **+**. Keep the footer: a campaign can't be sent without it. See [the visual builder](/docs/the-visual-builder).

To greet each person by name, use **Insert their name** on a text block's toolbar. See [personalising e-mails](/docs/personalising-emails) for what someone with no name gets.

Choose [[ui globals.buttons.saveChanges]] as you go.

## 3. Test it

1. Choose [[ui campaigns.preview]] to see it as it will be sent.
2. Choose [[ui campaigns.sendTest]], type your own address, press Enter, and choose [[ui campaigns.send]].
3. Open the test in your inbox, and check the links, the images and how it looks on your phone.

See [testing and sending](/docs/testing-and-sending).

## 4. Send it

1. On the [[ui globals.terms.campaign]] tab, choose [[ui campaigns.start]].
2. Check what the box says: the subject, who it's from, the list, and how many people it goes to.
3. Choose **Start sending now**.

::: figure first-campaign-start.webp
Before it starts, a campaign shows what it is, who it goes to and how many people.
:::

Or, to send it later, turn on [[ui campaigns.sendLater]] on the [[ui globals.terms.campaign]] tab, choose the time, and choose [[ui campaigns.schedule]].

::: warn
Once it's started, it can be paused or cancelled, but e-mails already sent can't be taken back.
:::

## 5. See how it did

[[go /admin/campaigns Campaigns → All campaigns]] shows it sending. Once it's done, [[ui globals.terms.analytics]] in its menu (**⋮**) shows who opened it, who clicked, who unsubscribed, and any bounces and complaints. See [campaign and automation reports](/docs/reports).
