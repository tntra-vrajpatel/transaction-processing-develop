package validation

import (
	"fmt"
	"strings"
	"unicode"
)

// ValidatePAN checks if the PAN is valid according to the Luhn algorithm.
// It rejects inputs with whitespace or non-digit characters.
func ValidatePAN(pan string) error{
	if strings.ContainsAny(pan, "\t\n\r"){
		return ErrContainsWhitespace
	}

	if  len(pan)<13 || len(pan)>19{
		return ErrInvalidPAN
	}

	for _, r := range pan{
		if !unicode.IsDigit(r){
			return ErrInvalidCharacters
		}
	}


	sum := 0
	shouldDouble := false

	for i := len(pan) -1; i >= 0; i--{
		
		digit := int(pan[i] - '0')

		if shouldDouble{
			digit *= 2

			if digit > 9{
				digit -= 9
			}
		}
		sum += digit
		shouldDouble = !shouldDouble
	}

	if sum % 10 != 0{
		return ErrInvalidPAN
	}

	return nil

} 

// MaskPAN returns a masked version of the PAN for logging.
// Format: First 6 digits + Asterisks + Last 4 digits.
func MaskPAN(pan string) string {
	panLen := len(pan)
	if panLen <= 10 {
		// If too short, just mask everything except the last 2
		if panLen <= 2 {
			return strings.Repeat("*", panLen)
		}
		return strings.Repeat("*", panLen-2) + pan[panLen-2:]
	}
	prefix := pan[:6]
	suffix := pan[panLen-4:]
	maskedPart := strings.Repeat("*", panLen-10)
	return fmt.Sprintf("%s%s%s", prefix, maskedPart, suffix)
}