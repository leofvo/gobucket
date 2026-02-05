package config

import "testing"

func TestValidate(t *testing.T) {
	t.Parallel()

	base := RuntimeConfig{
		TargetURL:         "https://bucket.example.com",
		Format:            "found",
		Timeout:           1,
		Concurrency:       1,
		RateLimit:         0,
		Burst:             1,
		MaxObjects:        0,
		MaxMemoryBytes:    1,
		MaxBytesPerObject: 1,
		AuthMode:          "auto",
		BFMethod:          "HEAD",
	}

	cases := []struct {
		name    string
		mutate  func(c RuntimeConfig) RuntimeConfig
		wantErr bool
	}{
		{
			name: "valid baseline",
			mutate: func(c RuntimeConfig) RuntimeConfig {
				return c
			},
		},
		{
			name: "invalid format",
			mutate: func(c RuntimeConfig) RuntimeConfig {
				c.Format = "yaml"
				return c
			},
			wantErr: true,
		},
		{
			name: "mutually exclusive search flags",
			mutate: func(c RuntimeConfig) RuntimeConfig {
				c.SearchText = "a"
				c.SearchRegex = "b"
				return c
			},
			wantErr: true,
		},
		{
			name: "sigv4 missing keys",
			mutate: func(c RuntimeConfig) RuntimeConfig {
				c.AuthMode = "sigv4"
				return c
			},
			wantErr: true,
		},
		{
			name: "bruteforce missing wordlist",
			mutate: func(c RuntimeConfig) RuntimeConfig {
				c.Bruteforce = true
				return c
			},
			wantErr: true,
		},
		{
			name: "folder only incompatible",
			mutate: func(c RuntimeConfig) RuntimeConfig {
				c.FolderOnly = true
				c.DownloadDir = "/tmp/a"
				return c
			},
			wantErr: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := tc.mutate(base)
			err := cfg.Validate()
			if tc.wantErr && err == nil {
				t.Fatalf("expected error")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
