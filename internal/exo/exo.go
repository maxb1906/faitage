// Package exo importe les exports Exchange Online produits par le
// technicien avec des cmdlets en lecture seule (Graph délégué ne permet pas
// de lire les règles des autres boîtes) :
//
//	Get-EXOMailbox -ResultSize Unlimited -Properties ForwardingSmtpAddress,ForwardingAddress,DeliverToMailboxAndForward | ConvertTo-Json -Depth 3 > boites.json
//	Get-EXOMailbox -ResultSize Unlimited | ForEach-Object { Get-InboxRule -Mailbox $_.UserPrincipalName } | ConvertTo-Json -Depth 3 > regles.json
//
// Le format est reconnu à ses champs (MailboxOwnerId/Name : règles ;
// ForwardingSmtpAddress : boîtes). Un objet seul ou un tableau sont acceptés,
// en UTF-8 ou UTF-16 (redirection de Windows PowerShell 5.1).
package exo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
	"unicode/utf16"

	"github.com/maxb1906/faitage/internal/snapshot"
)

type record struct {
	// Get-InboxRule
	MailboxOwnerID        string `json:"MailboxOwnerId"`
	Name                  string `json:"Name"`
	Enabled               *bool  `json:"Enabled"`
	ForwardTo             any    `json:"ForwardTo"`
	ForwardAsAttachmentTo any    `json:"ForwardAsAttachmentTo"`
	RedirectTo            any    `json:"RedirectTo"`
	// Get-Mailbox
	UPN                   string `json:"UserPrincipalName"`
	PrimarySMTP           string `json:"PrimarySmtpAddress"`
	ForwardingSMTPAddress string `json:"ForwardingSmtpAddress"`
	ForwardingAddress     string `json:"ForwardingAddress"`
}

var smtpRe = regexp.MustCompile(`(?i)smtp:([^\]\s"';,]+@[^\]\s"';,]+)`)
var bareRe = regexp.MustCompile(`[^\s"'<>\[\];,]+@[^\s"'<>\[\];,]+`)

// Addresses extrait les adresses SMTP d'une valeur d'export (chaîne,
// tableau de chaînes, objets sérialisés).
func Addresses(v any) []string {
	var out []string
	var walk func(any)
	walk = func(x any) {
		switch t := x.(type) {
		case string:
			if m := smtpRe.FindAllStringSubmatch(t, -1); len(m) > 0 {
				for _, mm := range m {
					out = append(out, strings.ToLower(mm[1]))
				}
				return
			}
			for _, m := range bareRe.FindAllString(t, -1) {
				out = append(out, strings.ToLower(m))
			}
		case []any:
			for _, e := range t {
				walk(e)
			}
		case map[string]any:
			for _, e := range t {
				walk(e)
			}
		}
	}
	walk(v)
	return out
}

func decodeText(b []byte) []byte {
	if len(b) >= 2 && ((b[0] == 0xFF && b[1] == 0xFE) || (b[0] == 0xFE && b[1] == 0xFF)) {
		be := b[0] == 0xFE
		b = b[2:]
		u := make([]uint16, len(b)/2)
		for i := range u {
			if be {
				u[i] = uint16(b[2*i])<<8 | uint16(b[2*i+1])
			} else {
				u[i] = uint16(b[2*i+1])<<8 | uint16(b[2*i])
			}
		}
		return []byte(string(utf16.Decode(u)))
	}
	return bytes.TrimPrefix(b, []byte("\xEF\xBB\xBF"))
}

// Parse lit un export et renvoie les transferts trouvés.
func Parse(b []byte) ([]snapshot.Forward, error) {
	b = bytes.TrimSpace(decodeText(b))
	if len(b) == 0 {
		return nil, errors.New("export vide")
	}
	var recs []record
	if b[0] == '[' {
		if err := json.Unmarshal(b, &recs); err != nil {
			return nil, err
		}
	} else {
		var r record
		if err := json.Unmarshal(b, &r); err != nil {
			return nil, err
		}
		recs = []record{r}
	}
	out := []snapshot.Forward{}
	for _, r := range recs {
		switch {
		case r.Name != "" && (r.MailboxOwnerID != "" || r.ForwardTo != nil || r.RedirectTo != nil || r.ForwardAsAttachmentTo != nil):
			enabled := r.Enabled == nil || *r.Enabled
			seen := map[string]bool{}
			for _, v := range []any{r.ForwardTo, r.ForwardAsAttachmentTo, r.RedirectTo} {
				for _, a := range Addresses(v) {
					if seen[a] {
						continue
					}
					seen[a] = true
					out = append(out, snapshot.Forward{Mailbox: r.MailboxOwnerID, Rule: r.Name, Target: a, Enabled: enabled, Source: "inbox-rule"})
				}
			}
		case r.UPN != "" || r.PrimarySMTP != "":
			mb := r.UPN
			if mb == "" {
				mb = r.PrimarySMTP
			}
			for _, a := range Addresses(r.ForwardingSMTPAddress) {
				out = append(out, snapshot.Forward{Mailbox: mb, Target: a, Enabled: true, Source: "mailbox"})
			}
			if r.ForwardingAddress != "" && r.ForwardingSMTPAddress == "" {
				// Destinataire interne (contact ou boîte) désigné par son nom :
				// adresse inconnue, consignée telle quelle.
				out = append(out, snapshot.Forward{Mailbox: mb, Target: r.ForwardingAddress, Enabled: true, Source: "mailbox"})
			}
		}
	}
	return out, nil
}

// Merge ajoute les transferts des exports au relevé et retire la lacune
// « forwards ».
func Merge(s *snapshot.Snapshot, files []string) error {
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		fw, err := Parse(b)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		s.Forwards = append(s.Forwards, fw...)
	}
	if len(files) > 0 {
		s.ForwardsChecked = true
		gaps := s.Gaps[:0]
		for _, g := range s.Gaps {
			if g.Area != "forwards" {
				gaps = append(gaps, g)
			}
		}
		s.Gaps = gaps
	}
	return nil
}
