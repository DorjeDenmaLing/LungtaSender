---
title: Bounces
section: Contacts
level: advanced
summary: See which e-mails couldn't be delivered or were marked as spam, and what that does to the contact.
where: /admin/subscribers/bounces Contacts → Bounces
needs: bounces:get
covers: subscribers.bounces
---

A bounce is an e-mail the receiving server sent back. [[go /admin/subscribers/bounces Contacts → Bounces]] lists your center's, newest first, with the contact, the campaign, where the bounce came from and its type.

## The types

| Type | What it means | What happens |
|---|---|---|
| [[ui bounces.hard]] | The address doesn't exist or can't take mail | The contact is blocklisted, and usually the address goes on a blocklist shared by every center |
| [[ui bounces.soft]] | A passing problem, such as a full mailbox | It's recorded |
| [[ui bounces.complaint]] | The person marked your e-mail as spam | The contact is blocklisted for good in your center |

Choose a type to see only those. Choose [[ui globals.buttons.view]] in a bounce's menu (**⋮**) to see what the server said.

::: ask-superadmins
What happens after a number of bounces of each type is set by the hub for every center.
:::

## A hard bounce

An address that bounced hard is blocklisted in every center that has it, and no sign-up, import or other system can add it again. An address whose domain can't receive mail is treated the same way.

An admin can still enable one in your own center on purpose, for example once the person has fixed their mailbox: open the contact and set them to [[ui subscribers.status.enabled]]. That changes only your center, and doesn't put them back on lists they were unsubscribed from. An address whose domain can't receive mail is blocklisted again at the next check, until its domain works.

## A complaint

A complaint is final in your center: nobody can subscribe or enable the address here again, by any path. Other centers aren't told, since the person may still want their e-mail.

Complaints matter for every center: too many put the sending of all of them at risk. See [complaints](/docs/complaints).

## Changing bounces

- [[ui globals.buttons.delete]] in a bounce's menu removes its record. It doesn't change the contact's status.
- Tick several and use the menu above the table to [[ui import.blocklist]] their contacts or delete the records.

The center's bounces need access to every list: seeing them needs the permission above, and changing them `bounces:manage`.
