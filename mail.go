package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"mime"
	"mime/quotedprintable"

	"golang.org/x/text/language"
)

// Share the UI catalog so the server can send reset links without a frontend build.
//
//go:embed web/src/locales/vi.json
var viCatalog []byte

var mailLanguages = language.NewMatcher([]language.Tag{language.English, language.Vietnamese})

func resetMessage(from, to, link, preference string) []byte {
	subject, note := "Reset your Open CRM password", "Open this link within one hour."
	_, index := language.MatchStrings(mailLanguages, preference)
	if index == 1 {
		var catalog map[string]string
		if json.Unmarshal(viCatalog, &catalog) == nil && catalog[subject] != "" && catalog[note] != "" {
			subject, note = catalog[subject], catalog[note]
		}
	}
	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: %s\r\nTo: %s\r\nSubject: %s\r\n", from, to, mime.QEncoding.Encode("UTF-8", subject))
	buf.WriteString("MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n")
	body := quotedprintable.NewWriter(&buf)
	fmt.Fprintf(body, "%s\r\n%s\r\n", note, link)
	body.Close()
	return buf.Bytes()
}
