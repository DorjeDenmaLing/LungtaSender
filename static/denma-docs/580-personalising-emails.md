---
title: Personalising e-mails
section: Campaigns
level: advanced
summary: Put each person's name and details in a campaign, with template tags and a few functions.
---

A template tag is written between `{{` and `}}`. As each e-mail is sent, the tag is replaced by what it names: the person's first name, your center's address, today's date.

## The person's details

| Tag | What it writes |
|---|---|
| `{{ .Subscriber.FirstName }}` | Their first name |
| `{{ .Subscriber.LastName }}` | Their last name |
| `{{ .Subscriber.Email }}` | Their e-mail address |
| `{{ .Subscriber.Attribs.city }}` | One of their [[ui globals.terms.attribs]], here `city` |

In the [visual builder](/docs/the-visual-builder), **Insert their name** puts in their first name or their full name.

Someone who gave no name may be named from their e-mail address, so their "first name" may be part of it, or have no name, so nothing is written. Check your contacts' names before greeting people by name.

## Your center and the campaign

| Tag | What it writes |
|---|---|
| `{{ CenterName }}` | Your center's name |
| `{{ .Campaign.Subject }}` | The campaign's subject |
| `{{ .Campaign.Attribs.key }}` | A value from the campaign's [[ui globals.terms.attribs]] tab, here `key` |
| `{{ Date "January 2, 2006" }}` | Today's date. `{{ Date "2006" }}` gives the year |
| `{{ ManageURL }}` | The address of the page where they choose which lists they get |

The footer's tags are on [the footer](/docs/the-footer). The template editor's **Template tags** list has them all, and copies one when you click it.

## Campaign attributes

A campaign's [[ui globals.terms.attribs]] tab holds values written as JSON, such as:

```
{"date": "Saturday 6 June", "teacher": "Acharya Jane"}
```

`{{ .Campaign.Attribs.teacher }}` then writes "Acharya Jane". It's useful in a template shared by many campaigns.

## Functions

A few functions change what a tag writes, after a `|`:

| For | Functions |
|---|---|
| Choosing | `default`, `empty`, `coalesce`, `ternary`, `contains`, `hasPrefix`, `hasSuffix` |
| Text | `upper`, `lower`, `title`, `trim`, `trimAll`, `trimPrefix`, `trimSuffix`, `trunc`, `abbrev`, `initials`, `plural` |
| Dates | `date`, `dateInZone`, `htmlDate`, `now`, `toDate`, `duration`, `ago` |
| Numbers | `add`, `add1`, `sub`, `mul`, `div`, `mod`, `round`, `ceil`, `floor`, `max`, `min`, `int`, `int64`, `float64`, `atoi`, `toString` |
| Attributes | `get`, `hasKey`, `dig`, `first`, `last`, `join` |
| Writing | `print`, `printf`, `replace`, `html`, `js`, `urlquery` |

For example, `{{ .Subscriber.FirstName | upper }}`, or a line shown only to some:

```
{{ if eq .Subscriber.Attribs.member "yes" }}Thank you for being a member.{{ end }}
```

With these come the template language's own words, such as `if`, `else`, `eq` and `len`. Other functions aren't available, and a campaign that uses one isn't saved. Each e-mail's text has limits on its size and how long it takes, so a template can't hold up sending.

::: warn
Preview and test a campaign with tags before sending it. A tag written wrongly stops the campaign from being saved or sent. A tag for a value someone doesn't have writes nothing in the e-mail, but `<no value>` in the subject.
:::
