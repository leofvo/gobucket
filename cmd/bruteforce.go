package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/size"
	"github.com/spf13/cobra"
)

var bruteforceCmd = &cobra.Command{
	Use:     "bruteforce <bucket-url>",
	Aliases: []string{"bf"},
	Short:   "Bruteforce object keys when listing is blocked",
	Args:    cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := buildBruteforceConfig(cmd, args[0])
		if err != nil {
			return err
		}
		return runWithConfig(cmd, cfg)
	},
}

func init() {
	bruteforceCmd.Flags().String("format", "found", "Output format: found|json|jsonl")
	bruteforceCmd.Flags().Duration("timeout", 15*time.Second, "Global timeout")
	bruteforceCmd.Flags().Int("concurrency", 8, "Max concurrency")
	bruteforceCmd.Flags().Float64("rate-limit", 0, "Requests per second (0 is unlimited)")
	bruteforceCmd.Flags().Int("burst", 10, "Rate limiter burst size")
	bruteforceCmd.Flags().String("max-memory", "250MB", "Global memory budget")
	bruteforceCmd.Flags().Bool("insecure", false, "Allow insecure TLS")
	bruteforceCmd.Flags().String("user-agent", "gobucket/dev", "HTTP User-Agent")
	bruteforceCmd.Flags().StringArray("header", nil, "Custom header (K:V), repeatable")

	bruteforceCmd.Flags().String("auth-mode", "auto", "Auth mode: auto|none|sigv4")
	bruteforceCmd.Flags().String("access-key", "", "Access key for signed auth")
	bruteforceCmd.Flags().String("secret-key", "", "Secret key for signed auth")
	bruteforceCmd.Flags().String("session-token", "", "Session token for signed auth")
	bruteforceCmd.Flags().String("region", "us-east-1", "Auth region")

	bruteforceCmd.Flags().String("wordlist", "", "Bruteforce wordlist path")
	bruteforceCmd.Flags().String("extensions", "", "Bruteforce extension expansion CSV")
	bruteforceCmd.Flags().String("method", "HEAD", "Bruteforce method: HEAD|GET")
	bruteforceCmd.Flags().String("status-codes", "200,206,301,302,403", "CSV status codes treated as hits")
}

func buildBruteforceConfig(cmd *cobra.Command, target string) (config.RuntimeConfig, error) {
	cfg := config.RuntimeConfig{
		TargetURL:   target,
		Bruteforce:  true,
		MaxObjects:  0,
		FolderOnly:  false,
		LinksOnly:   false,
		DownloadDir: "",
	}
	var err error

	cfg.Format, _ = cmd.Flags().GetString("format")
	cfg.Timeout, _ = cmd.Flags().GetDuration("timeout")
	cfg.Concurrency, _ = cmd.Flags().GetInt("concurrency")
	cfg.RateLimit, _ = cmd.Flags().GetFloat64("rate-limit")
	cfg.Burst, _ = cmd.Flags().GetInt("burst")
	cfg.Insecure, _ = cmd.Flags().GetBool("insecure")
	cfg.UserAgent, _ = cmd.Flags().GetString("user-agent")
	cfg.Headers, _ = cmd.Flags().GetStringArray("header")

	cfg.AuthMode, _ = cmd.Flags().GetString("auth-mode")
	cfg.AccessKey, _ = cmd.Flags().GetString("access-key")
	cfg.SecretKey, _ = cmd.Flags().GetString("secret-key")
	cfg.SessionToken, _ = cmd.Flags().GetString("session-token")
	cfg.Region, _ = cmd.Flags().GetString("region")

	cfg.BFWordlistPath, _ = cmd.Flags().GetString("wordlist")
	cfg.BFExtensionsCSV, _ = cmd.Flags().GetString("extensions")
	cfg.BFMethod, _ = cmd.Flags().GetString("method")
	cfg.BFStatusCodesCSV, _ = cmd.Flags().GetString("status-codes")

	maxMemoryRaw, _ := cmd.Flags().GetString("max-memory")
	cfg.MaxMemoryBytes, err = size.ParseBytes(maxMemoryRaw)
	if err != nil {
		return cfg, fmt.Errorf("invalid --max-memory: %w", err)
	}

	// Required by shared validation even if bruteforce mode does not scan body content.
	cfg.MaxBytesPerObject, err = size.ParseBytes("10MB")
	if err != nil {
		return cfg, err
	}

	cfg.BFMethod = strings.ToUpper(strings.TrimSpace(cfg.BFMethod))
	if err := cfg.Validate(); err != nil {
		return cfg, err
	}

	return cfg, nil
}
