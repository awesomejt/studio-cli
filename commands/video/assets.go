package video

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/internal/output"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

var assetsJSON bool

var assetsCmd = &cobra.Command{
	Use:   "assets <video-id> [<asset-type> <state>]",
	Short: "List or update asset states for a video",
	Args:  cobra.RangeArgs(1, 3),
	RunE: func(cmd *cobra.Command, args []string) error {
		videoID := mustVideoID(args)

		if len(args) == 1 {
			// List mode
			assets, err := client().ListAssets(videoID)
			if err != nil {
				return err
			}
			if assetsJSON {
				return output.JSON(assets)
			}
			rows := make([][]string, len(assets))
			for i, a := range assets {
				rows[i] = []string{a.AssetType, a.State, a.Notes}
			}
			output.Table([]string{"TYPE", "STATE", "NOTES"}, rows)
			return nil
		}

		if len(args) != 3 {
			return fmt.Errorf("usage: studio video assets <video-id> <asset-type> <state>")
		}
		assetType, state := args[1], args[2]
		a, err := client().UpdateAsset(videoID, assetType, services.AssetUpdate{State: state})
		if err != nil {
			return err
		}
		if assetsJSON {
			return output.JSON(a)
		}
		fmt.Printf("Asset %s/%s → %s\n", assetType, fmt.Sprintf("#%d", videoID), a.State)
		return nil
	},
}

func init() {
	assetsCmd.Flags().BoolVar(&assetsJSON, "json", false, "Output as JSON")
}
