---
title: Other names for a tag
section: Contacts
level: advanced
summary: Let other systems give a tag by their own name for it, such as "on-land" for "on land".
where: /admin/subscribers/tags Contacts → Tags
needs: subscribers:manage
---

Other systems that sign people up for you, such as Retreat Guru, may name a tag their own way. Give the tag those names as *other names*, and anyone they sign up with one gets your tag.

## Adding other names

1. Open [[go /admin/subscribers/tags Contacts → Tags]].
2. In the tag's menu (**⋮**), choose [[ui "Other names"]].
3. Type the names, separated by commas, and choose [[ui globals.buttons.save]].

The tag then shows them under its name, as "also on-land".

::: note
A tag can have up to [[limit tag_other_names]] other names. Renaming the tag keeps them.
:::

## What they do

An other name gives the tag when people are tagged by a sign-up webhook, an import, or a contact's attributes. Everywhere else in the admin, such as the Tags action on Contacts, campaigns, automations and searches, use the tag's own name.

::: warn
Another name can't be the name of a tag, and it belongs to one tag only.
:::

Changing tags needs access to every list, as well as the permission above.
