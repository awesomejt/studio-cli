package course

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/jasongtaylor/studio-cli/commands/shared"
	"github.com/jasongtaylor/studio-cli/internal/prompt"
	"github.com/jasongtaylor/studio-cli/internal/scaffold"
	"github.com/jasongtaylor/studio-cli/internal/services"
)

var initDir string

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Interactively create a course and scaffold its local directory",
	Long: `Prompt for course fields, create the record via the API, then write a
project.yaml in the target directory (--dir or the current directory).
Use "studio course sync" afterward to scaffold chapter/lesson subdirectories.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("New course — press Enter to accept [defaults].")
		fmt.Println()

		title := prompt.Required("Title")
		abbr := prompt.Required("Abbreviation (short code, e.g. PY101)")
		description := prompt.Ask("Description", "")
		category := prompt.Ask("Category", "")
		platform := prompt.Ask("Target platform", "")
		status := prompt.Ask("Initial status", "planning")
		relPath := prompt.Ask("Relative path (blank = slug)", "")

		req := services.CourseCreate{
			Title:          title,
			Abbreviation:   abbr,
			Description:    description,
			Category:       category,
			TargetPlatform: platform,
			Status:         status,
		}
		if relPath != "" {
			req.RelativePath = relPath
		}

		c, err := client().Create(req)
		if err != nil {
			return fmt.Errorf("creating course: %w", err)
		}
		fmt.Printf("\nCreated course %d: %s (%s)\n", c.ID, c.Title, c.Slug)

		root := initDir
		if root == "" {
			cfg := shared.Cfg()
			root = cfg.Roots["courses"]
		}
		if root == "" {
			root, err = os.Getwd()
			if err != nil {
				return err
			}
		}

		// ApplyCourse needs a full *services.Course with Chapters populated.
		// A freshly created course has no chapters, so we scaffold just the
		// course root dir here; run "studio course sync" to add chapter dirs.
		fullCourse := &services.Course{
			ID:           c.ID,
			Title:        c.Title,
			Slug:         c.Slug,
			RelativePath: c.RelativePath,
		}
		res := scaffold.ApplyCourse(root, shared.Org(), fullCourse)
		if len(res.Errors) > 0 {
			for _, e := range res.Errors {
				fmt.Fprintf(os.Stderr, "Warning: %v\n", e)
			}
		} else {
			fmt.Printf("Directory: %s\n", res.CourseDir)
			fmt.Println("Tip: run `studio course sync` to scaffold chapter/lesson subdirectories.")
		}
		return nil
	},
}

func init() {
	initCmd.Flags().StringVar(&initDir, "dir", "", "Root directory for the new course (default: courses root from config)")
}
