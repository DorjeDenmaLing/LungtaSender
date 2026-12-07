---
title: Images
section: The visual builder
level: basics
summary: Put pictures from your center's Media in an e-mail, link them, round their corners, and crop them to the same size.
---

Pictures go in an e-mail as Image blocks in the [visual builder](/docs/the-visual-builder). For a small photo, such as a teacher's, an Avatar block shows the picture at the address you paste in its **Image URL**; see [blocks](/docs/blocks).

## Adding a picture

1. Add an Image block, and choose it.
2. Choose **Select media** in its settings to pick a file from your center's [[go /admin/campaigns/media Media]], or upload one there.
3. Describe it in **Alt text**, for people who can't see it.

See [images and files](/docs/images-and-files) for Media.

## Its settings

| Setting | What it does |
|---|---|
| **Source URL** | The picture's address, filled in by **Select media** |
| **Alt text** | Its description |
| **Click through URL** | Where a click on the picture goes, if anywhere |
| **Width** and **Height** | Its size in the e-mail. Give only the width to keep its shape |
| **Focus point** | See below |
| **Alignment** (top, middle, bottom) | Where it sits in a column taller than it |
| **Embed inline (CID)** | Sends the picture inside each e-mail, so it shows even where the mail app doesn't load pictures. It makes every e-mail larger |
| **Background color** | The colour around the picture |
| **Border color** and **Border radius** | A line around the picture, and round corners |
| **Alignment** (left, centre, right) | Where it sits across the e-mail |
| **Padding** | The space around the picture |

A square picture up to 96 px wide, with a radius of half its width, is a circle.

## Keeping images the same size

To make images the same shape, such as photos side by side in columns:

1. Give each Image block the same **Width** and **Height**, up to 1200 px.
2. Under **Focus point**, click the part of the picture to keep, or drag the dot. The arrow keys move it too.

::: figure focus-point.webp
An Image block's Focus point: the dot marks the part to keep, and the shaded part is cropped away.
:::

The image is cropped around that point to the block's shape, and the part kept shows outlined. The e-mail uses the cropped copy, so it looks the same in every mail app. **Don't crop** goes back to the whole picture.

::: note
Only JPEG, PNG, GIF and WebP images from your center's Media can be cropped, and only by people who can manage Media. A GIF's copy is its first picture, without its movement. A cropped picture can't be embedded inline.

The picture in Media stays as it was: the cropped copy is kept alongside it, isn't listed in Media, and is removed about a day after no saved e-mail, template or version uses it. A copy a sent campaign showed is kept, as it's in people's inboxes.
:::
