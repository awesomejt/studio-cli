package commands

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/jasongtaylor/studio-cli/internal/config"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage studio CLI configuration",
}

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Print a config value",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		key := args[0]
		switch key {
		case "organization":
			fmt.Println(cfg.Organization)
		case "export_format":
			fmt.Println(cfg.ExportFormat)
		default:
			// Support dotted keys: apis.videos, roots.courses
			parts := strings.SplitN(key, ".", 2)
			if len(parts) == 2 {
				switch parts[0] {
				case "apis":
					fmt.Println(cfg.APIs[parts[1]])
					return nil
				case "roots":
					fmt.Println(cfg.Roots[parts[1]])
					return nil
				}
			}
			return fmt.Errorf("unknown key %q", key)
		}
		return nil
	},
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a config value and save",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		key, val := args[0], args[1]
		switch key {
		case "organization":
			cfg.Organization = val
		case "export_format":
			cfg.ExportFormat = val
		default:
			parts := strings.SplitN(key, ".", 2)
			if len(parts) == 2 {
				switch parts[0] {
				case "apis":
					if cfg.APIs == nil {
						cfg.APIs = map[string]string{}
					}
					cfg.APIs[parts[1]] = val
					if err := config.Save(cfg); err != nil {
						return err
					}
					fmt.Printf("Set %s = %s\n", key, val)
					return nil
				case "roots":
					if cfg.Roots == nil {
						cfg.Roots = map[string]string{}
					}
					cfg.Roots[parts[1]] = val
					if err := config.Save(cfg); err != nil {
						return err
					}
					fmt.Printf("Set %s = %s\n", key, val)
					return nil
				}
			}
			return fmt.Errorf("unknown key %q", key)
		}
		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("Set %s = %s\n", key, val)
		return nil
	},
}

var configListCmd = &cobra.Command{
	Use:   "list",
	Short: "Print all config values",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		data, err := yaml.Marshal(cfg)
		if err != nil {
			return err
		}
		p, _ := config.Path()
		fmt.Printf("# %s\n", p)
		fmt.Print(string(data))
		return nil
	},
}

var configMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Migrate ~/.cman.yaml to ~/.config/studio/config.yaml",
	RunE: func(cmd *cobra.Command, args []string) error {
		cmanPath, exists := config.LegacyCmanPath()
		if !exists {
			fmt.Println("No ~/.cman.yaml found — nothing to migrate.")
			return nil
		}

		// Already have a studio config?
		newPath, err := config.Path()
		if err != nil {
			return err
		}
		if _, err := os.Stat(newPath); err == nil {
			fmt.Printf("Studio config already exists at %s\n", newPath)
			fmt.Println("Delete it manually before re-running migrate.")
			return nil
		}

		// Parse the old file as a generic map.
		data, err := os.ReadFile(cmanPath)
		if err != nil {
			return fmt.Errorf("reading %s: %w", cmanPath, err)
		}
		var old map[string]any
		if err := yaml.Unmarshal(data, &old); err != nil {
			return fmt.Errorf("parsing %s: %w", cmanPath, err)
		}

		cfg := config.Defaults()

		// Map best-effort cman keys → studio keys.
		if v, ok := old["organization"]; ok {
			cfg.Organization = fmt.Sprint(v)
		} else if v, ok := old["organization-name"]; ok {
			cfg.Organization = fmt.Sprint(v)
		} else if v, ok := old["organization-id"]; ok {
			cfg.Organization = fmt.Sprint(v)
		}
		if v, ok := old["api-url"]; ok {
			// cman had a single api-url pointing at courses; map to courses.
			cfg.APIs["courses"] = fmt.Sprint(v)
		}
		if v, ok := old["default-export-format"]; ok {
			cfg.ExportFormat = fmt.Sprint(v)
		}

		if err := config.Save(cfg); err != nil {
			return err
		}
		fmt.Printf("Migrated %s → %s\n", cmanPath, newPath)
		fmt.Println("Review the new file and adjust api URLs for playlists and videos.")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configGetCmd)
	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configListCmd)
	configCmd.AddCommand(configMigrateCmd)
}
