// Package desensitize masks personally identifiable information (PII) before
// it reaches logs, API responses or reports.
//
// The helpers are intentionally conservative: they keep a short prefix and
// suffix so operators can still match a record, while hiding the parts that
// identify a person or a secret. Empty and short inputs are returned as-is so
// the output never grows or changes shape for non-sensitive values.
package desensitize

import (
	"regexp"
	"strings"
	"unicode/utf8"
)

// Mask is the placeholder used for hidden characters.
const Mask = "****"

var (
	mobilePattern    = regexp.MustCompile(`\b1[3-9]\d{9}\b`)
	codePattern      = regexp.MustCompile(`\d{4,8}`)
	codeValuePattern = regexp.MustCompile(`(?i)("code"\s*:\s*")\d{4,8}(")`)
)

// Phone masks a phone number, keeping the first three and last four digits.
// Numbers shorter than eight characters are returned unchanged.
func Phone(phone string) string {
	phone = strings.TrimSpace(phone)
	if len(phone) < 8 {
		return phone
	}
	return phone[:3] + Mask + phone[len(phone)-4:]
}

// Email keeps the first character of the local part and the full domain.
func Email(email string) string {
	at := strings.LastIndexByte(email, '@')
	if at <= 0 {
		return email
	}
	local, domain := email[:at], email[at:]
	first, size := utf8.DecodeRuneInString(local)
	if size == 0 {
		return email
	}
	return string(first) + Mask + domain
}

// IDCard keeps the first six and last four characters of an identity number.
func IDCard(id string) string {
	id = strings.TrimSpace(id)
	if len(id) < 10 {
		return id
	}
	return id[:6] + Mask + id[len(id)-4:]
}

// Name keeps the first rune and masks the rest.
func Name(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}
	first, size := utf8.DecodeRuneInString(name)
	if size == len(name) {
		return string(first)
	}
	return string(first) + "**"
}

// Secret masks a credential, keeping only a two-character prefix and suffix.
func Secret(secret string) string {
	if secret == "" {
		return ""
	}
	if len(secret) <= 8 {
		return Mask
	}
	return secret[:2] + Mask + secret[len(secret)-2:]
}

// Content masks verification codes and mobile numbers embedded in message
// content, for example `{"code":"123456"}`.
func Content(content string) string {
	// Mask phones first: leaving an 11-digit number in place would let the
	// shorter code pattern split it into a partial match.
	content = mobilePattern.ReplaceAllString(content, "1**********")
	return codePattern.ReplaceAllString(content, "******")
}

// Text masks any mainland mobile number embedded in free-form text. It is used
// by the logging layer so phone numbers carried in SQL statements and error
// messages do not leak into logs.
func Text(text string) string {
	text = mobilePattern.ReplaceAllStringFunc(text, Phone)
	return codeValuePattern.ReplaceAllString(text, "${1}******${2}")
}
