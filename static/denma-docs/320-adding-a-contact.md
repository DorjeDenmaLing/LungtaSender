---
title: Adding and editing a contact
section: Contacts
level: basics
summary: Add one person by hand, change their details, see what they've been sent, and delete them.
where: /admin/subscribers Contacts → All contacts
needs: subscribers:manage
---

To add many people at once, [import them](/docs/importing-contacts) instead. To let people sign themselves up, use a [sign-up form](/docs/sign-up-forms).

## Adding a contact

1. Open [[go /admin/subscribers Contacts → All contacts]] and choose [[ui globals.buttons.new]].
2. Type their [[ui subscribers.email]], and their first and last names. Either name can be left blank.
3. Choose the [[ui subscribers.lists]] they're subscribed to.
4. Add any tags, and any other details under [[ui globals.terms.attribs]], written as JSON, such as `{"city": "Halifax"}`.
5. Choose [[ui globals.buttons.save]].

::: figure adding-a-contact-form.webp
A new contact, with a list, a tag and an attribute.
:::

The names are shown together as the contact's name. With both left blank, the name is made from the address. If the address is already in your center, the page says so.

::: note
Adding a contact never sends them an e-mail, even to a double opt-in list. They stay unconfirmed on it until they confirm. See opt-in e-mails.
:::

## Subscribing without their confirming

[[ui subscribers.preconfirm]] marks them confirmed on the lists you chose, so they get double opt-in lists' e-mails without being asked. It can be ticked once a double opt-in list is chosen. Use it only for people who have already agreed to get your e-mail. It isn't recorded as their own confirmation.

## If they've been here before

Someone who unsubscribed is blocklisted when you add them again, even if you deleted them in between, and even with another form of their address, such as one with a `+tag`. Only they can come back, by signing up again. See [unsubscribes](/docs/unsubscribes).

Someone who marked your e-mail as spam is blocklisted for good in your center: nobody can bring them back, not even themselves.

An address that has bounced hard, in any center, or whose domain can't receive mail, is blocklisted soon after you add it. See [bounces](/docs/bounces).

Someone the sending API added for one of its campaigns can't be put on your lists until they sign up themselves. Their page says so.

## Changing a contact

1. Choose a contact's e-mail or name on the Contacts page.
2. Change their details, tags or [[ui globals.terms.attribs]].
3. Choose [[ui globals.buttons.save]].

Saving never sends an e-mail. [[ui subscribers.status.blocklisted]] stops all e-mail to them. [[ui subscribers.status.enabled]] allows it again, unless they unsubscribed themselves or complained: then the option is off, and the page says so.

Blocklisting also marks them unsubscribed from every list, and enabling them doesn't put them back. Check the [[ui globals.terms.lists]] tab afterwards.

## Their lists

The [[ui globals.terms.lists]] tab shows each list they're on. Choose [[ui globals.buttons.manage]] to add them to lists or take them off. Each list's menu (**⋮**) has:

- [[ui email.optin.confirmSub]], on a double opt-in list they haven't confirmed. Use it only if they've agreed.
- [[ui subscribers.reSubscribe]], on a list they're unsubscribed from, when they're enabled.
- [[ui email.unsub]] and [[ui globals.buttons.delete]].

::: warn
Unsubscribing someone from one list, here or with Manage, unsubscribes them from every list and blocklists them. It's recorded as an admin's, so an admin can undo it.
:::

::: note
Your center sets the consent details, such as `consent_at` and `consent_source`, when someone consents. They show under Attributes, but you can't add or change them: anything you type there is ignored.
:::

## Sending the opt-in e-mail

If someone has asked to confirm a double opt-in list, you can send them the e-mail that asks them to.

1. Open the contact and choose the [[ui globals.terms.lists]] tab.
2. Choose [[ui subscribers.sendOptinConfirm]], and confirm.

The e-mail asks them to confirm the double opt-in lists they haven't confirmed yet. Blocklisted contacts can't be sent it. Send it only to someone who asked: an e-mail asking for consent is itself an e-mail they must want.

::: warn
Your center's admins can send at most [[limit admin_optin_per_day]] of these a day in all, and no address gets more than [[limit optin_per_day]] a day. Its link works for [[limit resubscribe_days]] days.
:::

## What they've been sent

The [[ui subscribers.activity]] tab shows the campaigns they've opened and the links they've clicked. Under E-mails sent it lists the latest e-mails your center sent them, kept for [[limit message_days]] days, and what the mail server answered: sent, not sent (with the error), or may have been delivered. That includes campaigns, tests, automations, confirmations and other messages. It also shows what your automations did for them.

## Deleting a contact

1. On Contacts, choose **⋮** at the end of their row.
2. Choose [[ui "Delete contact"]], and confirm.

This takes them off every list and erases their record and history. To take them off one list only, choose [[ui "Remove from list…"]] in the same menu, or [[ui "Remove from this list"]] when you're looking at a list.

Deleting doesn't undo an unsubscribe. Your center remembers that they opted out, so adding them again blocklists them.

::: warn
Deleting can't be undone. To delete several contacts at once, see [changing many contacts](/docs/changing-many-contacts).
:::
