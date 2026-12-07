---
title: Automations
section: Templates and automations
level: basics
summary: E-mails and changes that happen by themselves when someone joins a list, gets a tag or opens a campaign, such as a welcome series.
where: /admin/automations Automations
needs: automations:get
covers: denma.automations
---

An automation does something by itself when something happens to a contact. When someone joins your newsletter list, it can welcome them, a week later send a second e-mail, and move them on to another list. [[go /admin/automations Automations]] lists your center's, with whether each is on, how many people it has run for, and when it last ran.

::: figure automations-list.webp
The automations, with whether each is on, how many people it has run for and when it last ran.
:::

Seeing automations needs the permission above. Making and changing them needs `automations:manage`.

## Making one

1. Open [[go /admin/automations Automations]] and choose [[ui globals.buttons.new]].
2. Give it a name, such as "Welcome". Contacts never see it.
3. Choose when it's set off, below.
4. Choose what it does: lists and tags, an e-mail, or both.
5. Tick **Turn it on when it's saved** if it should start now, then choose [[ui globals.buttons.save]].

## When it runs

[[ui "It's set off when"]] someone:

::: figure automations-when.webp
What sets an automation off, how long it waits, and the tags people must have or not.
:::

- confirms a double opt-in list you choose;
- joins a single opt-in list you choose;
- gets a tag you choose, however they get it: by hand, a webhook, another automation, or an import that says to;
- opens a campaign you choose;
- clicks a link in a campaign you choose.

Someone an admin adds to a list with Manage lists, or moves to it, sets it off only if **Run the lists' automations** or **Run the new list's automations** is ticked. An import sets it off only if it says to. See [changing many contacts](/docs/changing-many-contacts).

Then choose when it acts: right away, or a number of minutes, hours or days later. [[ui "For each person"]] says whether it runs once for each person, or each time it happens.

Only what happens while it's on counts, not what happened before.

You can narrow it with **Only if they have the tag** and **Not if they have the tag**. These are checked when the wait is over: someone who doesn't fit is skipped.

::: note
Opens are approximate: some e-mail apps open every message by themselves, and others hide opens. An automation set off by opens or clicks runs only when the hub tracks each person's opens and clicks.
:::

## What it does

- **Add them to** lists. They're never added to a list they unsubscribed from, and are unconfirmed unless they've confirmed a subscription with your center.
- **Remove them from** lists. This isn't an unsubscribe: they're only taken off the list.
- **Give them the tag** or **Take away the tag**.
- **Send them an e-mail**, from a visual [template](/docs/templates), with its own subject and sender.

An automation set off by a tag or a campaign, or one that changes tags, needs permission to manage every list.

## A series of e-mails

[[ui "Add a follow-up e-mail"]] adds another e-mail, sent a set time after the one before, each with its own template and subject. An automation can send up to 10 follow-ups.

Before each follow-up, the person must still be subscribed to something, not blocklisted, and still meet the conditions. Otherwise the series stops for them. So a **Not if they have the tag** ends a series once they get that tag.

## Not too much e-mail

**Only if they've had no other e-mail from the center in the last** some days, up to 30, skips its e-mail for anyone who has just had a campaign or another automation's e-mail. Confirmations and transactional e-mails don't count. The series goes on to its next e-mail.

## Who gets its e-mails

An automation's e-mails follow the same rules as a campaign's:

- They need your center's [footer](/docs/the-footer). An automation isn't saved or turned on without it.
- They never go to anyone blocklisted, which includes everyone who unsubscribed.
- Contacts added by the [sending API](/docs/the-sending-api) are left out.
- They count opens and clicks, and wait for your center's sending hours.

People brought in by an import get automations only if the import said to. See [importing contacts](/docs/importing-contacts).

## Testing

Under **Send a test to**, choose which e-mail of the series and an address. The test is the e-mail as it is on the page, saved or not, filled in with that contact's details if the address is theirs.

## Following it

- The automation's page says how many times it ran and how many e-mails it sent. With follow-ups, it counts each e-mail: sent, waiting, failed, and stopped before it. Its [report](/docs/reports), with opens and clicks, is under Analytics.
- The **Schedule** on [[go /admin/automations Automations]] shows, day by day, who each automation has run for and who it's still to run for.
- Each contact's [[ui subscribers.activity]] tab shows the automations that ran for them.

To pause an automation, turn it off in its row. Follow-up e-mails already waiting go on when it's on again. People still in its first wait, and anything that happened while it was off, don't count.

::: warn
Turning an automation on e-mails people. Test it first, and check who it's set off by.
:::
