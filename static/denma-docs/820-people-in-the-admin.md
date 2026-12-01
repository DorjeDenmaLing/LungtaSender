---
title: People in the admin
section: Running your center
level: basics
summary: Add people to your center's admin, give them roles, disable them, send them a password reset, and remove them.
where: /admin/users Users → Users
needs: users:get
covers: users.users
---

[[go /admin/users Users → Users]] lists the people who can use your center's admin, with their role, address, when they were added and when they last signed in.

Seeing them needs the permission above. Adding and changing them needs `users:manage`.

Everyone has one account, whichever centers they work in: one sign-in, one password, one two-factor sign-in. Adding someone to your center gives them access to it, with the roles you choose. See [signing in](/docs/signing-in).

## Adding someone

1. Open [[go /admin/users Users → Users]] and choose [[ui globals.buttons.new]].
2. Type a [[ui users.username]]: how they're shown in your center. At least 3 letters, digits, dots, hyphens or underscores.
3. Type their [[ui globals.fields.name]] and their [[ui subscribers.email]].
4. Choose their **User role** and, if they need one, their **List role**. Only roles with no more than yours are offered. See [roles](/docs/roles).
5. Choose [[ui globals.buttons.save]].

They're e-mailed an invitation. Someone new gets a link to set their password, which works for 7 days, and the username they sign in with: usually the one you typed. Someone who already has an account is told they can now sign in to your center with it. Either way, they can also sign in with their e-mail address.

If the link runs out, send them a password reset link, below.

Your center's admins can add up to [[limit invites_per_day]] people a day.

## Changing someone

Open them from the list. You can change their username, name, roles and status here. A new username changes how they're shown in your center, not how they sign in. Their e-mail address, password and two-factor sign-in are theirs, changed on their own [[ui users.profile]].

- Set [[ui globals.fields.status]] to [[ui users.status.disabled]] to stop them using your center without removing them. Their account still works in their other centers.
- [[ui "Send a password reset link"]] e-mails them a link to choose a new password, for when they can't sign in. It works for 30 minutes, and replaces any link sent before. Their password stays as it is until they use it. Your center's admins can send 20 a day, and 3 an hour to one person.

## Removing someone

Choose [[ui globals.buttons.delete]] in their row's menu. They lose access to your center only: their account stays for any other center they work in.

::: note
You can only give out the permissions and lists you have yourself. You can't change or remove someone whose user role or list role gives more than yours.
:::

The hub's superadmins don't appear in your list, though they can open every center.
