---
title: Importing consent and opt-outs
section: Contacts
level: advanced
summary: Bring over when people agreed, and who unsubscribed or bounced, from another system.
where: /admin/subscribers/import Contacts → Import
needs: subscribers:import
---

Moving from another system, you bring its history too: when each person agreed, and who unsubscribed or bounced there. Your center then treats them as if it had happened here. Start with [importing contacts](/docs/importing-contacts). From Mailchimp, see [importing from Mailchimp](/docs/importing-from-mailchimp) instead: its export is read as it is.

## Keeping the consent dates

When people subscribed elsewhere, that system knew when and how. An import can keep it as their consent record.

1. Put each person's `consent_at` and `consent_source` in the `attributes` column: `"{""consent_at"": ""2019-03-04 15:22:10"", ""consent_source"": ""Mailchimp sign-up form""}"`.
2. On the import page, leave [[ui "Keep the consent dates in the file"]] on, as it is to start with.
3. Check the preview's *Consent records*: how many keep theirs, and why the rest don't.

A record is kept only when it's good:

- The date reads like `2019-03-04` or `2019-03-04 15:22:10`. Without a time zone, it's read as UTC.
- The date isn't after the import, nor before 1990.
- The source isn't blank, and isn't over 200 characters.

A row without a good record is still imported, without one. Someone who already has a consent record keeps theirs. Someone you already have, without one, gets the file's only if [[ui import.overwriteUserInfo]] is on.

Your center notes which import each record came from. Other columns aren't read: put the date in the attributes. A Mailchimp export needs none of this: see [importing from Mailchimp](/docs/importing-from-mailchimp).

::: warn
A consent record says the person agreed. Keep only dates the other system really recorded.
:::

## Importing who unsubscribed or bounced

1. Open [[go /admin/subscribers/import Contacts → Import]] and choose [[ui import.blocklist]] as the [[ui import.mode]].
2. Under **Why they're blocklisted**, choose the reason (below).
3. Choose the file, read the preview, and choose [[ui import.upload]].

Everyone in the file is blocklisted. Contacts you already have are only blocklisted: their names, attributes and tags stay as they are. A blocklist import never starts automations.

| Reason | What it records |
|---|---|
| [[ui "An admin's choice"]] | An admin's blocklisting, which an admin can undo |
| [[ui "They unsubscribed themselves"]] | Their own unsubscribe: only they can subscribe again, by signing up and confirming |
| [[ui "Their address bounced"]] | A bounce, in this center only. An admin can still enable one on purpose |

Give the date it happened in the attributes, as `unsubscribed_at` or `bounced_at`, written as consent dates are. Without one, it's dated the day of the import. The preview says how many are dated each way.

::: note
With *They unsubscribed themselves*, someone you already have who consented here after their file date, for example by signing up again, is left as they are, on their lists. The preview counts them.
:::

See [unsubscribes](/docs/unsubscribes) for what an unsubscribe means in your center.
