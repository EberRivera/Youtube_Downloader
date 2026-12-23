package validator

import "testing"

func TestValidateURL(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{
			name:  "valid youtube url",
			input: "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			want:  "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		},
		{
			name:  "trims surrounding whitespace",
			input: "  https://youtu.be/dQw4w9WgXcQ#t=10  ",
			want:  "https://youtu.be/dQw4w9WgXcQ#t=10",
		},
		{
			name:    "empty url",
			input:   "   ",
			wantErr: true,
		},
		{
			name:    "http scheme rejected",
			input:   "http://www.youtube.com/watch?v=dQw4w9WgXcQ",
			wantErr: true,
		},
		{
			name:    "missing host rejected",
			input:   "https:///watch?v=123",
			wantErr: true,
		},
		{
			name:    "userinfo rejected",
			input:   "https://user:pass@youtube.com/watch?v=123",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValidateURL(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
