---
title: Images and files
section: Campaigns
level: basics
summary: Upload images and files to Media, put them in your e-mails, and attach files to a campaign.
where: /admin/campaigns/media Campaigns → Media
needs: media:get
covers: campaigns.media
---

[[go /admin/campaigns/media Campaigns → Media]] holds your center's images and files. Every image in your e-mails comes from here, as do files you link to or attach. Seeing it needs the permission above; uploading, moving and deleting need `media:manage`.

## Uploading

Choose [[ui media.upload]], or drop files on the page. They upload at once. While a folder is open, they go in it.

::: figure images-and-files-media.webp
Media, with a folder of photos.
:::

Images are made ready for e-mail as they upload:

- Large ones are made smaller, at most 1600 pixels across.
- Photos from phones are turned the right way up, and their location is removed.
- A PNG over 1 MB is saved as a JPEG, which is much smaller. One with transparent parts stays a PNG if it can be made 1 MB or less, and is refused otherwise: save it without them, or make it smaller.
- Other files, such as GIFs and PDFs, are kept as they are.

The same file uploaded twice is kept once, and the page says it's already in Media, and under what name.

## Finding and naming

- Choose a file to see it larger, with its size and date, and to move or delete it.
- Folders keep files in order. [[ui "New folder"]] makes one, and dragging a file onto a folder moves it there. [[ui "Not in a folder"]] shows the rest.
- The pencil beside a file's name renames it.

A file's address never changes, whatever its name or folder, so e-mails already sent still show it.

## Using an image

- In the [visual builder](/docs/images-in-the-builder), an Image block takes a file from Media.
- In rich text, the editor's image button opens Media.
- In a template, an image block does the same.

Give each image a short description, for people who can't see it.

::: note
A campaign isn't started or tested while it shows an image that's been deleted from Media, and the message names it.
:::

## Deleting

A file can't be deleted while a campaign that's sent or on its way shows it: those e-mails would lose it. If drafts, templates, automations or your center's design or logo use it, the admin asks first.

## Attachments

A campaign's [[ui campaigns.attachments]] tab sends files with it. Choose [[ui campaigns.addAttachments]] to pick them from Media.

Your center limits a campaign's attachments together, to [[limit attach_default_mb]] MB to start with, and at most [[limit attach_max_mb]] MB. The limit is set on [[go /admin/center Config → General]]. At 0, campaigns have no attachments.

::: warn
An attachment is sent to every person, so a large one makes the campaign slow and costly to send. For a large file, such as a program brochure, put it in Media and link to it instead.
:::

No upload can be over [[limit request_max_mb]] MB.
