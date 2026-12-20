package cursor

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Cursor marks the last item of a page: its time and id.
type Cursor struct {
	SpentAt time.Time
	ID      int64
}

// Encode turns a position into an opaque string for the client.
func Encode(spentAt time.Time, id int64) string {
	raw := spentAt.UTC().Format(time.RFC3339Nano) + "|" + strconv.FormatInt(id, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// Decode reads a cursor string sent back by the client.
func Decode(s string) (*Cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}

	timePart, idPart, ok := strings.Cut(string(raw), "|")
	if !ok {
		return nil, errors.New("invalid cursor format")
	}

	t, err := time.Parse(time.RFC3339Nano, timePart)
	if err != nil {
		return nil, err
	}
	id, err := strconv.ParseInt(idPart, 10, 64)
	if err != nil {
		return nil, err
	}
	return &Cursor{SpentAt: t, ID: id}, nil
}
