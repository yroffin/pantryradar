// Package mail reads the receipt mails, from an IMAP mailbox or from .eml files.
package mail

import (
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
	// Sender is the only address looked at.
	Sender string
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
	if err := b.enter(client); err != nil {
		_ = s.Close()
		return nil, err
	}
	return s, nil
}

func (b IMAP) enter(client *imapclient.Client) error {
	if err := client.Login(b.User, b.Password).Wait(); err != nil {
		return fmt.Errorf("sign in to the mailbox: %s", b.refusal(err))
	}
	folder, err := b.folder(client)
	if err != nil {
		return err
	}
	if _, err := client.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
		return fmt.Errorf("open %q: %w", folder, err)
	}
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

// Search lists the mails of the sender, within MaxDays.
func (s *session) Search(context.Context) ([]domain.MailRef, error) {
	criteria := &imap.SearchCriteria{
		Header: []imap.SearchCriteriaHeaderField{{Key: "From", Value: s.box.Sender}},
	}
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
		if head.Envelope != nil && head.Envelope.MessageID != "" {
			refs = append(refs, domain.MailRef{MessageID: head.Envelope.MessageID, UID: uint32(head.UID)})
		}
	}
	return refs, nil
}

// Read downloads one mail: the first collection may read years of receipts.
func (s *session) Read(_ context.Context, ref domain.MailRef) (domain.Mail, bool, error) {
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
	return domain.Mail{MessageID: ref.MessageID, Raw: bodies[0].FindBodySection(section)}, true, nil
}

// Close ends the connection.
func (s *session) Close() error {
	s.unbind()
	return s.client.Close()
}

func (b IMAP) folder(client *imapclient.Client) (string, error) {
	if b.Folder != "" {
		return b.Folder, nil
	}
	folders, err := client.List("", "*", nil).Collect()
	if err != nil {
		return "", errors.Join(errors.New("list folders"), err)
	}
	for _, f := range folders {
		if slices.Contains(f.Attrs, imap.MailboxAttrAll) {
			return f.Mailbox, nil
		}
	}
	return "INBOX", nil
}
