package importpkg

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"
)

var multiSpaceRe = regexp.MustCompile(`\s+`)

// ComputeFingerprint computes a deterministic SHA256 fingerprint for duplicate detection.
// Format: SHA256(bankAccountID|YYYY-MM-DD|normalized_desc|amount_2decimal|direction)
func ComputeFingerprint(bankAccountID int64, date string, description string, amount string, direction string) string {
	// Normalize description: lowercase, trim, collapse multiple spaces.
	desc := strings.ToLower(strings.TrimSpace(description))
	desc = multiSpaceRe.ReplaceAllString(desc, " ")

	normalized := fmt.Sprintf("%d|%s|%s|%s|%s",
		bankAccountID,
		strings.TrimSpace(date),
		desc,
		strings.TrimSpace(amount),
		strings.TrimSpace(direction),
	)
	hash := sha256.Sum256([]byte(normalized))
	return fmt.Sprintf("%x", hash)
}
