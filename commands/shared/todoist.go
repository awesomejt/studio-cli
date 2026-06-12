// Package shared provides helpers reused across domain command packages.
package shared

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/client"
)

// MakeTodoistCmd builds a `todoist` subcommand with status/connect/disconnect/sync/reconcile
// sub-subcommands wired to the service at serviceURL().
// Pass extra commands (e.g. map-courses) via extras.
func MakeTodoistCmd(serviceURL func() string, org func() string, extras ...*cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "todoist",
		Short: "Todoist integration management",
	}

	// ── status ────────────────────────────────────────────────────────────

	var statusEnv string
	statusCmd := &cobra.Command{
		Use:   "status",
		Short: "Show Todoist connection status",
		RunE: func(cc *cobra.Command, args []string) error {
			c := client.New("todoist", serviceURL(), org())
			var result map[string]any
			q := url.Values{}
			q.Set("organization", org())
			q.Set("environment", statusEnv)
			if err := c.Get("/integrations/todoist/status", q, &result); err != nil {
				return err
			}
			return printJSON(result)
		},
	}
	statusCmd.Flags().StringVar(&statusEnv, "env", "test", "Environment: test|prod")

	// ── connect ───────────────────────────────────────────────────────────

	var connectEnv, connectToken, connectLabel string
	connectCmd := &cobra.Command{
		Use:   "connect",
		Short: "Connect a Todoist account",
		RunE: func(cc *cobra.Command, args []string) error {
			c := client.New("todoist", serviceURL(), org())
			body := map[string]any{
				"organization": org(),
				"environment":  connectEnv,
			}
			if connectToken != "" {
				body["api_token"] = connectToken
			}
			if connectLabel != "" {
				body["account_label"] = connectLabel
			}
			var result map[string]any
			if err := c.Post("/integrations/todoist/connect", body, &result); err != nil {
				return err
			}
			return printJSON(result)
		},
	}
	connectCmd.Flags().StringVar(&connectEnv, "env", "test", "Environment: test|prod")
	connectCmd.Flags().StringVar(&connectToken, "token", "", "Todoist API token")
	connectCmd.Flags().StringVar(&connectLabel, "label", "", "Account label")

	// ── disconnect ────────────────────────────────────────────────────────

	var disconnectEnv string
	disconnectCmd := &cobra.Command{
		Use:   "disconnect",
		Short: "Disconnect Todoist account",
		RunE: func(cc *cobra.Command, args []string) error {
			c := client.New("todoist", serviceURL(), org())
			body := map[string]any{"organization": org(), "environment": disconnectEnv}
			var result map[string]any
			if err := c.Post("/integrations/todoist/disconnect", body, &result); err != nil {
				return err
			}
			return printJSON(result)
		},
	}
	disconnectCmd.Flags().StringVar(&disconnectEnv, "env", "test", "Environment: test|prod")

	// ── sync ──────────────────────────────────────────────────────────────

	var syncEnv string
	var syncDryRun bool
	syncCmd := &cobra.Command{
		Use:   "sync",
		Short: "Push todos to Todoist",
		RunE: func(cc *cobra.Command, args []string) error {
			c := client.New("todoist", serviceURL(), org())
			body := map[string]any{
				"organization": org(),
				"environment":  syncEnv,
				"dry_run":      syncDryRun,
			}
			var result map[string]any
			if err := c.Post("/integrations/todoist/sync", body, &result); err != nil {
				return err
			}
			return printJSON(result)
		},
	}
	syncCmd.Flags().StringVar(&syncEnv, "env", "test", "Environment: test|prod")
	syncCmd.Flags().BoolVar(&syncDryRun, "dry-run", true, "Preview without writing")

	// ── reconcile ─────────────────────────────────────────────────────────

	var reconcileEnv string
	var reconcileDryRun bool
	reconcileCmd := &cobra.Command{
		Use:   "reconcile",
		Short: "Pull completed tasks back from Todoist",
		RunE: func(cc *cobra.Command, args []string) error {
			c := client.New("todoist", serviceURL(), org())
			body := map[string]any{
				"organization": org(),
				"environment":  reconcileEnv,
				"dry_run":      reconcileDryRun,
			}
			var result map[string]any
			if err := c.Post("/integrations/todoist/reconcile", body, &result); err != nil {
				return err
			}
			return printJSON(result)
		},
	}
	reconcileCmd.Flags().StringVar(&reconcileEnv, "env", "test", "Environment: test|prod")
	reconcileCmd.Flags().BoolVar(&reconcileDryRun, "dry-run", true, "Preview without writing")

	cmd.AddCommand(statusCmd)
	cmd.AddCommand(connectCmd)
	cmd.AddCommand(disconnectCmd)
	cmd.AddCommand(syncCmd)
	cmd.AddCommand(reconcileCmd)
	for _, e := range extras {
		cmd.AddCommand(e)
	}
	return cmd
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("encoding output: %w", err)
	}
	return nil
}
