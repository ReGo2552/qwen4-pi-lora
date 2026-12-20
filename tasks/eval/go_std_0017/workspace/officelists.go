package main

import (
	"fmt"
	"io"
	"net/mail"
	"strings"
)

func recipientRows(msg *mail.Message) ([]string, error) {
	seen := map[string]bool{}
	var rows []string
	for _, name := range []string{"To", "Cc"} {
		for _, field := range msg.Header[name] {
			if strings.TrimSpace(field) == "" {
				continue
			}
			addresses, e := mail.ParseAddressList(field)
			if e != nil {
				return nil, e
			}
			for _, a := range addresses {
				key := a.Address
				if seen[key] {
					continue
				}
				seen[key] = true
				rows = append(rows, a.Address)
			}
		}
	}
	return rows, nil
}
func WriteRecipients(in io.Reader, out io.Writer) error {
	msg, e := mail.ReadMessage(in)
	if e != nil {
		return e
	}
	rows, e := recipientRows(msg)
	if e != nil {
		return e
	}
	for _, s := range rows {
		if _, e = fmt.Fprintln(out, s); e != nil {
			return e
		}
	}
	return nil
}
