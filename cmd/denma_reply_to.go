package main

// denma: where replies go: a center's default reply-to (denma.reply_to), replaced by a campaign's own.

import (
	"errors"
	"net/mail"
	"strings"
)

// denmaReplyToSQL adds the campaign's reply-to address.
const denmaReplyToSQL = `ALTER TABLE campaigns ADD COLUMN IF NOT EXISTS denma_reply_to TEXT NOT NULL DEFAULT '';`

// denmaReplyToMax is the longest reply-to address.
const denmaReplyToMax = 300

// denmaCheckReplyTo tidies a reply-to address: "" or one address, with or without a name.
func denmaCheckReplyTo(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", nil
	}
	if len(addr) > denmaReplyToMax {
		return "", errors.New("The reply-to address is too long.")
	}
	if _, err := mail.ParseAddress(addr); err != nil {
		return "", errors.New(`The reply-to address isn't a valid address. Use name@example.org or "Name" <name@example.org>.`)
	}
	return addr, nil
}

// denmaReplyTo is the center's default reply-to address, or "".
func (a *App) denmaReplyTo() string {
	return a.ko.String("denma.reply_to")
}
