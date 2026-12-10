package cmd

import (
	"fmt"
	"github.com/ente-io/cli/pkg/model"
	"github.com/spf13/cobra"
)

// catalogCmd represents the catalog command
var catalogCmd = &cobra.Command{
	Use:   "catalog",
	Short: "List and manage local album folders",
	Long: `The catalog command allows you to list albums from your Ente account(s)
and optionally create their corresponding local folders.

Examples:
  ente catalog                                  # List all albums from all configured accounts
  ente catalog --albums "Vacation*"             # List albums whose names start with "Vacation"
  ente catalog --exclude-albums "*2023*"        # List albums not containing "2023"
  ente catalog --create-folders                 # Create local folders for all albums
  ente catalog --albums "Family" --create-folders # Create local folder for the "Family" album
`,
	Run: func(cmd *cobra.Command, args []string) {
		recoverWithLog()
		shared, _ := cmd.Flags().GetBool("shared")
		hidden, _ := cmd.Flags().GetBool("hidden")
		albums, _ := cmd.Flags().GetStringSlice("albums")
		emails, _ := cmd.Flags().GetStringSlice("emails")
		excludeAlbums, _ := cmd.Flags().GetStringSlice("exclude-albums")
		createFolders, _ := cmd.Flags().GetBool("create-folders")

		filters := model.Filter{
			ExcludeShared: !shared,
			ExcludeHidden: !hidden,
			Albums:        albums,
			Emails:        emails,
			ExcludeAlbums: excludeAlbums,
			Reconcile:     false, // Reconcile is for export, not catalog listing
		}

		err := ctrl.Catalog(filters, createFolders)
		if err != nil {
			fmt.Printf("Error during catalog operation: %v\n", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(catalogCmd)
	catalogCmd.Flags().Bool("shared", true, "Set to false to include shared albums in the listing")
	catalogCmd.Flags().Bool("hidden", true, "Set to false to include hidden albums in the listing")
	catalogCmd.Flags().StringSlice("albums", []string{}, "Album names to include (supports glob patterns: *, ?, [])")
	catalogCmd.Flags().StringSlice("exclude-albums", []string{}, "Album names to exclude (supports glob patterns: *, ?, [])")
	catalogCmd.Flags().StringSlice("emails", []string{}, "Comma-separated list of account emails to list albums from")
	catalogCmd.Flags().BoolP("create-folders", "c", false, "Create local folders for the listed albums if they don't exist or need reconciliation")
}