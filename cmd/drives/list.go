package drives

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var (
	listFilter  string
	listOrderby string
	listBeta    bool
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all drives",
	Long:  "Get all available drives (spaces), optionally filtered or sorted.",
	Example: `  # List all drives as a table
  opencloud drives list -o table

  # Filter by type
  opencloud drives list --filter "driveType eq 'project'"

  # Filter by ID
  opencloud drives list --filter "id eq 'uuid'"

  # Sort by last modified descending
  opencloud drives list --orderby "lastModifiedDateTime desc"

  # Use the v1beta1 endpoint (returns unified roles instead of cs3 roles)
  opencloud drives list --beta`,
	RunE: func(c *cobra.Command, args []string) error {
		q := url.Values{}
		if listFilter != "" {
			q.Set("$filter", listFilter)
		}
		if listOrderby != "" {
			q.Set("$orderby", listOrderby)
		}

		apiPath := "/v1.0/drives"
		if listBeta {
			apiPath = "/v1beta1/drives"
		}

		body, status, err := cmd.Client.Do("GET", apiPath, q, nil)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		var list types.DriveList
		if err := json.Unmarshal(body, &list); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			printDrives(list.Value)
			return nil
		}

		return outputJSON(list)
	},
}

func init() {
	listCmd.Flags().StringVar(&listFilter, "filter", "", "OData filter expression (e.g. \"driveType eq 'project'\")")
	listCmd.Flags().StringVar(&listOrderby, "orderby", "", "Sort order (e.g. lastModifiedDateTime desc, name asc)")
	listCmd.Flags().BoolVar(&listBeta, "beta", false, "Use v1beta1 endpoint (returns unified roles)")
}
