package video

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

var (
	updateTitle     string
	updateShortName string
	updateVideoType string
	updateStatus    string
	updatePlatform  string
	updateYouTubeID string
	updatePath      string
	updateJSON      bool
)

var updateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Update a video",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id := mustVideoID(args)
		req := services.VideoUpdate{}
		if cmd.Flags().Changed("title") {
			req.Title = updateTitle
		}
		if cmd.Flags().Changed("short-name") {
			req.ShortName = updateShortName
		}
		if cmd.Flags().Changed("type") {
			req.VideoType = updateVideoType
		}
		if cmd.Flags().Changed("status") {
			req.Status = updateStatus
		}
		if cmd.Flags().Changed("platform") {
			req.TargetPlatform = updatePlatform
		}
		if cmd.Flags().Changed("youtube-id") {
			req.YouTubeVideoID = updateYouTubeID
		}
		if cmd.Flags().Changed("path") {
			req.RelativePath = updatePath
		}
		v, err := client().Update(id, req)
		if err != nil {
			return err
		}
		if updateJSON {
			return output.JSON(v)
		}
		fmt.Printf("Updated video #%d: %s\n", v.ID, v.Title)
		return nil
	},
}

func init() {
	updateCmd.Flags().StringVar(&updateTitle, "title", "", "New title")
	updateCmd.Flags().StringVar(&updateShortName, "short-name", "", "Short name / code")
	updateCmd.Flags().StringVar(&updateVideoType, "type", "", "Video type")
	updateCmd.Flags().StringVar(&updateStatus, "status", "", "Status")
	updateCmd.Flags().StringVar(&updatePlatform, "platform", "", "Target platform")
	updateCmd.Flags().StringVar(&updateYouTubeID, "youtube-id", "", "YouTube video ID")
	updateCmd.Flags().StringVar(&updatePath, "path", "", "Relative local path")
	updateCmd.Flags().BoolVar(&updateJSON, "json", false, "Output as JSON")
}
