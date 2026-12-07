---
title: Templates
section: Templates and automations
level: basics
summary: The looks your campaigns start from: making one, keeping the footer in it, previewing it and choosing the default.
where: /admin/templates Campaigns → Templates
needs: templates:get
covers: campaigns.templates
---

A template is the look a campaign starts from: your logo, colors and fonts, and the footer every e-mail must have. A visual campaign starts from a visual template. In an HTML template, the campaign's own text goes where `{{ template "content" . }}` is.

[[go /admin/templates Campaigns → Templates]] lists your center's templates. Seeing them needs the permission above; changing them needs `templates:manage`.

## The kinds of template

| Kind | What it's for |
|---|---|
| Campaign / Visual | Campaigns and automations, made in the visual builder |
| Campaign / HTML | Campaigns written as rich text, HTML or Markdown, in a code editor |
| Transactional | E-mails another system sends through your [sending API](/docs/the-sending-api), such as receipts. They have their own subject |
| Design | The look of your automatic e-mails and public pages. There's one, and [it works differently](/docs/the-center-design) |

## Making a template

1. Open [[go /admin/templates Campaigns → Templates]] and choose [[ui globals.buttons.new]].
2. Type a name and choose the kind from the menu next to it. A new template starts as Campaign / Visual.
3. Build it in the visual builder, or write its HTML.
4. Choose [[ui templates.preview]] to see it, then [[ui globals.buttons.save]].

To start from one you already have, choose [[ui globals.buttons.clone]] in its menu (**⋮**) on the list.

An HTML template should have `{{ template "content" . }}` exactly once: it's where each campaign's text goes.

::: note
Saving keeps you in the editor. If you leave with changes you haven't saved, the admin asks whether to save them first.
:::

## The footer

Every campaign and automation e-mail has to carry your center's footer: an unsubscribe link, a "view in browser" link, and your postal address, website and contact e-mail. A campaign or visual template that lacks any of them isn't saved, and the message names what's missing.

Under the editor, a folded list called **Template tags** shows every tag the template can use. Click one to copy it. The required ones are marked as you edit, and the title counts how many are missing. `{{ CenterFooter }}` writes the two links at once. [The footer](/docs/the-footer) has the details.

::: figure templates-tags.webp
Template tags, each required one marked when the template has it.
:::

## Images

In a visual template, an image block can take a file from [[go /admin/campaigns/media Media]], where your center's uploads are kept. See [images and files](/docs/images-and-files).

## Previewing

[[ui templates.preview]] is in the editor and in each template's menu on the list. It shows the template with sample content, so check it again after changing the logo or the footer.

## The default templates

Two templates are the defaults:

- **Default (visual)** is what a new campaign starts from.
- **Default (HTML)** is used by rich text, HTML, Markdown and plain-text campaigns that don't choose another.

To change either, open the template's menu on the list and choose [[ui templates.makeDefault]]. On a visual template it makes that the default for new campaigns. On an HTML template it makes that the default for the other kinds.

::: figure templates-list.webp
A template's menu, with Set default.
:::

::: note
A default template can't be deleted. Choose another default first.
:::

## Deleting

Choose [[ui globals.buttons.delete]] in a template's menu. The defaults and the center's design can't be deleted.

[Edit history](/docs/edit-history) keeps each save of a template, and lets you go back to one.
