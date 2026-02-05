package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/leofvo/gobucket/internal/app"
	"github.com/leofvo/gobucket/internal/config"
	"github.com/leofvo/gobucket/internal/size"
	"github.com/spf13/cobra"
)

var RootCmd = &cobra.Command{
	Use:           "gobucket [flags] <bucket-url>",
	Short:         "S3-compatible bucket dumper/analyzer",
	SilenceUsage:  true,
	SilenceErrors: true,
	Args:          cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := buildConfig(cmd, args[0])
		if err != nil {
			return err
		}
		return runWithConfig(cmd, cfg)
	},
}

func Execute() {
	err := RootCmd.Execute()
	if err == nil {
		return
	}

	var exitErr *app.ExitError
	if errors.As(err, &exitErr) {
		fmt.Fprintln(os.Stderr, exitErr.Error())
		os.Exit(exitErr.Code)
	}

	fmt.Fprintln(os.Stderr, err.Error())
	os.Exit(app.ExitInvalidUsage)
}

func init() {
	RootCmd.Flags().String("format", "found", "Output format: found|json|jsonl")
	RootCmd.Flags().Duration("timeout", 15*time.Second, "Global timeout")
	RootCmd.Flags().Int("concurrency", 8, "Max concurrency")
	RootCmd.Flags().Float64("rate-limit", 0, "Requests per second (0 is unlimited)")
	RootCmd.Flags().Int("burst", 10, "Rate limiter burst size")
	RootCmd.Flags().Int("max-objects", 0, "Maximum objects to process (0 unlimited)")
	RootCmd.Flags().String("max-memory", "250MB", "Global memory budget")
	RootCmd.Flags().Bool("insecure", false, "Allow insecure TLS")
	RootCmd.Flags().String("user-agent", "gobucket/dev", "HTTP User-Agent")
	RootCmd.Flags().StringArray("header", nil, "Custom header (K:V), repeatable")
	RootCmd.Flags().String("include", "", "Include key regex")
	RootCmd.Flags().String("exclude", "", "Exclude key regex")
	RootCmd.Flags().Bool("links-only", false, "Only print links in found output")
	RootCmd.Flags().Bool("folder-only", false, "List prefixes only with delimiter=/")

	RootCmd.Flags().String("download", "", "Download target directory")
	RootCmd.Flags().Bool("flatten", false, "Flatten downloaded paths")
	RootCmd.Flags().Bool("overwrite", false, "Overwrite existing files")

	RootCmd.Flags().String("search", "", "Search plain text")
	RootCmd.Flags().String("regex", "", "Search regex")
	RootCmd.Flags().String("wordlist", "", "Search wordlist path")
	RootCmd.Flags().Int("context", 0, "Search context lines")
	RootCmd.Flags().String("max-bytes-per-object", "10MB", "Scan max bytes per object")
	RootCmd.Flags().Bool("text-only", false, "Skip likely-binary content")
	RootCmd.Flags().String("extensions", "", "CSV list of raw-text extensions")
	RootCmd.Flags().Bool("gzip", false, "Enable gzip content scan")

	RootCmd.Flags().String("auth-mode", "auto", "Auth mode: auto|none|sigv4")
	RootCmd.Flags().String("access-key", "", "Access key for signed auth")
	RootCmd.Flags().String("secret-key", "", "Secret key for signed auth")
	RootCmd.Flags().String("session-token", "", "Session token for signed auth")
	RootCmd.Flags().String("region", "us-east-1", "Auth region")

	RootCmd.AddCommand(bruteforceCmd)
}

func buildConfig(cmd *cobra.Command, target string) (config.RuntimeConfig, error) {
	cfg := config.RuntimeConfig{TargetURL: target}
	var err error

	cfg.Format, _ = cmd.Flags().GetString("format")
	cfg.Timeout, _ = cmd.Flags().GetDuration("timeout")
	cfg.Concurrency, _ = cmd.Flags().GetInt("concurrency")
	cfg.RateLimit, _ = cmd.Flags().GetFloat64("rate-limit")
	cfg.Burst, _ = cmd.Flags().GetInt("burst")
	cfg.MaxObjects, _ = cmd.Flags().GetInt("max-objects")
	cfg.Insecure, _ = cmd.Flags().GetBool("insecure")
	cfg.UserAgent, _ = cmd.Flags().GetString("user-agent")
	cfg.Headers, _ = cmd.Flags().GetStringArray("header")
	cfg.IncludePattern, _ = cmd.Flags().GetString("include")
	cfg.ExcludePattern, _ = cmd.Flags().GetString("exclude")
	cfg.LinksOnly, _ = cmd.Flags().GetBool("links-only")
	cfg.FolderOnly, _ = cmd.Flags().GetBool("folder-only")

	cfg.DownloadDir, _ = cmd.Flags().GetString("download")
	cfg.Flatten, _ = cmd.Flags().GetBool("flatten")
	cfg.Overwrite, _ = cmd.Flags().GetBool("overwrite")

	cfg.SearchText, _ = cmd.Flags().GetString("search")
	cfg.SearchRegex, _ = cmd.Flags().GetString("regex")
	cfg.SearchWordlistPath, _ = cmd.Flags().GetString("wordlist")
	cfg.ContextLines, _ = cmd.Flags().GetInt("context")
	cfg.TextOnly, _ = cmd.Flags().GetBool("text-only")
	cfg.ExtensionsCSV, _ = cmd.Flags().GetString("extensions")
	cfg.Gzip, _ = cmd.Flags().GetBool("gzip")

	cfg.AuthMode, _ = cmd.Flags().GetString("auth-mode")
	cfg.AccessKey, _ = cmd.Flags().GetString("access-key")
	cfg.SecretKey, _ = cmd.Flags().GetString("secret-key")
	cfg.SessionToken, _ = cmd.Flags().GetString("session-token")
	cfg.Region, _ = cmd.Flags().GetString("region")

	maxMemoryRaw, _ := cmd.Flags().GetString("max-memory")
	cfg.MaxMemoryBytes, err = size.ParseBytes(maxMemoryRaw)
	if err != nil {
		return cfg, fmt.Errorf("invalid --max-memory: %w", err)
	}

	maxPerObjectRaw, _ := cmd.Flags().GetString("max-bytes-per-object")
	cfg.MaxBytesPerObject, err = size.ParseBytes(maxPerObjectRaw)
	if err != nil {
		return cfg, fmt.Errorf("invalid --max-bytes-per-object: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return cfg, err
	}

	return cfg, nil
}

func runWithConfig(cmd *cobra.Command, cfg config.RuntimeConfig) error {
	ctx, cancel := context.WithTimeout(cmd.Context(), cfg.Timeout)
	defer cancel()

	result, err := app.Run(ctx, cfg)
	if err != nil {
		var exitErr *app.ExitError
		if errors.As(err, &exitErr) {
			return exitErr
		}
		return &app.ExitError{Code: app.ExitOperationalFailure, Err: err}
	}
	if result.ExitCode != app.ExitSuccess {
		return &app.ExitError{Code: result.ExitCode, Err: fmt.Errorf("completed with errors")}
	}
	return nil
}
