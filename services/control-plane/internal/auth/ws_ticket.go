package auth

import (
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"
)

type wsTicketEntry struct {
	principal Principal
	expiresAt time.Time
}

var (
	wsTicketsMu sync.Mutex
	wsTickets   = make(map[string]wsTicketEntry)
)

// IssueWSTicket generates a short-lived, single-use ticket for WebSocket authentication.
func IssueWSTicket(p Principal) (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	tok := base64.RawURLEncoding.EncodeToString(b)
	now := time.Now()

	wsTicketsMu.Lock()
	defer wsTicketsMu.Unlock()
	for k, v := range wsTickets {
		if now.After(v.expiresAt) {
			delete(wsTickets, k)
		}
	}
	wsTickets[tok] = wsTicketEntry{
		principal: p,
		expiresAt: now.Add(30 * time.Second),
	}
	return tok, nil
}

// ConsumeWSTicket validates and immediately invalidates a single-use WebSocket ticket.
func ConsumeWSTicket(ticket string) (Principal, bool) {
	now := time.Now()
	wsTicketsMu.Lock()
	defer wsTicketsMu.Unlock()
	entry, ok := wsTickets[ticket]
	if !ok {
		return Principal{}, false
	}
	delete(wsTickets, ticket)
	if now.After(entry.expiresAt) {
		return Principal{}, false
	}
	return entry.principal, true
}
