package exo

import (
	"encoding/binary"
	"testing"
	"unicode/utf16"

	"github.com/maxb1906/faitage/internal/snapshot"
)

const rules = `[
 {"MailboxOwnerId":"anne@pharmacie-exemple.be","Name":"Factures","Enabled":true,
  "ForwardTo":["\"Fraudeur\" [SMTP:boite@gmail.com]"],"RedirectTo":null,"ForwardAsAttachmentTo":null},
 {"MailboxOwnerId":"paul@pharmacie-exemple.be","Name":"Interne","Enabled":false,
  "RedirectTo":["\"Anne\" [EX:/o=ExchangeLabs/cn=anne]","\"Anne\" [SMTP:anne@pharmacie-exemple.be]"]},
 {"MailboxOwnerId":"paul@pharmacie-exemple.be","Name":"Déplacer","Enabled":true,"MoveToFolder":"Archive"}
]`

func TestParseRules(t *testing.T) {
	fw, err := Parse([]byte(rules))
	if err != nil || len(fw) != 2 {
		t.Fatalf("%+v %v", fw, err)
	}
	if fw[0].Target != "boite@gmail.com" || fw[0].Rule != "Factures" || !fw[0].Enabled || fw[0].Source != "inbox-rule" {
		t.Errorf("%+v", fw[0])
	}
	if fw[1].Enabled || fw[1].Target != "anne@pharmacie-exemple.be" {
		t.Errorf("%+v", fw[1])
	}
}

func TestParseMailboxUTF16(t *testing.T) {
	js := `{"UserPrincipalName":"compta@pharmacie-exemple.be","ForwardingSmtpAddress":"smtp:compta.perso@outlook.be","DeliverToMailboxAndForward":true}`
	u := utf16.Encode([]rune(js))
	b := []byte{0xFF, 0xFE}
	for _, c := range u {
		b = binary.LittleEndian.AppendUint16(b, c)
	}
	fw, err := Parse(b)
	if err != nil || len(fw) != 1 || fw[0].Target != "compta.perso@outlook.be" || fw[0].Source != "mailbox" {
		t.Fatalf("%+v %v", fw, err)
	}
}

func TestMergeRemovesGap(t *testing.T) {
	s := &snapshot.Snapshot{}
	s.AddGap("forwards", "not_collected", "")
	s.AddGap("ca", "forbidden", "")
	if err := Merge(s, []string{"../../testdata/exo-regles.json"}); err != nil {
		t.Fatal(err)
	}
	if !s.ForwardsChecked || len(s.Gaps) != 1 || len(s.Forwards) == 0 {
		t.Fatalf("%+v", s)
	}
}

func TestParseEmpty(t *testing.T) {
	if _, err := Parse([]byte("  ")); err == nil {
		t.Fatal("vide accepté")
	}
}
