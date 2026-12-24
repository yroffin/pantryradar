package receiptmail

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
)

// maxDepth bounds the parts within parts of a mail.
const maxDepth = 5

// attachment is a file of a mail, attached or shown in its text: iPhones do the latter.
type attachment struct {
	name, media, encoding string
	raw                   []byte
}

func (a attachment) isPDF() bool {
	return a.media == "application/pdf" || strings.HasSuffix(strings.ToLower(a.name), ".pdf")
}

func (a attachment) content() ([]byte, error) {
	if !strings.EqualFold(a.encoding, "base64") {
		return nil, errors.New("the receipt is not base64")
	}
	pdf, err := io.ReadAll(io.LimitReader(base64.NewDecoder(base64.StdEncoding, bytes.NewReader(a.raw)), maxPDF+1))
	if err != nil {
		return nil, fmt.Errorf("decode the receipt: %w", err)
	}
	if len(pdf) > maxPDF {
		return nil, errors.New("the receipt is too big")
	}
	return pdf, nil
}

// attachments lists the files of a mail.
func attachments(msg *mail.Message) ([]attachment, error) {
	media, params, err := mime.ParseMediaType(msg.Header.Get("Content-Type"))
	if err != nil {
		return nil, fmt.Errorf("content type: %w", err)
	}
	if !strings.HasPrefix(media, "multipart/") {
		return nil, errNoPDF
	}
	return filesIn(msg.Body, params["boundary"], maxDepth)
}

func filesIn(body io.Reader, boundary string, depth int) ([]attachment, error) {
	if depth == 0 {
		return nil, errors.New("read attachments: too many levels")
	}
	var out []attachment
	parts := multipart.NewReader(body, boundary)
	for {
		part, err := parts.NextRawPart()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read attachments: %w", err)
		}
		media, params, _ := mime.ParseMediaType(part.Header.Get("Content-Type"))
		if strings.HasPrefix(media, "multipart/") {
			inside, err := filesIn(part, params["boundary"], depth-1)
			if err != nil {
				return nil, err
			}
			out = append(out, inside...)
			continue
		}
		raw, err := io.ReadAll(part)
		if err != nil {
			return nil, fmt.Errorf("read attachments: %w", err)
		}
		name := part.FileName()
		if name == "" {
			name = params["name"]
		}
		out = append(out, attachment{name: name, media: media, encoding: part.Header.Get("Content-Transfer-Encoding"), raw: raw})
	}
}
