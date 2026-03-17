package validation

import (
	"testing"
)

func TestSanitizeString( t*testing.T){
	tests := []struct {
		name string
		input string
		maxLen int
		expected string
		expectedErr error
	}{
		{name:    "Empty input",
			input:   "",
			maxLen:  10,
			expectedErr: ErrInputEmpty,
		},
		{
			name:    "Only whitespace",
			input:   "   ",
			maxLen:  10,
			expectedErr: ErrInputEmpty,
		},
		{
			name:     "Valid trimmed input",
			input:    "  hello  ",
			maxLen:   10,
			expected: "hello",
			expectedErr :  nil,
		},
		{
			name:    "Contains control character",
			input:   "hello\nworld",
			maxLen:  20,
			expectedErr: ErrInputContainsControl,
		},
		{
			name:    "Exceeds max length",
			input:   "hello world",
			maxLen:  5,
			expectedErr: ErrInputTooLong,
		},
		{
			name:     "Valid exact max length",
			input:    "hello",
			maxLen:   5,
			expected: "hello",
			expectedErr:  nil,
		},
		{
			name: "Remove HTML tag",
			input: "<b>Hello</b>",
			maxLen: 20,
			expected: "Hello",
		},
		{
			name: "remove script tag",
			input: "<script>alert('x')</script>Hello",
			maxLen: 20,
			expected: "Hello",
		},
		{
			name: "SQL Comment double dash",
			input: "hello -- comment",
			maxLen: 20,
			expected: "hello  comment",
		},
		{
			name: "Remove SQL COmment hash",
			input: "hello #comment",
			maxLen: 20,
			expected: "hello comment",
		},
		{
			name: "Remove SQL Symbol",
			input: "SELECT * FROM users WHERE id = 1;",
			maxLen: 50,
			expected: "SELECT  FROM users WHERE id  1",
		},
		{
			name: "Remove parenthesis and commas",
			input: "SELECT COUNT(*) FROM users",
			maxLen: 50,
			expected: "SELECT COUNT FROM users",
		},
		
	}

	for _, tt := range tests{
		t.Run(tt.name, func(t *testing.T) {
			result, err := SanitizeString(tt.input, tt.maxLen)

			// expected no error but got an error
			if(tt.expectedErr == nil && err != nil){
				t.Fatalf("expected no error but got %v", err)
			}

			// expected an error but returned error is not expected one
			if(tt.expectedErr != nil && err != tt.expectedErr){
				t.Fatalf("expected %v, got %v", tt.expectedErr, err)
			}

			// expected result and then check returned value matches expected outcome
			if(tt.expectedErr == nil && result != tt.expected){
				t.Fatalf("expected %s, got %s", tt.expected, result)
			}
			
		})
	}
}

func TestContainsOnlyAlphanumeric(t *testing.T){
    tests := []struct {
		name string
		input string
		expected bool
	}  {

		{
			name: "Valid aplhanumeric",
			input: "abc123",
			expected: true,
		},
		{
			name:     "Contains space",
			input:    "abc 123",
			expected: false,
		},
		{
			name:     "Contains symbol",
			input:    "abc-123",
			expected: false,
		},
		{
			name:     "Only letters",
			input:    "abcdef",
			expected: true,
		},
		{
			name:     "Only digits",
			input:    "123456",
			expected: true,
		},
		{
			name:     "Empty string",
			input:    "",
			expected: false,
		},
	}

	for _,tt := range tests{
		t.Run(tt.name, func(t *testing.T){
			result := ContainsOnlyAlphanumeric(tt.input)

			if result != tt.expected{
				t.Fatalf("expected %v, got %v",tt.expected,result)
			}
		})
	}
}


