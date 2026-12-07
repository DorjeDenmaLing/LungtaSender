---
title: Searching contacts
section: Contacts
level: advanced
summary: Find contacts by their lists, tags, status, what they've opened and more, with the filter builder or typed filters.
where: /admin/subscribers Contacts → All contacts
---

The search box above Contacts finds people by name or e-mail. With filters, it finds them by almost anything else: their lists, tags, status, when they joined, what they opened.

Whatever you search for, the page's bulk actions and export work on what it finds. See [changing many contacts](/docs/changing-many-contacts).

## With the filter builder

1. On [[go /admin/subscribers Contacts → All contacts]], choose the filter button beside the search box.
2. Choose whether people must match all or any of the conditions.
3. For each condition, choose a field, a condition and a value. Choose [[ui "Add condition"]] for another.
4. Choose [[ui "Search"]].

::: figure searching-contacts-builder.webp
Conditions for people on Newsletter who have the volunteer tag.
:::

The conditions are written into the search box as filters, which you can then change by hand. [[ui "Clear search"]] empties it.

::: figure searching-contacts-results.webp
The conditions as filters in the search box, and the people they find.
:::

## Typing filters

Plain words search names and e-mail addresses. Filters look like `tag:volunteer`.

| Filter | Finds |
|---|---|
| `email:gmail`, `name:smith` | Addresses or names containing it; `email=a@b.org` for an exact match |
| `domain:gmail.com` | Addresses at a domain; `domain:yahoo.*` for any Yahoo |
| `status:blocklisted` | By status: `enabled`, `disabled` or `blocklisted` |
| `list:"Weekly news"` | Subscribed to the list (not unsubscribed); `list:any`, `list:none` |
| `confirmed:X`, `unconfirmed:X`, `unsubscribed:X` | Their status on list X, or `any` list |
| `tag:volunteer` | With the tag; `tag:any`, `tag:none` |
| `created>30d`, `created<2024-01-01`, `updated:today` | When they were added or last changed |
| `opened:"Spring appeal"`, `opened:any`, `opened>90d` | Opened a campaign, or when |
| `clicked:X` | Clicked in campaign X, a link (starting `https://` or `www.`), or when |
| `bounced:hard` | Bounced: `hard`, `soft`, `complaint` or `any`, or when |
| `attr.city=Halifax`, `attr.age>=30`, `has:attr.city` | By an attribute |

Dates are a day, `today`, or a time ago: `30d` is 30 days ago (also `h`, `w`, `m`, `y`). So `created>30d` finds people added in the last 30 days.

## Combining them

- Terms are combined with AND: `list:Newsletter tag:volunteer` finds volunteers on Newsletter.
- `OR` finds either: `tag:volunteer OR tag:donor`. Lowercase `or`, `and` and `not` work the same way, so to search for the word, put it in quotes.
- `-` or `NOT` leaves out: `-status:blocklisted`.
- Brackets group: `list:Newsletter (tag:volunteer OR tag:donor)`.
- Put values with spaces in quotes: `list:"Weekly news"`.

For example, `list:Newsletter -opened>90d -status:blocklisted` finds people on Newsletter who haven't opened anything in 90 days.

::: note
If a search has a mistake, such as a list name that doesn't exist, the page says what's wrong instead of searching. A campaign named in part that matches several asks for its whole name.
:::

The filter button's [[ui "Typing filters"]] section has the same table. Lists and campaigns have their own search box, which works the same way with their own filters. A search finds only the contacts your role lets you see.
