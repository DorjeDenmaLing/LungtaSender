---
title: Writing a campaign
section: Campaigns
level: basics
summary: Make a campaign, fill in its subject, sender and lists, and write its content.
where: /admin/campaigns/new Campaigns → New campaign
needs: campaigns:manage
covers: campaigns.new
---

A campaign has two parts: who it goes to and how it's sent, on its [[ui globals.terms.campaign]] tab, and the e-mail itself, on its [[ui campaigns.content]] tab. A draft needs nothing filled in until it's sent, so you can start with either.

## Making one

1. Open [[go /admin/campaigns/new Campaigns → New campaign]].
2. Fill in what you know now. All of it can wait until you send.
3. Choose its [[ui campaigns.format]]. It's described below.
4. Choose [[ui campaigns.continue]]. The draft is saved, and its content opens.

A campaign without a name is called "Untitled campaign".

## The Campaign tab

::: figure writing-a-campaign-form.webp
The Campaign tab, from the campaign's name down to the lists it goes to.
:::

| Field | What it's for |
|---|---|
| [[ui globals.fields.name]] | Your name for it. It isn't in the e-mail, but may be in its links (below) |
| [[ui campaigns.subject]] | The e-mail's subject |
| **Preview text** | The sentence most e-mail apps show after the subject in the inbox. It isn't shown in the e-mail |
| [[ui campaigns.fromAddress]] | Who it's from, as a name and an address: `Your Center <news@example.org>`. The name is what people see in their inbox. Left empty, it's your center's sender |
| **Show the From address as the center's e-mail** | Shows the From address in the footer, in place of your center's contact e-mail |
| **Reply-to** | Where replies go. Left empty, your center's reply-to, or the From address |
| [[ui globals.terms.lists]] and **Subscriber tags** | Who gets it. See [choosing who gets it](/docs/choosing-who-gets-it) |
| **Labels** | Words for finding and grouping your campaigns. They don't change who gets it |
| [[ui campaigns.sendLater]] | Sends it at a date and time. See [testing and sending](/docs/testing-and-sending) |

::: note
If your center adds UTM tags to links, set on [[go /admin/center Config → General]], links to those websites carry the campaign's name, in lowercase with hyphens, such as `utm_campaign=spring-retreat`. Whoever clicks sees it in their browser's address bar, and it shows in your website's analytics, so name campaigns with that in mind.
:::

::: ask-superadmins
The From address must be one of the addresses the hub has given your center. Ask the hub's superadmins for another one.
:::

## The format

| Format | How you write it |
|---|---|
| [[ui campaigns.contentType.visual]] | In the [visual builder](/docs/the-visual-builder), block by block, with your center's look |
| [[ui campaigns.contentType.richtext]] | In a word-processor style editor, inside the template you choose |
| [[ui campaigns.contentType.html]] | As HTML, in a code editor, inside the template you choose |
| [[ui campaigns.contentType.markdown]] | As Markdown, inside the template you choose |
| [[ui campaigns.contentType.plain]] | As plain text, with no template or images |

A visual campaign starts from your center's default visual template. The other formats use a [template](/docs/templates) for their look: choose it under the settings button on the [[ui campaigns.content]] tab.

The same settings button changes the format later. Once there's content, the admin asks first, as some formatting may be lost. For a visual campaign, choosing a template there and [[ui globals.terms.import]] replaces its whole content with that template.

## The plain-text version

Some e-mail apps show only text. Under the editor, **Plain-text version** holds the text they show. Your center makes it from the e-mail each time you save, unless you tick **Edit the plain-text version by hand**. Then it stays as you wrote it, and you update it yourself when the e-mail changes.

If your center doesn't make it, the editor has [[ui campaigns.addAltText]] instead, to write one yourself. Your center's admins choose on [[go /admin/center Config → General]].

## Saving

Choose [[ui globals.buttons.saveChanges]], or press Ctrl+S (⌘+S on a Mac). If you leave with changes you haven't saved, the admin asks first.

If someone else saved the campaign while you were editing, your save doesn't undo theirs: the admin shows what each of you changed and asks which to keep where you both changed the same thing. Each save is kept in the campaign's [edit history](/docs/edit-history), up to the last [[limit edit_versions_max]].

A running or finished campaign can't be changed. A paused one can.

## The other tabs

- [[ui globals.terms.attribs]] holds values the e-mail can use. See [personalising e-mails](/docs/personalising-emails).
- [[ui campaigns.attachments]] holds files sent with it. See [images and files](/docs/images-and-files).

Next, see [testing and sending](/docs/testing-and-sending).
