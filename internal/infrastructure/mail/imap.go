// Package mail reads the receipt mails, from an IMAP mailbox or from .eml files.
package mail

import (
	"context"
	"errors"
	"fmt"
	"slices"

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
	// Dial replaces the TLS connection in tests.
	Dial func(address string) (*imapclient.Client, error)
}

// Each calls handle for each mail of the sender that is not skipped.
func (b IMAP) Each(ctx context.Context, skip func(string) bool, handle func(domain.Mail) error) (err error) {
	dial := b.Dial
	if dial == nil {
		dial = func(address string) (*imapclient.Client, error) { return imapclient.DialTLS(address, nil) }
	}
	client, err := dial(b.Address)
	if err != nil {
		return fmt.Errorf("connect to %s: %w", b.Address, err)
	}
	defer func() { _ = client.Close() }()
	// The client has no context: closing it is what interrupts a command.
	stop := context.AfterFunc(ctx, func() { _ = client.Close() })
	defer stop()
	defer func() {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
	}()

	if err := client.Login(b.User, b.Password).Wait(); err != nil {
		return fmt.Errorf("sign in to the mailbox: %w", err)
	}
	folder, err := b.folder(client)
	if err != nil {
		return err
	}
	if _, err := client.Select(folder, &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
		return fmt.Errorf("open %q: %w", folder, err)
	}
	found, err := client.UIDSearch(&imap.SearchCriteria{
		Header: []imap.SearchCriteriaHeaderField{{Key: "From", Value: b.Sender}},
	}, nil).Wait()
	if err != nil {
		return fmt.Errorf("search receipts: %w", err)
	}
	uids := found.AllUIDs()
	if len(uids) == 0 {
		return nil
	}
	heads, err := client.Fetch(imap.UIDSetNum(uids...), &imap.FetchOptions{UID: true, Envelope: true}).Collect()
	if err != nil {
		return fmt.Errorf("read headers: %w", err)
	}
	// One body at a time: the first scan may read years of receipts.
	for _, head := range heads {
		if head.Envelope == nil || head.Envelope.MessageID == "" || skip(head.Envelope.MessageID) {
			continue
		}
		section := &imap.FetchItemBodySection{Peek: true}
		bodies, err := client.Fetch(imap.UIDSetNum(head.UID), &imap.FetchOptions{
			UID: true, BodySection: []*imap.FetchItemBodySection{section},
		}).Collect()
		if err != nil {
			return fmt.Errorf("read a mail: %w", err)
		}
		if len(bodies) == 0 {
			continue // deleted meanwhile
		}
		raw := bodies[0].FindBodySection(section)
		if err := handle(domain.Mail{MessageID: head.Envelope.MessageID, Raw: raw}); err != nil {
			return err
		}
	}
	return client.Logout().Wait()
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
