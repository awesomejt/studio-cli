package commands

import (
	"os"

	"github.com/spf13/cobra"
)

var completionCmd = &cobra.Command{
	Use:       "completion [bash|zsh|fish|powershell]",
	Short:     "Generate shell completion scripts",
	ValidArgs: []string{"bash", "zsh", "fish", "powershell"},
	Args:      cobra.MatchAll(cobra.ExactArgs(1), cobra.OnlyValidArgs),
	Long: `Generate an autocompletion script for studio in the specified shell.

Bash:
  source <(studio completion bash)
  # persist: echo 'source <(studio completion bash)' >> ~/.bashrc

Zsh:
  source <(studio completion zsh)
  # persist: echo 'source <(studio completion zsh)' >> ~/.zshrc

Fish:
  studio completion fish | source
  # persist: studio completion fish > ~/.config/fish/completions/studio.fish

PowerShell:
  studio completion powershell | Out-String | Invoke-Expression
`,
	RunE: func(cmd *cobra.Command, args []string) error {
		switch args[0] {
		case "bash":
			return rootCmd.GenBashCompletion(os.Stdout)
		case "zsh":
			return rootCmd.GenZshCompletion(os.Stdout)
		case "fish":
			return rootCmd.GenFishCompletion(os.Stdout, true)
		case "powershell":
			return rootCmd.GenPowerShellCompletion(os.Stdout)
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(completionCmd)
}
