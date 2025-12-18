package auth

import (
	"testing"
)

func TestExtractDeviceCode(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   string
	}{
		{
			name:   "code with 'enter the code:' prefix",
			output: "Please enter the code: ABCD-1234 in your browser",
			want:   "ABCD-1234",
		},
		{
			name:   "code with 'code:' prefix",
			output: "Your code: WXYZ-5678",
			want:   "WXYZ-5678",
		},
		{
			name:   "standalone code",
			output: "Visit github.com/login/device and enter EFGH-9012",
			want:   "EFGH-9012",
		},
		{
			name:   "code in multi-line output",
			output: "Opening browser...\nPlease enter the code: IJKL-3456\nWaiting for authentication...",
			want:   "IJKL-3456",
		},
		{
			name:   "no code present",
			output: "No device code here",
			want:   "",
		},
		{
			name:   "empty output",
			output: "",
			want:   "",
		},
		{
			name:   "invalid code format",
			output: "code: ABC-12345", // Wrong format
			want:   "",
		},
		{
			name:   "lowercase code not matched",
			output: "code: abcd-1234",
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractDeviceCode(tt.output)
			if got != tt.want {
				t.Errorf("extractDeviceCode() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoginManagerIsLoginInProgress(t *testing.T) {
	lm := NewLoginManager()

	if lm.IsLoginInProgress() {
		t.Error("IsLoginInProgress() should be false initially")
	}
}

func TestLoginManagerCancelLogin(t *testing.T) {
	lm := NewLoginManager()

	// CancelLogin should be safe to call even when no login is in progress
	lm.CancelLogin()

	if lm.IsLoginInProgress() {
		t.Error("IsLoginInProgress() should be false after CancelLogin")
	}
}
