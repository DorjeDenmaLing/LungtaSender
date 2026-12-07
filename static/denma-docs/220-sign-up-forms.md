---
title: Sign-up forms
section: Lists
level: basics
summary: Make a form for your website that lets visitors join your lists, and know what they see.
where: /admin/lists/forms Lists → Forms
covers: lists.forms
---

A sign-up form lets people join your lists from your own website. This page makes the form's code for you to paste into your site.

## Making a form

1. Open [[go /admin/lists/forms Lists → Forms]].
2. Tick the lists the form should sign people up to.
3. If the page offers addresses under [[ui forms.redirectURL]], choose the page of your website to send people to afterwards. Without one, they stay on a confirmation page. To add your website's page there, ask the hub's superadmins.
4. Choose [[ui globals.buttons.copy]] and paste the code into your website.

::: figure sign-up-forms-page.webp
With a list ticked, the Forms page shows the code to paste into your website.
:::

The form asks for an e-mail address and, optionally, a name. People who don't give a name are named from the start of their address.

The page offers only lists that are public, double opt-in and not archived. If there are none, make one first: see [lists](/docs/lists).

::: ask-superadmins
Whether sign-up forms are available at all, whether they ask visitors to pass a captcha, and which pages a form can send people to afterwards are set by the hub.
:::

## What the person sees

They get a page saying an e-mail has been sent to confirm their subscription. It says the same for everyone: someone new, someone already on your lists, someone who unsubscribed. It never says whether your center had the address.

They join your list only when they open the link in that e-mail. Until then campaigns don't reach them. See [opt-in e-mails](/docs/opt-in-emails).

- Someone who unsubscribed earlier is sent an e-mail to re-subscribe, and stays unsubscribed until they use it. See [unsubscribes](/docs/unsubscribes).
- An address can be sent only [[limit optin_per_day]] of these e-mails a day. More sign-ups that day see the same page, and no further e-mail goes.
- An address whose domain can't receive e-mail is refused, with a message to check it.

::: note
If a form names no list, it signs people up to the center's public double opt-in lists.
:::

## Another way to sign people up

If the hub offers it, [[ui forms.publicSubPage]], at the top of the Forms page, opens a ready-made page with the same form, which you can link to.

A form of your own design can post to a sign-up webhook instead. See [website sign-up webhooks](/docs/website-sign-up-webhooks).
