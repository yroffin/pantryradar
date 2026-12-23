package mail

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"slices"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"

	"github.com/yroffin/placard/internal/domain"
)

const sender = "shop@example.com"

// serve starts a real IMAP server holding three mails, two of them from the shop.
func serve(t *testing.T) IMAP {
	t.Helper()
	const user, password = "ann", "dummy"
	account := imapmemserver.NewUser(user, password)
	if err := account.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	for i, from := range []string{sender, "friend@example.com", sender} {
		raw := fmt.Sprintf("From: %s\r\nMessage-Id: <m%d@example.com>\r\nSubject: x\r\n\r\nbody %d\r\n", from, i, i)
		if _, err := account.Append("INBOX", literal{bytes.NewReader([]byte(raw))}, &imap.AppendOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	memory := imapmemserver.New()
	memory.AddUser(account)
	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return memory.NewSession(), nil, nil
		},
		Caps:         imap.CapSet{imap.CapIMAP4rev1: {}},
		InsecureAuth: true,
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = server.Serve(listener) }()
	t.Cleanup(func() { _ = server.Close() })
	return IMAP{Address: listener.Addr().String(), User: user, Password: password, Sender: sender,
		Dial: func(address string) (*imapclient.Client, error) { return imapclient.DialInsecure(address, nil) }}
}

type literal struct{ *bytes.Reader }

func (l literal) Size() int64 { return l.Reader.Size() }

func TestEachReadsOnlyNewMailsOfTheSender(t *testing.T) {
	box := serve(t)
	var got []string
	read := func(skip func(string) bool) {
		got = nil
		err := box.Each(context.Background(), skip, func(m domain.Mail) error {
			got = append(got, m.MessageID)
			if !bytes.Contains(m.Raw, []byte("body")) || !bytes.Contains(m.Raw, []byte("Message-Id")) {
				t.Errorf("incomplete mail: %q", m.Raw)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	read(func(string) bool { return false })
	if !slices.Equal(got, []string{"m0@example.com", "m2@example.com"}) {
		t.Errorf("got %v", got)
	}
	read(func(id string) bool { return id == "m0@example.com" })
	if !slices.Equal(got, []string{"m2@example.com"}) {
		t.Errorf("got %v", got)
	}
}

func TestEachReportsAWrongPassword(t *testing.T) {
	box := serve(t)
	box.Password = "other"
	err := box.Each(context.Background(), func(string) bool { return false }, func(domain.Mail) error { return nil })
	if err == nil {
		t.Error("must fail")
	}
}
