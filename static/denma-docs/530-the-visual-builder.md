---
title: The visual builder
section: Campaigns
level: basics
summary: Build an e-mail from blocks of text, headings, images and buttons, format its text as you type, and find every block in the block list.
---

The visual builder makes an e-mail from blocks, one under another. It's used by visual campaigns, visual templates and your [center's design](/docs/the-center-design). What you see is the e-mail's layout; template tags such as `{{ CenterFooter }}` show as written until the e-mail is sent.

## Blocks

Hover between two blocks and choose **+** to add one:

| Block | What it is |
|---|---|
| **Heading** | A title, in one of three sizes |
| **Text** | Paragraphs, lists, quotes and links |
| **Button** | A link that looks like a button |
| **Image** | A picture, from your center's Media |
| **Avatar** | A small round picture, such as a teacher's photo |
| **Divider** | A line across |
| **Spacer** | Empty space |
| **Html** | HTML of your own |
| **Columns** | Two or three blocks side by side |
| **Container** | A box around other blocks, with its own background |

Choose a block to change it. Its settings open beside the e-mail, under **Inspect**: colours, font, alignment, spacing, and what's particular to it, such as a button's link. **Styles**, beside it, is the whole e-mail's. A button's **Style** is Rectangle, Rounded or Pill; **Corner radius** sets its corners from 0 to 64 px instead.

The chosen block has buttons at its left edge: **Drag to move**, **Move up**, **Move down**, **Duplicate** and **Delete**. To move a block further, drag it by **Drag to move**, with the mouse or a finger. A blue line shows where it will go. Press Escape to stop without moving it. A block moves within the box or column it's in.

::: note
On a phone, a block's settings open over the e-mail when you tap it. The button at the top right closes them, and shows the block's buttons.
:::

## The block list

The **Block list** button at the top left, before **Edit**, opens a list of every block in the e-mail, in order. Blocks inside a container or a column are indented under it.

- Choose a row to choose its block: the e-mail scrolls to it and its settings open.
- The arrow beside a container or a columns block folds it away.
- Drag a row with the mouse to move its block, anywhere in the e-mail. Drop it on the top or bottom half of a row to put it before or after that block, on the middle of a container to put it inside, or on a column's row to put it in that column. Press Escape to stop without moving it.
- With the keyboard, the up and down arrows go through the rows, right and left open and fold them, and Enter chooses one.

The list opens as you left it the next time you open the builder. On a phone it starts closed, opens over the e-mail and closes when you choose a block.

## Writing text

Choose a Text or Heading block and type in the e-mail itself. A Text block's toolbar has alignment, bold, italic, strikethrough, links, lists, a quote, text colour and clear formatting. Ctrl+B, Ctrl+I and Ctrl+K (⌘ on a Mac) do bold, italic and a link. A Heading block's has italic, strikethrough, a link, colour and clear formatting, as a heading is bold already.

- **Insert their name** puts in each person's first name or full name, as you choose. See [personalising e-mails](/docs/personalising-emails).
- The colours offered are the ones your e-mail already uses, so it keeps its look.
- **Alignment** in the toolbar aligns the paragraph you're in, or the ones you've selected: left, centred, right or justified. To centre a few lines of a paragraph, press Enter before and after them to make them a paragraph of their own. **The block's alignment** puts a paragraph back to the block's, set in its settings.
- Headings are Heading blocks. A Text block has none. Press Enter in a heading to start a new line in it.
- There's no underline: in an e-mail it looks like a link.

Markdown typed as you write is formatted, such as `**bold**` or `- ` for a list. A Text block's **Format**, in its settings, can make it Markdown instead of rich text: it's then written in its settings, with a bar of its own.

## Fonts

**Font family**, in **Styles** or a block's settings, offers these fonts, after **Match email settings**:

- The first ten use fonts already on each reader's device, such as **System sans**.
- **Georgia**, **Verdana**, **Trebuchet MS** and **Tahoma** are on nearly every computer and phone.
- **Open Sans**, **Lato**, **Montserrat**, **Raleway**, **Merriweather**, **Lora**, **Playfair Display**, **EB Garamond** and **Cormorant** are web fonts: Apple Mail, iPhones, Outlook for Mac, Thunderbird and Samsung Mail show them. Gmail and Outlook for Windows show a similar font in their place.

## Images

Choose an Image block, then choose **Select media** in its settings to pick a file from your center's [[go /admin/campaigns/media Media]], or upload one there. Describe it in **Alt text**, for people who can't see it. See [images and files](/docs/images-and-files).

## Keeping images the same size

To make images the same shape, such as photos side by side in columns:

1. Give each Image block the same **Width** and **Height**, up to 1200 px.
2. Under **Focus point**, click the part of the picture to keep, or drag the dot. The arrow keys move it too.

The image is cropped around that point to the block's shape, and the part kept shows outlined. The e-mail uses the cropped copy, so it looks the same in every mail app. **Don't crop** goes back to the whole picture.

::: note
Only JPEG, PNG, GIF and WebP images from your center's Media can be cropped, and only by people who can manage Media. A GIF's copy is its first picture, without its movement. The picture in Media stays as it was: the cropped copy is kept alongside it, isn't listed in Media, and is removed about a day after no saved e-mail, template or version uses it. A copy a sent campaign showed is kept, as it's in people's inboxes.
:::

## The footer

Every campaign and automation e-mail needs your center's footer. A new visual campaign has it already, from your template. Keep it: the campaign can't be sent without it. See [the footer](/docs/the-footer).

## Previewing

[[ui campaigns.preview]] above the campaign shows it as it's sent, with its tags filled in and the footer, and a [test](/docs/testing-and-sending) shows it in your own inbox.
