package main

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"mime/quotedprintable"
	"net/mail"
	"strings"
	"testing"
)

func TestResetMessage(t *testing.T) {
	var vi map[string]string
	if err := json.Unmarshal(viCatalog, &vi); err != nil {
		t.Fatal(err)
	}
	link := "https://example.test/#access=" + strings.Repeat("a", 80)
	for _, pref := range []string{"", "en-US", "vi-VN, en;q=0.8", "vi", "fr-FR"} {
		msg, err := mail.ReadMessage(bytes.NewReader(resetMessage("crm@example.test", "account@example.test", link, pref)))
		if err != nil {
			t.Fatal(err)
		}
		subject, err := new(mime.WordDecoder).DecodeHeader(msg.Header.Get("Subject"))
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(quotedprintable.NewReader(msg.Body))
		if err != nil {
			t.Fatal(err)
		}
		title, note := "Reset your Open CRM password", "Open this link within one hour."
		if strings.HasPrefix(pref, "vi") {
			title, note = vi[title], vi[note]
		}
		if title == "" || note == "" || subject != title || string(body) != note+"\r\n"+link+"\r\n" {
			t.Fatalf("Incorrect reset message for %q", pref)
		}
	}
}
