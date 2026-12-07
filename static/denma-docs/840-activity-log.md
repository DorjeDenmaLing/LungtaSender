---
title: Activity log
section: Running your center
level: advanced
summary: See every change made in your center, sign-ins and exports, with who did it, when and from where.
where: /admin/activity Activity
needs: center:manage
covers: denma.activity
---

[[go /admin/activity Activity]] records what's done in your center, newest first:

- every change, by a person in the admin, an MCP key, an API key or a Server webhook;
- each time someone signs in to your center or switches to it;
- exports of contacts.

Pages people only look at aren't recorded.

Each entry says when, who, what and from which IP address. **Details** shows the request. A change that failed is marked, with its error code. **Older** loads more.

Seeing it needs the permission above, **Manage Config**.

## Who

- A person in the admin shows by name and username.
- Something done by an AI assistant shows the key's user, "via" the MCP key. See [AI assistants and MCP keys](/docs/ai-assistants-and-mcp-keys).
- The [sending API](/docs/the-sending-api) and [Server webhooks](/docs/website-sign-up-webhooks) show by key or webhook, and how the request went, never what it held.
- A change by one of the hub's superadmins is marked superadmin, with their name.

What people do themselves, such as signing up through your website's forms, unsubscribing or confirming, isn't in the log. Their contact's page shows when they unsubscribed, and their consent is in their attributes. See [consent](/docs/consent).

## Searching

Type a name, username, action or IP address in the search box and choose search. Actions name what they changed, so a campaign's or list's name finds its changes too.

::: figure activity-log-search.webp
The activity log searched for what was created: when, who, what, and from which address.
:::

## What's kept

Requests about contacts are kept without their addresses, names, attributes or searches. Changes to people in the admin keep their details, for accountability. Passwords, keys and tokens are never kept. Entries are deleted after a time set for every center, a year to start with.
