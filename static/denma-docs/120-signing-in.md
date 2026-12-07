---
title: Signing in
section: Getting started
level: basics
summary: How to sign in, switch between centers, carry on after being signed out, set up two-factor sign-in, reset a forgotten password and keep your profile up to date.
where: /admin/user/profile Your picture → Profile
covers: users.profile
---

You have one account, whichever centers you work in. One sign-in, one password and one two-factor sign-in cover them all.

## Signing in

1. Open the sign-in page, `/login` on the same website as the admin. Opening an admin page while signed out brings you to it.
2. Type your username or e-mail address and your password, and choose [[ui users.login]].
3. If you've set up two-factor sign-in, type the 6-digit code from your authenticator app and choose [[ui globals.buttons.continue]].
4. If you work in more than one center, choose the one to open. If you were heading for a page in one of them, you go straight there.

::: figure signing-in-page.webp
The sign-in page, the same for everyone, whatever their center.
:::

After too many wrong passwords or codes you have to wait a while. The page says when you can try again.

::: note
Someone who adds you as a user e-mails you a link to set your password. If you have an account already, the e-mail says you can now sign in to that center with it.
:::

## If you forget your password

1. On the sign-in page, choose [[ui users.forgotPassword]].
2. Type your e-mail address and choose [[ui globals.buttons.continue]].
3. Open the link in the e-mail you're sent. It works for 30 minutes.
4. Type a new password twice, at least 8 characters, and choose [[ui users.resetPassword]]. Signing in then goes on as usual: your two-factor code if you use one, then your center.

The page says the same whether or not the address has an account, so check your spam folder before asking again. A few requests an hour are allowed for each address.

Your center's admins can also send you the link: they open you under [[go /admin/users Users → Users]] and choose [[ui "Send a password reset link"]]. Your password stays as it is until you use it.

## Several centers

The menu under your picture lists your other centers under [[ui "Switch to"]]. Choosing one opens it, with the role you have there.

## Signing out

Choose [[ui users.logout]] in the menu under your picture. It signs you out of every center in that browser.

## Signed out after a while

If you don't click, type or scroll anywhere in the admin for a while, you're signed out of every center in that browser, so an admin left open on a shared computer can't be used by someone else. Working in any tab of the admin counts, whichever center it's in.

Two minutes before, a box asks whether you're still there. Choose [[ui "Stay signed in"]] to carry on.

Once you're signed out, the page you were on stays under a box. Choose [[ui "Sign in again"]] and sign in as usual:

- If you'd changed something on the page, the sign-in page opens in a small window, and the page stays as it is, with anything you haven't saved. Once you've signed in, the window closes and you carry on where you were.
- Otherwise the sign-in page opens in its place, and once you've signed in you're back on the same page.

A tab of another center you had open asks you to sign in to it again too.

::: ask-superadmins
The hub's superadmins choose how long the admin waits.
:::

## Two-factor sign-in

With two-factor sign-in, signing in also needs a code from an authenticator app on your phone, so a stolen password isn't enough.

1. Open [[go /admin/user/profile Your picture → Profile]].
2. Turn on [[ui users.twoFA]].
3. Scan the QR code with your authenticator app, or copy the secret key into it.
4. Type the 6-digit code the app shows and your password, and choose [[ui globals.buttons.enable]].

To turn it off, switch it off on the same page, type your password and choose [[ui globals.buttons.disable]].

::: ask-superadmins
If you lose your phone and can't sign in, the hub's superadmins can turn two-factor sign-in off for you.
:::

## Your profile

Your [[ui users.profile]] is under your picture. It holds your name, your e-mail address and your password. They are the same in every center you work in.

::: figure signing-in-profile.webp
Your profile: your e-mail address, name and password, with two-factor sign-in below.
:::

1. Open [[go /admin/user/profile Your picture → Profile]].
2. Change your [[ui globals.fields.name]], [[ui subscribers.email]] or password. For a new password, type it in both password boxes.
3. To change your e-mail address or password, type your current password in the last box.
4. Choose [[ui globals.buttons.save]].

A new password signs you out everywhere else.

A new e-mail address is yours once you open the link sent to it and confirm, within 24 hours. Until then you keep signing in with the old one.

Your username can't be changed here.
