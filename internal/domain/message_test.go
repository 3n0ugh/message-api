package domain

import (
	"testing"
)

func TestMessage_Validate(t *testing.T) {
	tests := []struct {
		name          string
		message       Message
		expectedError bool
	}{
		{
			name: "valid message",
			message: Message{
				Content:   "Valid message",
				Recipient: "+905550000001",
			},
			expectedError: false,
		},
		{
			name: "content too long",
			message: Message{
				Content:   string(make([]byte, MaxMessageContentLength+1)),
				Recipient: "+905550000001",
			},
			expectedError: true,
		},
		{
			name: "empty recipient",
			message: Message{
				Content:   "Valid content",
				Recipient: "",
			},
			expectedError: true,
		},
		{
			name: "content at max length",
			message: Message{
				Content:   string(make([]byte, MaxMessageContentLength)),
				Recipient: "+905550000001",
			},
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.message.Validate()
			if tt.expectedError && err == nil {
				t.Error("expected error but got none")
			}
			if !tt.expectedError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
