package course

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
	Short: "Export a course tree as YAML or JSON",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustCourseID(args)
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
	Short: "Import courses from a YAML or JSON file (supports legacy course.yaml shape)",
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

		// Accept either a list or a single object (legacy course.yaml is a single dict).
		var items []map[string]any
		if err := json.Unmarshal(raw, &items); err != nil {
			var single map[string]any
			if err2 := json.Unmarshal(raw, &single); err2 == nil {
				items = []map[string]any{single}
			} else if err3 := yaml.Unmarshal(raw, &items); err3 != nil {
				var singleYAML map[string]any
				if err4 := yaml.Unmarshal(raw, &singleYAML); err4 == nil {
					items = []map[string]any{singleYAML}
				} else {
					return fmt.Errorf("parsing import file (JSON: %v; YAML: %v)", err, err3)
				}
			}
		}

		results, err := client().Import(items)
		if err != nil {
			return err
		}
		rows := make([][]string, len(results))
		for i, r := range results {
			rows[i] = []string{
				fmt.Sprint(r["id"]),
				fmt.Sprint(r["action"]),
				fmt.Sprint(r["abbreviation"]),
				fmt.Sprint(r["slug"]),
			}
		}
		output.Table([]string{"ID", "ACTION", "ABBR", "SLUG"}, rows)
		return nil
	},
}

func init() {
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "yaml", "Output format: yaml|json")
	importCmd.Flags().StringVarP(&importFile, "file", "f", "", "Input file (- or empty = stdin)")
}
