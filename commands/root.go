// Package commands contains all Cobra command definitions for the studio CLI.
package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/course"
	"github.com/jasongtaylor/studio-cli/commands/playlist"
	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/commands/video"
	"github.com/jasongtaylor/studio-cli/internal/config"
)

// Global flag values — populated by persistent flags on rootCmd.
var (
	orgID   string
	orgName string
	cfgFile string
)

var rootCmd = &cobra.Command{
	Use:   "studio",
	Short: "Creator Studio CLI",
	Long:  `studio is the unified CLI for managing videos, playlists, and courses in Creator Studio.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		shared.State.Cfg = cfg
		shared.State.OrgID = orgID
		shared.State.OrgName = orgName
		return nil
	},
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&orgID, "org-id", "", "Organization ID (highest precedence)")
	rootCmd.PersistentFlags().StringVar(&orgName, "org-name", "", "Organization name")
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "Config file (default: ~/.config/studio/config.yaml)")

	// Register domain command groups.
	video.Register(rootCmd)
	playlist.Register(rootCmd)
	course.Register(rootCmd)
}
