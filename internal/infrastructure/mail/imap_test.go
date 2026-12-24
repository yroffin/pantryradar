package mail

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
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
func serve(t *testing.T) IMAP { return serveWith(t, nil) }

// serveWith adds mails to INBOX, or to a folder marked as that of the mails sent.
func serveWith(t *testing.T, forwarded map[string][]string) IMAP {
	t.Helper()
	const user, password = "ann", "dummy"
	account := imapmemserver.NewUser(user, password)
	if err := account.Create("INBOX", nil); err != nil {
		t.Fatal(err)
	}
	for folder, mails := range forwarded {
		if folder != "INBOX" {
			if err := account.Create(folder, nil); err != nil {
				t.Fatal(err)
			}
		}
		for _, raw := range mails {
			if _, err := account.Append(folder, literal{bytes.NewReader([]byte(raw + "Subject: x\r\n\r\nbody\r\n"))}, &imap.AppendOptions{Time: time.Now()}); err != nil {
				t.Fatal(err)
			}
		}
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
			return marking{memory.NewSession(), forwarded["Sent"] != nil}, nil, nil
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

// marking marks the folder of the mails sent, as Gmail does: the server in memory cannot.
type marking struct {
	imapserver.Session
	sent bool
}

func (m marking) List(w *imapserver.ListWriter, _ string, _ []string, _ *imap.ListOptions) error {
	folders := []imap.ListData{{Mailbox: "INBOX"}}
	if m.sent {
		folders = append(folders, imap.ListData{Mailbox: "Sent", Attrs: []imap.MailboxAttr{imap.MailboxAttrSent}})
	}
	for _, f := range folders {
		f.Delim = '/'
		if err := w.WriteList(&f); err != nil {
			return err
		}
	}
	return nil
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
	if _, ok, err := session.Read(t.Context(), domain.MailRef{Folder: "INBOX", UID: 99}); ok || err != nil {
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

func TestSearchFindsWhatTheHouseholdForwards(t *testing.T) {
	head := func(id, from, to string) string {
		return fmt.Sprintf("From: %s\r\nTo: %s\r\nMessage-Id: <%s@example.com>\r\n", from, to, id)
	}
	own := head("own", "ann@example.com", "Ann <Ann+Tickets@example.com>")
	box := serveWith(t, map[string][]string{
		"INBOX": {own, head("bob", "bob@example.com", "ann+tickets@example.com"),
			head("stranger", "eve@example.com", "ann+tickets@example.com"),
			head("plain", "ann@example.com", "ann@example.com"),
			head("longer", "ann@example.com", "joann+tickets@example.com")},
		"Sent": {own, head("other", "ann@example.com", "bob@example.com")},
	})
	box.Forward = "ann+tickets@example.com"
	box.Allows = func(email string) bool { return email == "ann@example.com" || email == "bob@example.com" }
	box.MaxDays = 10 // the mails of the shop are older

	session, err := box.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = session.Close() }()
	refs, err := session.Search(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, ref := range slices.Backward(refs) { // from one folder to the other
		m, ok, err := session.Read(t.Context(), ref)
		if err != nil || !ok || !bytes.Contains(m.Raw, []byte("<"+m.MessageID+">")) {
			t.Fatalf("read %+v: %v, %v, %q", ref, ok, err, m.Raw)
		}
		got[m.MessageID] = m.Sent
	}
	if want := map[string]bool{"own@example.com": true, "bob@example.com": false}; len(refs) != 2 || !maps.Equal(got, want) {
		t.Errorf("got %+v", refs)
	}
	box.Forward = ""
	if found := ids(t, box); len(found) != 0 {
		t.Errorf("without address, got %v", found)
	}
}
