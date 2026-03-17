package validation

import (
    "regexp"
	"strings"
	"unicode"
)

var (
	ScriptTagPattern = regexp.MustCompile(`(?i)<script.*?>.*?</script>`)
	HTMLTagPattern   = regexp.MustCompile(`(?i)<.*?>`)
	SQLPattern       = regexp.MustCompile(`[\'\";=*(),+\-/%<>!]`)
	SQLCommentPattern = regexp.MustCompile(`(--|#|/\*|\*/)`)
)

// SanitizeString trims leading/trailing whitespace from the input,
// validates it does not contain control characters, and enforces a maximum length.
// Returns the sanitized string or an error.
func SanitizeString(input string, maxLen int) (string, error) {
    if input == "" {
        return "", ErrInputEmpty
    }

    // remove script tags
    sanitized := ScriptTagPattern.ReplaceAllString(input,"")

    // remove HTML tags
    sanitized = HTMLTagPattern.ReplaceAllString(sanitized,"")

    // Removes SQL comments
    sanitized = SQLCommentPattern.ReplaceAllString(sanitized,"")
    
    // remove SQL injection attempts
    sanitized = SQLPattern.ReplaceAllString(sanitized,"")

    // Trim surrounding whitespace
    trimmed := strings.TrimSpace(sanitized)

    if trimmed == "" {
        return "", ErrInputEmpty
    }

    // Check for control characters inside the trimmed string
    for _, r := range trimmed {
        if unicode.IsControl(r) {
            return "", ErrInputContainsControl
        }
    }

    // Enforce max length
    if len(trimmed) > maxLen {
        return "", ErrInputTooLong
    }

    return trimmed, nil
}

// ContainsOnlyAlphanumeric returns true if the string contains
func ContainsOnlyAlphanumeric(input string) bool {
    for _, r := range input {
        if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
            return false
        }
    }
    return input != ""
}


