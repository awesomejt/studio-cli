package video

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
	"gopkg.in/yaml.v3"
)

var exportFormat string

var exportCmd = &cobra.Command{
	Use:   "export <id>",
	Short: "Export a video as YAML or JSON",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustVideoID(args)
		data, err := client().Export(id)
		if err != nil {
			return err
		}
		switch exportFormat {
		case "json":
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			return enc.Encode(data)
		default:
			out, err := yaml.Marshal(data)
			if err != nil {
				return err
			}
			fmt.Print(string(out))
			return nil
		}
	},
}

var importFile string

var importCmd = &cobra.Command{
	Use:   "import [--file <path>]",
	Short: "Import videos from a YAML or JSON file",
	RunE: func(cmd *cobra.Command, args []string) error {
		var raw []byte
		var err error
		if importFile == "" || importFile == "-" {
			raw, err = os.ReadFile("/dev/stdin")
		} else {
			raw, err = os.ReadFile(importFile)
		}
		if err != nil {
			return fmt.Errorf("reading import file: %w", err)
		}

		// Try JSON first, then YAML.
		var items []map[string]any
		if err := json.Unmarshal(raw, &items); err != nil {
			if err2 := yaml.Unmarshal(raw, &items); err2 != nil {
				return fmt.Errorf("parsing import file (JSON: %v; YAML: %v)", err, err2)
			}
		}

		results, err := client().Import(items)
		if err != nil {
			return err
		}
		rows := make([][]string, len(results))
		for i, r := range results {
			id := fmt.Sprint(r["id"])
			action := fmt.Sprint(r["action"])
			slug := fmt.Sprint(r["slug"])
			rows[i] = []string{id, action, slug}
		}
		output.Table([]string{"ID", "ACTION", "SLUG"}, rows)
		return nil
	},
}

func init() {
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "yaml", "Output format: yaml|json")
	importCmd.Flags().StringVarP(&importFile, "file", "f", "", "Input file (- or empty = stdin)")
}
