package transportmodels

import (
	"regexp"
	"strings"
)

var (
	ticketAttachmentRE = regexp.MustCompile(`(?i)Ticket (?:image|file):\s*\S+`)
	ticketIDRE         = regexp.MustCompile(`(?i)Ticket id:\s*[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`)
)

// MergeTransportNotes keeps existing desk notes and upserts ticket preview lines
// from incoming (Ticket image/file and Ticket id). Other incoming lines are
// appended when they are not already present.
func MergeTransportNotes(existing *string, incoming string) *string {
	incoming = strings.TrimSpace(incoming)
	current := ""
	if existing != nil {
		current = strings.TrimSpace(*existing)
	}
	if incoming == "" {
		if current == "" {
			return nil
		}
		out := current
		return &out
	}
	if current == "" || strings.Contains(current, incoming) {
		out := incoming
		if current != "" && strings.Contains(current, incoming) {
			out = current
		}
		return &out
	}

	inAttach := ticketAttachmentRE.FindString(incoming)
	inID := ticketIDRE.FindString(incoming)
	inRest := compactNotes(stripTicketTokens(incoming))
	curRest := compactNotes(stripTicketTokens(current))
	attach := firstNonEmpty(inAttach, ticketAttachmentRE.FindString(current))
	id := firstNonEmpty(inID, ticketIDRE.FindString(current))

	parts := make([]string, 0, 4)
	if curRest != "" {
		parts = append(parts, curRest)
	}
	if inRest != "" && !strings.Contains(curRest, inRest) {
		parts = append(parts, inRest)
	}
	if attach != "" {
		parts = append(parts, attach)
	}
	if id != "" {
		parts = append(parts, id)
	}
	merged := strings.Join(parts, "\n")
	if merged == "" {
		return nil
	}
	return &merged
}

func stripTicketTokens(s string) string {
	s = ticketAttachmentRE.ReplaceAllString(s, "")
	s = ticketIDRE.ReplaceAllString(s, "")
	return s
}

func compactNotes(s string) string {
	lines := strings.Split(s, "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(strings.Trim(strings.TrimSpace(line), "·•|-"))
		if line != "" {
			out = append(out, line)
		}
	}
	return strings.Join(out, "\n")
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
