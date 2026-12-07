---
title: Roles
section: Running your center
level: advanced
summary: Decide what each person can do, with user roles, and which lists they can reach, with list roles.
where: /admin/users/roles Users → User roles
needs: roles:get
covers: users.user-roles, users.list-roles
---

Each person in your admin has two roles:

- A **user role**, required: what they can do, such as see contacts, edit campaigns or start them.
- A **list role**, if they need one: which lists they can see or manage.

Seeing roles needs the permission above. Making and changing them needs `roles:manage`.

## User roles

[[go /admin/users/roles Users → User roles]] lists them. Every center has **Center Admin**, which can do everything a center can. Make others for people who need less, such as someone who only writes campaigns. **Clone** in a role's menu starts a new one from it.

1. Choose [[ui globals.buttons.new]] and give the role a name.
2. Tick its permissions, or [[ui globals.buttons.toggleSelect]]. The **?** beside each says what it allows. Those in red, **Change people**, **Change roles** and **Manage Config**, let someone change who has access or how your center is set up.

::: figure roles-permissions.webp
A role's permissions by group, with those that change who has access or how the center is set up in red.
:::
3. Choose [[ui globals.buttons.save]].

Some permissions come in two kinds: one for the lists someone's list role gives them, such as **See contacts on their lists**, and one for everything, such as **See all contacts**.

## List roles

[[go /admin/users/roles/lists Users → List roles]] lists them. To make one, choose [[ui globals.buttons.new]], name it, then pick each list and choose [[ui globals.buttons.add]]. For each list, tick **View**, **Manage** or both:

- [[ui globals.buttons.view]]: see the list, and its contacts and campaigns if their user role allows.
- [[ui globals.buttons.manage]]: also edit or delete it, and change its contacts and campaigns if their user role allows.

Someone with **See all lists** or **Manage all lists** in their user role has every list, whatever their list role says.

::: note
Some things need every list. Changing tags, sending to tags, automations set off by tags or campaigns, imports, and changing bounces need **Manage all lists**. Seeing your center's bounces and complaints needs **See all lists** or **Manage all lists**.
:::

## Changing and deleting

Changing a role changes it for everyone who has it, you included. A user role or list role can't be deleted while anyone has it: give them another first.

You can only give a role the permissions and lists you have yourself. A role with more than yours shows read-only, and says so.
