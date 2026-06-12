package course

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	httpclient "github.com/jasongtaylor/studio-cli/internal/client"
)

var courseTodoistCmd = shared.MakeTodoistCmd(
	func() string { return shared.ServiceURL("courses") },
	func() string { return shared.Org() },
	makeMapCoursesCmd(),
)

func makeMapCoursesCmd() *cobra.Command {
	var mapEnv string
	var mapDryRun bool
	cmd := &cobra.Command{
		Use:   "map-courses",
		Short: "Create Todoist projects for all unmapped courses",
		RunE: func(cc *cobra.Command, args []string) error {
			c := httpclient.New("todoist", shared.ServiceURL("courses"), shared.Org())
			body := map[string]any{
				"organization": shared.Org(),
				"environment":  mapEnv,
				"dry_run":      mapDryRun,
			}
			var result map[string]any
			if err := c.Post("/integrations/todoist/map-courses", body, &result); err != nil {
				return err
			}
			fmt.Printf("created: %v  skipped: %v  dry_run: %v\n",
				result["created"], result["skipped"], result["dry_run"])
			return nil
		},
	}
	cmd.Flags().StringVar(&mapEnv, "env", "test", "Environment: test|prod")
	cmd.Flags().BoolVar(&mapDryRun, "dry-run", true, "Preview without writing")
	return cmd
}
