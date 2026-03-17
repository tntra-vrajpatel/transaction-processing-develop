package validation

import(
	"testing"
)

func TestValidatePAN(t *testing.T){
	tests := []struct{
		name string
		pan string
		expected error
	}{
		{
			name:    "Valid 16 digit PAN",
			pan:   "4539578763621486", // Valid Luhn
			expected: nil,
		},
		{
			name:    "Valid 13 digit PAN",
			pan:   "4222222222222", // Valid Luhn
			expected: nil,
		},
		{
			name:    "Invalid Luhn",
			pan:   "4539578763621487",
			expected: ErrInvalidPAN,
		},
		{
			name:    "Contains letter",
			pan:   "45395787636214A6",
			expected: ErrInvalidCharacters,
		},
		{
			name:    "Contains whitespace",
			pan:   "4539 578763621486",
			expected: ErrInvalidCharacters,
		},
		{
			name:    "Too short",
			pan:   "123456",
			expected: ErrInvalidPAN,
		},
		{
			name:    "Too long",
			pan:   "12345678901234567890",
			expected: ErrInvalidPAN,
		},
		{
			name:    "Contains newline",
			pan:   "4539578763621486\n",
			expected: ErrContainsWhitespace,
		},
	}

	for _, test := range tests{
		t.Run(test.name, func(t *testing.T){
			err := ValidatePAN(test.pan)
			if err != test.expected{
				t.Errorf("ValidatePAN(%s) = %v; expected %v", test.pan, err, test.expected)
			}
		})
	}
}

func TestMaskPAN(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "Standard 16 digit PAN",
			input:    "4539578763621486",
			expected: "453957******1486",
		},
		{
			name:     "13 digit PAN",
			input:    "4222222222222",
			expected: "422222***2222",
		},
		{
			name:     "Short PAN less than 10 digits",
			input:    "12345678",
			expected: "******78",
		},
		{
			name:     "Very short PAN (2 digits)",
			input:    "12",
			expected: "**",
		},
		{
			name:     "Single digit PAN",
			input:    "1",
			expected: "*",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := MaskPAN(tt.input)
			if result != tt.expected {
				t.Fatalf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}