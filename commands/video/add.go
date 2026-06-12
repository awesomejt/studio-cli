package video

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

var (
	addShortName  string
	addVideoType  string
	addStatus     string
	addPlatform   string
	addYouTubeID  string
	addPath       string
	addJSON       bool
)

var addCmd = &cobra.Command{
	Use:   "add <title>",
	Short: "Create a new video",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		title := args[0]
		req := services.VideoCreate{
			Title:          title,
			ShortName:      addShortName,
			VideoType:      addVideoType,
			Status:         addStatus,
			TargetPlatform: addPlatform,
			YouTubeVideoID: addYouTubeID,
			RelativePath:   addPath,
		}
		v, err := client().Create(req)
		if err != nil {
			return err
		}
		if addJSON {
			return output.JSON(v)
		}
		fmt.Printf("Created video #%d: %s (slug: %s)\n", v.ID, v.Title, v.Slug)
		return nil
	},
}

func init() {
	addCmd.Flags().StringVar(&addShortName, "short-name", "", "Short name / code")
	addCmd.Flags().StringVar(&addVideoType, "type", "other", "Video type (presentation|screen|talking_head|short|other)")
	addCmd.Flags().StringVar(&addStatus, "status", "planning", "Initial status")
	addCmd.Flags().StringVar(&addPlatform, "platform", "youtube", "Target platform")
	addCmd.Flags().StringVar(&addYouTubeID, "youtube-id", "", "YouTube video ID")
	addCmd.Flags().StringVar(&addPath, "path", "", "Relative local path")
	addCmd.Flags().BoolVar(&addJSON, "json", false, "Output as JSON")
}
