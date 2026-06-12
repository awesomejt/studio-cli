// Package commands contains all Cobra command definitions for the studio CLI.
package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/config"
)

// Global flag values — populated by persistent flags on rootCmd.
var (
	orgID   string
	orgName string
	orgKey  string
	cfgFile string
)

// Cfg holds the loaded config; available after rootCmd.PersistentPreRunE.
var Cfg config.Config

var rootCmd = &cobra.Command{
	Use:   "studio",
	Short: "Creator Studio CLI",
	Long:  `studio is the unified CLI for managing videos, playlists, and courses in Creator Studio.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		Cfg, err = config.Load()
		return err
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Org returns the effective organization key for the current invocation.
func Org() string {
	return config.ResolveOrganization(orgID, orgName, Cfg)
}

func init() {
	rootCmd.PersistentFlags().StringVar(&orgID, "org-id", "", "Organization ID (highest precedence)")
	rootCmd.PersistentFlags().StringVar(&orgName, "org-name", "", "Organization name")
	rootCmd.PersistentFlags().StringVar(&orgKey, "org", "", "Organization key (default: config value)")
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "Config file (default: ~/.config/studio/config.yaml)")
}
