package ci

import (
	"github.com/spf13/cobra"
)

// CICmd represents the CI/CD command group
var CICmd = &cobra.Command{
	Use:   "ci",
	Short: "CI/CD commands",
	Long:  `Commands for continuous integration and deployment`,
}
