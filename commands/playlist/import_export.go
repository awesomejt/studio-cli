package playlist

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
	"gopkg.in/yaml.v3"
)

var plExportFormat string

var exportCmd = &cobra.Command{
	Use:   "export <id>",
	Short: "Export a playlist as YAML or JSON",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustPlaylistID(args)
		data, err := client().Export(id)
		if err != nil {
			return err
		}
		switch plExportFormat {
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

var plImportFile string

var importCmd = &cobra.Command{
	Use:   "import [--file <path>]",
	Short: "Import playlists from a YAML or JSON file",
	RunE: func(cmd *cobra.Command, args []string) error {
		var raw []byte
		var err error
		if plImportFile == "" || plImportFile == "-" {
			raw, err = os.ReadFile("/dev/stdin")
		} else {
			raw, err = os.ReadFile(plImportFile)
		}
		if err != nil {
			return fmt.Errorf("reading import file: %w", err)
		}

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
			rows[i] = []string{fmt.Sprint(r["id"]), fmt.Sprint(r["action"]), fmt.Sprint(r["slug"])}
		}
		output.Table([]string{"ID", "ACTION", "SLUG"}, rows)
		return nil
	},
}

func init() {
	exportCmd.Flags().StringVarP(&plExportFormat, "format", "f", "yaml", "Output format: yaml|json")
	importCmd.Flags().StringVarP(&plImportFile, "file", "f", "", "Input file (- or empty = stdin)")
}
