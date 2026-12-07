---
title: Choosing who gets it
section: Campaigns
level: advanced
summary: Send a campaign to lists, to contacts with a tag, and to a sample from another list.
---

A campaign's [[ui globals.terms.campaign]] tab says who gets it. It can go to lists, to tagged contacts, to some people from another list, or to all three. Someone reached more than one way gets it once.

::: figure choosing-who-gets-it-fields.webp
A campaign to a list, to a tag, and to 20 people from another list.
:::

## Who never gets it

Whichever way they're chosen, nobody gets a campaign if they're:

- blocklisted;
- unsubscribed from the list it reaches them through;
- unconfirmed on a double opt-in list.

So the number in the confirmation before it starts may be smaller than your lists' counts.

## Lists

Choose the lists under [[ui globals.terms.lists]]. Everyone subscribed to them gets it. Archived lists aren't offered, and a list you can see but don't manage is left out when you save.

## Tags

**Subscriber tags** also sends it to subscribed contacts with any of the tags, once each. Use them to reach a group across your lists, such as everyone tagged for a program. Sending to tags needs permission to manage every list. See [tags](/docs/tags).

Contacts added by the [sending API](/docs/the-sending-api) are left out, as they haven't consented to your own e-mails.

## Some people from another list

**Also send to** sends the campaign to a number of people from one more list, such as an old list you're easing back into. Choose the number and the list.

- They're picked in turn: first those never picked from that list, then those picked longest ago. So successive campaigns reach new people. Tick **Pick at random** to pick by chance instead.
- They're picked once, when the campaign starts, from people subscribed to that list and not already reached by the campaign's lists or tags.
- The list can't be one of the campaign's own lists. At most [[limit slice_max]] people can be picked.
- Once the campaign has started, this can't be changed.

The confirmation before it starts says how many will be picked, and if fewer are left than you asked for. Afterwards, the campaign's page says what it led to: how many opened, clicked, unsubscribed or complained.

::: note
While complaints across all centers' e-mail are too high, nobody is picked: the campaign goes to its lists and tags only, and its page says why. A campaign going only to another list isn't started then.
:::
