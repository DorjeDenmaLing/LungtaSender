---
title: Importing from Mailchimp
section: Contacts
level: basics
summary: Bring a Mailchimp audience over as Mailchimp exports it, with who unsubscribed or bounced.
where: /admin/subscribers/import Contacts → Import
needs: subscribers:import
---

An audience exported from Mailchimp is imported as it is: no need to change its columns. Your center reads who was subscribed, who unsubscribed and whose address bounced, and treats each as Mailchimp did.

## Exporting from Mailchimp

In Mailchimp, open the audience and export it. Mailchimp gives a ZIP file holding three CSV files: subscribed, unsubscribed and cleaned contacts. Keep the ZIP and its files' names as they are: a file's name and columns say what it holds.

## Importing

1. Open [[go /admin/subscribers/import Contacts → Import]].
2. Leave [[ui import.mode]] at [[ui import.subscribe]].
3. Choose [[ui subscribers.status.confirmed]], if they were getting your mail in Mailchimp.
4. Choose the [[ui globals.terms.lists]] for the subscribed contacts.
5. Leave [[ui "Keep the consent dates in the file"]] on, to keep when each agreed in Mailchimp.
6. Choose the ZIP file, and read the preview.
7. Choose [[ui import.upload]].

The preview lists the ZIP's files and how each is imported. The rest of it, the tags included, is about the subscribed contacts. Add the tags your center doesn't have yet, or they're left out.

## What each file does

| File | What happens |
|---|---|
| Cleaned | Marked as bounced in your center, dated when Mailchimp cleaned them |
| Unsubscribed | Recorded as having unsubscribed themselves, dated when they did: only they can subscribe again |
| Subscribed | Added to the lists you chose |

The cleaned and unsubscribed contacts are imported first, so someone in two files isn't subscribed. Someone already in your center who signed up again here after unsubscribing in Mailchimp is left as they are.

Each contact keeps their name (one without a name is added without one, unless you turn on [[ui "Name contacts without a name from their address"]]), tags and every other Mailchimp column, such as their opt-in IP address, in attributes named `mailchimp_…`. Their consent record is Mailchimp's confirm date, or its opt-in date, with "Mailchimp" and Mailchimp's source as how they agreed.

::: note
Mailchimp's archived and non-subscribed contacts aren't imported, nor a renamed file of subscribed contacts. The preview lists any file it leaves out.
:::

You can also import one of the CSV files on its own: each is read as the kind of file it is. A ZIP holding other files besides Mailchimp's is refused: import those on their own.

See [importing contacts](/docs/importing-contacts) for the preview and the import's settings.
