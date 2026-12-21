package dto

import "testing"

func TestRegisterRequestValidation(t *testing.T) {
	tests := []struct {
		name    string
		request RegisterRequest
		valid   bool
	}{
		{
			name: "valid registration",
			request: RegisterRequest{
				OrganizationName: "ProjectSphere",
				AdminName:        "Admin User",
				Email:            "admin@example.com",
				Password:         "long-enough-password",
			},
			valid: true,
		},
		{
			name: "short password",
			request: RegisterRequest{
				OrganizationName: "ProjectSphere",
				AdminName:        "Admin User",
				Email:            "admin@example.com",
				Password:         "short",
			},
		},
		{
			name: "invalid email",
			request: RegisterRequest{
				OrganizationName: "ProjectSphere",
				AdminName:        "Admin User",
				Email:            "not-an-email",
				Password:         "long-enough-password",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.request.Validate()
			if (err == nil) != test.valid {
				t.Fatalf("Validate() error = %v, valid = %v", err, test.valid)
			}
		})
	}
}
