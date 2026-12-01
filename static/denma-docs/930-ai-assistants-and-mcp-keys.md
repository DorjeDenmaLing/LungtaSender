---
title: AI assistants and MCP keys
section: Connecting other systems
level: advanced
summary: Let an AI assistant, such as Claude, read and work in your center as one of its users, and know what it will and won't do.
where: /admin/center/mcp Config → MCP
needs: center:manage
covers: config.mcp
---

An MCP key lets an AI assistant work in your center. It can read your lists, contacts, campaigns and templates, and make changes, always as one user of your center. [[go /admin/center/mcp Config → MCP]] makes the keys and shows what each has done.

The assistant connects through the MCP server. Claude is the one it's made with, but any AI app that can use an MCP server can connect with a key.

## Making a key

1. Open [[go /admin/center/mcp Config → MCP]] and choose [[ui "Add key"]].
2. Name it for whose assistant uses it, such as "Jane's Claude".
3. Choose the user it works as. It's you, or a user whose role gives no more than yours.
4. Under *What it can do*, choose [[ui "Read only"]], [[ui "All the user can do"]], or tick what it needs. A key that only reads is the safest.
5. Tick **The assistant may see personal data** only if it needs contacts' addresses, names and attributes. Unticked, it sees stand-ins instead.
6. Tick [[ui "Usable from claude.ai"]] only for a user who wants to use Claude in the browser or the Claude apps. A user has one such key.
7. Set *Expires* if the key should stop on a day. It stops at the end of that day.
8. Choose [[ui "Save"]], then give the key to its user.

::: warn
The key is shown once. If it's lost, make a new one with [[ui "New key"]], or delete it and make another. If a key may have leaked, delete it.
:::

The page's [[ui "Using a key"]] section says how to connect Claude Code, claude.ai, or another AI app.

::: ask-superadmins
Connecting takes the MCP server's address and, for claude.ai, a setup that only the hub's superadmins have.
:::

## What a key does

- It acts as its user, and does only what both the key's permissions and the user's role give. A key can't do more than its user can, and it loses what their role loses.
- Every consent rule and limit applies, as if the user did it in the admin. An assistant can't re-subscribe someone who unsubscribed. See [consent](/docs/consent).
- What it does appears in the [[go /admin/activity Activity]] log under the user's name, marked "via MCP key".
- Test e-mails it sends go only to its user's own address.
- Adding or saving a contact through a key sends no opt-in e-mail, even to a double opt-in list.

## What keys never reach

These are done in the admin, whatever a key's permissions:

- API keys, MCP keys, webhooks and their secrets
- Settings, Maintenance, logs and the activity log
- Signing in, and your profile
- Users and roles
- Transactional e-mails
- The e-mails asking for consent: opt-in and re-subscription e-mails

A key can read your center's details, but not change them.

## It asks before it acts

The assistant doesn't do these until the person has said yes to a summary of exactly what will happen:

- starting a campaign, scheduling it, or sending it again;
- turning on an automation;
- deleting lists;
- deleting, blocklisting, unsubscribing or taking off lists more than one contact at once, by search or by choosing several.

The summary gives the campaign's name, subject and sender, how many it goes to, when, and what's in it, or how many people a change affects. Once they've said yes, the assistant goes ahead with a code that works only for that summary. It stops working if the campaign, its template, its lists or its tags change, or if more than a few more people would now be affected, and the assistant asks again.

What was agreed isn't changed afterwards. Through a key, a scheduled campaign, an automation that's on, and a template either uses can't be edited. To change one, set the campaign back to a draft or turn the automation off, change it, and ask again. Automations made through a key are made off.

::: note
These checks, and hiding personal data, are done by the MCP server, so they hold whichever assistant connects. How well an assistant shows the person the summary before giving the code is up to the assistant. Someone using a key directly, outside the MCP server, isn't asked and gets what its permissions give: give keys only to people who may see the contacts' data.
:::

## Changing or removing a key

- [[ui "Edit"]] changes its permissions, personal data, claude.ai use and expiry. Its user stays the same.
- [[ui "New key"]] gives it a new key and stops the old one.
- The bin button deletes it.

If a key's user loses a permission in their role, the key can't use it either, and its row says so.

A key makes at most [[limit mcp_per_minute]] requests a minute.
