package kafka

import (
	"testing"
)

func TestClassifyEventType(t *testing.T) {
	tests := []struct {
		name     string
		payload  []byte
		wantType string
		wantErr  bool
	}{
		{
			name:     "user registered event",
			payload:  []byte(`{"user_id":1,"name":"Alice","email":"alice@example.com"}`),
			wantType: "user_registered",
		},
		{
			name:     "password reset event",
			payload:  []byte(`{"email":"alice@example.com","otp":"123456"}`),
			wantType: "password_reset",
		},
		{
			name:    "invalid payload",
			payload: []byte(`not-json`),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotType, err := classifyEventType(tt.payload)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotType != tt.wantType {
				t.Fatalf("expected %s, got %s", tt.wantType, gotType)
			}
		})
	}
}
