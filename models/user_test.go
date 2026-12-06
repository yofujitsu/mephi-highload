package models

import "testing"

func TestUserValidate(t *testing.T) {
	tests := []struct {
		name    string
		user    User
		wantErr bool
	}{
		{
			name:    "valid user",
			user:    User{Name: "Alice", Email: "alice@example.com"},
			wantErr: false,
		},
		{
			name:    "empty name",
			user:    User{Name: "   ", Email: "alice@example.com"},
			wantErr: true,
		},
		{
			name:    "empty email",
			user:    User{Name: "Alice", Email: ""},
			wantErr: true,
		},
		{
			name:    "invalid email format",
			user:    User{Name: "Alice", Email: "not-an-email"},
			wantErr: true,
		},
		{
			name:    "missing domain dot",
			user:    User{Name: "Alice", Email: "alice@localhost"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			u := tc.user
			err := u.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
