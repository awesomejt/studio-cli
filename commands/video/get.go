package video

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
)

var getJSON bool

var getCmd = &cobra.Command{
	Use:   "get <id>",
	Short: "Get a video by ID",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustVideoID(args)
		v, err := client().Get(id)
		if err != nil {
			return err
		}
		if getJSON {
			return output.JSON(v)
		}
		dur := ""
		if v.DurationSeconds != nil {
			dur = fmt.Sprintf("%ds", *v.DurationSeconds)
		}
		output.Table(
			[]string{"FIELD", "VALUE"},
			[][]string{
				{"ID", fmt.Sprintf("%d", v.ID)},
				{"Title", v.Title},
				{"Slug", v.Slug},
				{"Status", v.Status},
				{"Type", v.VideoType},
				{"Platform", v.TargetPlatform},
				{"YouTube ID", v.YouTubeVideoID},
				{"Duration", dur},
				{"Path", v.RelativePath},
				{"Created", v.CreatedAt},
				{"Updated", v.UpdatedAt},
			},
		)
		return nil
	},
}

func init() {
	getCmd.Flags().BoolVar(&getJSON, "json", false, "Output as JSON")
}
