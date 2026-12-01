# Writing the docs

The docs at `/docs` are for the people who use a center's admin. Pages are
`NN-slug.md` here, served at `/docs/slug` in the order of their numbers;
`img/` holds their screenshots. `_template.md` is a page to copy. This file
and `_template.md` aren't served.

## A page

The settings between the `---` lines at the top:

| Setting | |
|---|---|
| `title` | The page's name, in sentence case |
| `section` | The heading it's under in the contents; a section's pages are numbered together |
| `level` | `basics` or `advanced` |
| `summary` | One sentence: what the page helps you do |
| `where` | Optional: an admin path, then how to get there (`/admin/subscribers/tags Contacts → Tags`) |
| `needs` | Optional: the permissions it needs, comma-separated (`subscribers:manage`) |
| `covers` | Optional: the admin pages whose **?** opens this page, by page ID (`subscribers.tags`); one page each |

The body is Markdown, starting at `##`. HTML isn't allowed.

## Blocks

| Write | For |
|---|---|
| `::: note` … `:::` | Something worth knowing |
| `::: warn` … `:::` | Something that can't be undone, or catches people out |
| `::: ask-superadmins` … `:::` | What only the hub's superadmins can do, in a sentence; never how they do it |
| `::: figure name.png` … `:::` | A screenshot in `img/`; the text is its caption and alt text |
| `[[ui globals.buttons.save]]` | A button or menu item, by its label's key, as the admin shows it |
| `[[ui "Other names"]]` | The same, for a label that has no key: the text must be the admin's |
| `[[go /admin/subscribers/tags Contacts → Tags]]` | A link to an admin page, then the way there |
| `[[limit tag_other_names]]` | A number from the code (`denmaDocLimits` in `cmd/denma_docs.go`) |

Link to another page with `[text](/docs/slug)`. Admin pages are linked only
with `[[go ...]]`; links elsewhere are refused.

## Words

- Write for someone at a center, not a developer. Say what to do, then why if it helps.
- *Contacts* are everyone a center has; *subscribed* are those who get mail.
- A way through the admin is written with arrows: Contacts → Tags.
- Nothing only superadmins can do: no hub pages, settings or sending domains.
  Say "Ask the hub's superadmins" with `::: ask-superadmins`.
- Say what things do now, in the present tense.
- Short pages: one task or idea each. Use numbered steps for a task.

`tests/checks/docs.sh` and `TestDenmaDocs` check every page.
