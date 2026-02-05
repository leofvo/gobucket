package size

import "testing"

func TestParseBytes(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in      string
		want    int64
		wantErr bool
	}{
		{in: "250MB", want: 250_000_000},
		{in: "10MiB", want: 10 * 1024 * 1024},
		{in: "1000", want: 1000},
		{in: "0", wantErr: true},
		{in: "abc", wantErr: true},
	}

	for _, tc := range cases {
		got, err := ParseBytes(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Fatalf("expected error for %q", tc.in)
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error for %q: %v", tc.in, err)
		}
		if got != tc.want {
			t.Fatalf("for %q got %d want %d", tc.in, got, tc.want)
		}
	}
}
