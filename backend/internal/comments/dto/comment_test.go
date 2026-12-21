package dto

import (
	"strings"
	"testing"
)

func TestCreateCommentRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		content string
		valid   bool
	}{
		{name: "non-empty trimmed content", content: "  Looks good.  ", valid: true},
		{name: "whitespace only", content: " \t\n ", valid: false},
		{name: "over maximum length", content: strings.Repeat("x", MaxContentLength+1), valid: false},
		{name: "maximum length", content: strings.Repeat("x", MaxContentLength), valid: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := (CreateCommentRequest{Content: test.content}).Validate()
			if (err == nil) != test.valid {
				t.Fatalf("Validate() error = %v, valid = %t", err, test.valid)
			}
		})
	}
}
