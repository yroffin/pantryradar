package mail

import (
	"bytes"
	"errors"
	"fmt"
	"net"
	"slices"
	"testing"
	"time"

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
	for i, from := range []string{sender, "friend@example.com", sender} { // received 91, 90 and 89 days ago
		raw := fmt.Sprintf("From: %s\r\nMessage-Id: <m%d@example.com>\r\nSubject: x\r\n\r\nbody %d\r\n", from, i, i)
		if _, err := account.Append("INBOX", literal{bytes.NewReader([]byte(raw))}, &imap.AppendOptions{Time: time.Now().AddDate(0, 0, i-91)}); err != nil {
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

// ids opens the mailbox, reads every mail found and returns their IDs.
func ids(t *testing.T, box IMAP) []string {
	t.Helper()
	session, err := box.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	refs, err := session.Search(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, ref := range refs {
		m, ok, err := session.Read(t.Context(), ref)
		if err != nil || !ok {
			t.Fatalf("read %v: %v %v", ref, ok, err)
		}
		if !bytes.Contains(m.Raw, []byte("body")) || !bytes.Contains(m.Raw, []byte("Message-Id")) {
			t.Errorf("incomplete mail: %q", m.Raw)
		}
		out = append(out, m.MessageID)
	}
	return out
}

func TestSearchFindsTheMailsOfTheSender(t *testing.T) {
	box := serve(t)
	if got := ids(t, box); !slices.Equal(got, []string{"m0@example.com", "m2@example.com"}) {
		t.Errorf("got %v", got)
	}
	box.MaxDays = 90
	if got := ids(t, box); !slices.Equal(got, []string{"m2@example.com"}) {
		t.Errorf("within 90 days, got %v", got)
	}
	box.MaxDays = 10
	if got := ids(t, box); len(got) != 0 {
		t.Errorf("within 10 days, got %v", got)
	}
}

func TestReadADeletedMail(t *testing.T) {
	session, err := serve(t).Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	if _, ok, err := session.Read(t.Context(), domain.MailRef{UID: 99}); ok || err != nil {
		t.Errorf("got %v, %v", ok, err)
	}
}

func TestAWrongPasswordIsNeverShown(t *testing.T) {
	box := serve(t)
	box.Password = "other"
	_, err := box.Open(t.Context())
	if err == nil || err.Error() != "sign in to the mailbox: refused by the server (AUTHENTICATIONFAILED)" {
		t.Errorf("got %v", err)
	}
	if got := box.refusal(errors.New("bad password other")); got != "bad password ***" {
		t.Errorf("got %q", got)
	}
}
