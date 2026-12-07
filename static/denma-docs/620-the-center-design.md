---
title: The center's design
section: Templates and automations
level: advanced
summary: Change the look of your center's automatic e-mails and public pages, which share one design.
where: /admin/templates Campaigns → Templates
needs: templates:manage
---

Your center has one design, called "Center design (e-mails and pages)". It gives the same look to the e-mails and pages your center sends and shows by itself. Campaigns and automations don't use it: they use [their own templates](/docs/templates).

## What it frames

| E-mails | Pages |
|---|---|
| Opt-in confirmations | Unsubscribing |
| Data exports | Confirming a subscription |
| Invitations for your center's staff | The subscription form |
| Password resets | Pages that show a message |
| Notices about campaigns and imports | |
| Confirming a staff member's new e-mail address | |

The words stay the standard ones. The design gives only the look: the logo, colors, fonts and layout around them.

A new center's design is a light grey page with a white card, your logo above a thin line, and your postal address, website and contact e-mail below the text. Your logo follows the one on [[go /admin/center Config → General]], so changing it there changes it in the design, unless you've changed the logo in the design itself.

## Changing it

1. Open [[go /admin/templates Campaigns → Templates]], or choose [[ui "Edit the design"]] on [[go /admin/center Config → General]].
2. Open "Center design (e-mails and pages)". It has the type **Design**.
3. Change it in the visual builder.
4. Choose [[ui templates.preview]] to see it, then [[ui globals.buttons.save]].

Saving applies it to the next e-mail and page your center sends or shows.

## Where the text goes

The design has an HTML block that says `(Page content will appear here)`. Each e-mail's or page's own text goes there, so keep it, and keep only one. The design isn't saved without exactly one.

::: figure the-center-design-editor.webp
The center's design: its logo, the place for each e-mail's or page's text, and the footer's details.
:::

::: warn
A design can't use anything only a campaign has: no unsubscribe link, no subscriber's name, nothing about a campaign. These e-mails and pages aren't made for one person's campaign. A design that uses them isn't saved, and the message says which.
:::

## One design, kept

- You can't make another design. [[ui globals.buttons.new]] doesn't offer the type.
- You can't clone it, and you can't delete it.
- It's edited, never replaced. To go back to an earlier look, use its [edit history](/docs/edit-history).

[[ui templates.preview]] shows the design with a placeholder where each e-mail's or page's text goes.
