// Package mail reads the receipt mails, from an IMAP mailbox or from .eml files.
package mail

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"github.com/yroffin/placard/internal/domain"
)

// IMAP implements domain.Mailbox. It opens the mailbox read-only: nothing is marked as
// read, moved or deleted.
type IMAP struct {
	Address, User, Password string
	// Folder is the mailbox to read. Empty: all the mail when the server says where it
	// is (Gmail does), else INBOX.
	Folder string
	// Sender is the address of the shop that sends its receipts itself.
	Sender string
	// Forward is where the household sends other receipts. Empty: nothing is looked for.
	Forward string
	// Allows tells whether an address belongs to the household.
	Allows func(email string) bool
	// MaxDays limits the search to the mails received in the last days. 0: no limit.
	MaxDays int
	// Dial replaces the TLS connection in tests.
	Dial func(address string) (*imapclient.Client, error)
}

// session is a signed-in connection.
type session struct {
	box    IMAP
	client *imapclient.Client
	unbind func() bool
	// main is the folder to read, sent that of the mails sent, "" when the server has none.
	main, sent string
	// opened is the folder selected.
	opened string
}

// Open signs in and opens the folder.
func (b IMAP) Open(ctx context.Context) (domain.MailSession, error) {
	dial := b.Dial
	if dial == nil {
		dial = func(address string) (*imapclient.Client, error) { return imapclient.DialTLS(address, nil) }
	}
	client, err := dial(b.Address)
	if err != nil {
		return nil, fmt.Errorf("connect to %s: %w", b.Address, err)
	}
	// The client has no context: closing it is what interrupts a command.
	s := &session{box: b, client: client, unbind: context.AfterFunc(ctx, func() { _ = client.Close() })}
	if err := s.enter(); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

func (s *session) enter() error {
	if err := s.client.Login(s.box.User, s.box.Password).Wait(); err != nil {
		return fmt.Errorf("sign in to the mailbox: %s", s.box.refusal(err))
	}
	if err := s.findFolders(); err != nil {
		return err
	}
	return s.open(s.main)
}

// open selects a folder, unless it is the current one.
func (s *session) open(folder string) error {
	if folder == s.opened {
		return nil
	}
	s.opened = ""
	if _, err := s.client.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
		return fmt.Errorf("open %q: %w", folder, err)
	}
	s.opened = folder
	return nil
}

// refusal gives the reason of a refused sign-in. It is shown on screen: the password must
// not be in it, whatever the server answers.
func (b IMAP) refusal(err error) string {
	var refused *imap.Error
	if errors.As(err, &refused) && refused.Code == imap.ResponseCodeAuthenticationFailed {
		return fmt.Sprintf("refused by the server (%s)", refused.Code)
	}
	if b.Password == "" {
		return err.Error()
	}
	return strings.ReplaceAll(err.Error(), b.Password, "***")
}

// Search lists the mails of the shop, and those the household sent to Forward, within
// MaxDays. A mail in two folders is given once, from the one that proves who sent it.
func (s *session) Search(context.Context) ([]domain.MailRef, error) {
	var refs []domain.MailRef
	seen := map[string]bool{}
	add := func(folder, key, value string, wanted func(*imap.Envelope) bool) error {
		found, err := s.search(folder, key, value, wanted)
		for _, ref := range found {
			if !seen[ref.MessageID] {
				seen[ref.MessageID] = true
				refs = append(refs, ref)
			}
		}
		return err
	}
	if s.box.Forward != "" && s.box.Allows != nil {
		folders := []string{s.main}
		if s.sent != "" && s.sent != s.main {
			folders = []string{s.sent, s.main}
		}
		for _, folder := range folders {
			if err := add(folder, "To", s.box.Forward, s.forwarded); err != nil {
				return nil, err
			}
		}
	}
	if err := add(s.main, "From", s.box.Sender, func(*imap.Envelope) bool { return true }); err != nil {
		return nil, err
	}
	return refs, nil
}

// forwarded checks the addresses exactly: a server may search them loosely.
func (s *session) forwarded(e *imap.Envelope) bool {
	return len(e.From) == 1 && s.box.Allows(e.From[0].Addr()) &&
		slices.ContainsFunc(e.To, func(a imap.Address) bool { return strings.EqualFold(a.Addr(), s.box.Forward) })
}

func (s *session) search(folder, key, value string, wanted func(*imap.Envelope) bool) ([]domain.MailRef, error) {
	if err := s.open(folder); err != nil {
		return nil, err
	}
	criteria := &imap.SearchCriteria{Header: []imap.SearchCriteriaHeaderField{{Key: key, Value: value}}}
	if s.box.MaxDays > 0 {
		criteria.Since = time.Now().AddDate(0, 0, -s.box.MaxDays)
	}
	found, err := s.client.UIDSearch(criteria, nil).Wait()
	if err != nil {
		return nil, fmt.Errorf("search receipts: %w", err)
	}
	uids := found.AllUIDs()
	if len(uids) == 0 {
		return nil, nil
	}
	heads, err := s.client.Fetch(imap.UIDSetNum(uids...), &imap.FetchOptions{UID: true, Envelope: true}).Collect()
	if err != nil {
		return nil, fmt.Errorf("read headers: %w", err)
	}
	refs := make([]domain.MailRef, 0, len(heads))
	for _, head := range heads {
		if head.Envelope != nil && head.Envelope.MessageID != "" && wanted(head.Envelope) {
			refs = append(refs, domain.MailRef{MessageID: head.Envelope.MessageID, Folder: folder,
				UID: uint32(head.UID), Sent: s.sent != "" && folder == s.sent})
		}
	}
	return refs, nil
}

// Read downloads one mail: the first collection may read years of receipts.
func (s *session) Read(_ context.Context, ref domain.MailRef) (domain.Mail, bool, error) {
	if err := s.open(ref.Folder); err != nil {
		return domain.Mail{}, false, err
	}
	section := &imap.FetchItemBodySection{Peek: true}
	bodies, err := s.client.Fetch(imap.UIDSetNum(imap.UID(ref.UID)), &imap.FetchOptions{
		UID: true, BodySection: []*imap.FetchItemBodySection{section},
	}).Collect()
	if err != nil {
		return domain.Mail{}, false, fmt.Errorf("read a mail: %w", err)
	}
	if len(bodies) == 0 {
		return domain.Mail{}, false, nil
	}
	return domain.Mail{MessageID: ref.MessageID, Raw: bodies[0].FindBodySection(section), Sent: ref.Sent}, true, nil
}

// Close ends the connection.
func (s *session) Close() error {
	s.unbind()
	return s.client.Close()
}

// findFolders finds the folder to read and that of the mails sent.
func (s *session) findFolders() error {
	folders, err := s.client.List("", "*", nil).Collect()
	if err != nil {
		return errors.Join(errors.New("list folders"), err)
	}
	marked := func(attr imap.MailboxAttr) string {
		for _, f := range folders {
			if slices.Contains(f.Attrs, attr) {
				return f.Mailbox
			}
		}
		return ""
	}
	s.main, s.sent = cmp.Or(s.box.Folder, marked(imap.MailboxAttrAll), "INBOX"), marked(imap.MailboxAttrSent)
	return nil
}
