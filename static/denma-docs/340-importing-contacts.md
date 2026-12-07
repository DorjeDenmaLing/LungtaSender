---
title: Importing contacts
section: Contacts
level: basics
summary: Add many contacts at once from a CSV file, and check what the import will do before it runs.
where: /admin/subscribers/import Contacts → Import
needs: subscribers:import
covers: subscribers.import
---

An import adds the people in a CSV file to your center and your lists. A preview shows what it will do before anything changes.

::: warn
Import only people who agreed to get your center's e-mail. Adding them to a list says they did.
:::

## The file

A CSV file, or a ZIP holding one, of up to [[limit request_max_mb]] MB, with a header row. Column names are in lowercase, as below:

| Column | |
|---|---|
| `email` | Needed |
| `first_name` and `last_name` | Or a single `name`, split at its first space |
| `attributes` | Optional: other details as JSON, with its quotes doubled |

For example:

```
email,first_name,last_name,attributes
jane@example.org,Jane,Doe,"{""city"": ""Halifax"", ""tags"": [""volunteer""]}"
sam@example.org,Sam,Lee,
```

Tags go in the attributes, as a list, like Jane's. Other columns are ignored. A row with no name is added without one, unless you turn on [[ui "Name contacts without a name from their address"]]: jane.doe@… then becomes Jane Doe.

Files saved by Excel on Windows are read too. The preview says so: check that the names look right. If your file separates columns with semicolons, as Excel does in some languages, type `;` in [[ui import.csvDelim]].

A Mailchimp export is read as Mailchimp saves it: see [importing from Mailchimp](/docs/importing-from-mailchimp).

## Importing

1. Open [[go /admin/subscribers/import Contacts → Import]].
2. Leave [[ui import.mode]] at [[ui import.subscribe]].
3. Choose the status on the lists: [[ui subscribers.status.unconfirmed]] or [[ui subscribers.status.confirmed]].
4. Choose the [[ui globals.terms.lists]] to add them to.
5. Choose the file, and read the preview that appears.
6. Choose [[ui import.upload]].

The page then shows the import's progress and log. Choose [[ui import.importDone]] when it's finished.

::: note
An import sends no opt-in e-mail. People imported unconfirmed to a double opt-in list get nothing from it until they confirm.
:::

## The preview

The preview changes nothing. It's made again whenever you change the file or a setting.

- **The file as read:** how many rows, the columns used and ignored, and lines with a problem, such as an address that isn't valid. If a line can't be read at all, the import stops there.
- **The first rows**, folded until you open them, as they'd be imported.
- **People:** how many are new, already in the center, or already on each list, and who won't be subscribed and why.
- **Tags:** each tag in the file, how many have it, and whether your center has it. A tag it doesn't have is left out, unless you tick *No, add it*.
- **Warnings** about what the import is set to do, such as people who won't get their tags.

::: figure importing-contacts-preview.webp
A file's preview, before anything is imported: its people, who stays blocklisted, and the tags it would add.
:::

## Who isn't subscribed

Nobody is subscribed against their wishes:

- Someone who unsubscribed from your center stays blocklisted. Only they can subscribe again.
- Someone who marked your e-mail as spam stays blocklisted for good.
- An address that bounced, or whose domain can't receive mail, is blocklisted. After the import, the domains are checked and the log says how many were blocklisted.
- Someone an admin blocklisted stays blocklisted.
- Someone the sending API added isn't added to lists until they sign up themselves.

## Contacts you already have

- [[ui import.overwriteUserInfo]], when on, gives them the file's names and attributes in place of theirs: attributes the file doesn't have are lost. A row with no name leaves theirs as it is, unless it's named from its address. They keep their own tags, get the file's too, and keep their consent record. When off, their details stay as they are.
- [[ui import.overwriteSubStatus]], when on, sets their status on the lists to the one you chose, even turning confirmed into unconfirmed. It would subscribe again those who unsubscribed from a list, unless they're blocklisted; the preview warns you.

## Automations

**Start automations for these people** is off to start with: people are added quietly. Turned on, the automations for these lists and tags start for them, e-mails included, and those e-mails count towards the daily limit. Its hint names the automations.

## Who can import

Importing needs the permission above and access to every list. Adding a file's new tags also needs `subscribers:manage`; without it, they're left out.

To import people who unsubscribed or bounced elsewhere, or to keep the consent dates in the file, see [importing consent and opt-outs](/docs/importing-consent-and-opt-outs).
