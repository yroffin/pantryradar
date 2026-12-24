package mail

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/mail"
	"os"
	"strings"

	"github.com/yroffin/placard/internal/domain"
)

// ReadFiles reads mails exported as .eml files.
func ReadFiles(paths []string) ([]domain.Mail, error) {
	var mails []domain.Mail
	for _, path := range paths {
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		msg, err := mail.ReadMessage(bytes.NewReader(raw))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		// Same form as in an IMAP envelope, without the angle brackets.
		id := strings.Trim(strings.TrimSpace(msg.Header.Get("Message-Id")), "<>")
		if id == "" {
			sum := sha256.Sum256(raw)
			id = "sha256:" + hex.EncodeToString(sum[:])
		}
		mails = append(mails, domain.Mail{MessageID: id, Raw: raw, File: true})
	}
	return mails, nil
}
