package users

import (
	"encoding/json"
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var (
	listSearch  string
	listFilter  string
	listOrderby string
	listSelect  []string
	listExpand  []string
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List users",
	Long:  "Get all users, optionally filtered, searched, or sorted.",
	Example: `  # List all users
  opencloud --server https://cloud.example.com -u admin -p secret users list

  # Search by display name
  opencloud users list --search "Alice"

  # Filter users by group membership
  opencloud users list --filter "memberOf/any(x:x/id eq 'group-uuid')"

  # Sort by display name descending
  opencloud users list --orderby "displayName desc"

  # Expand group memberships
  opencloud users list --expand memberOf`,
	RunE: func(c *cobra.Command, args []string) error {
		q := buildQuery(listSearch, listFilter, listOrderby, listSelect, listExpand)
		body, status, err := cmd.Client.Do("GET", "/v1.0/users", q, nil)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		var list types.UserList
		if err := json.Unmarshal(body, &list); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			printUsers(list.Value)
			if list.ODataNextLink != "" {
				fmt.Printf("\n(more results available, use --filter or API pagination)\n")
			}
			return nil
		}

		return outputJSON(list)
	},
}

func init() {
	listCmd.Flags().StringVar(&listSearch, "search", "", "Search users by display name or other properties")
	listCmd.Flags().StringVar(&listFilter, "filter", "", "OData filter expression (e.g. \"memberOf/any(x:x/id eq 'uuid')\")")
	listCmd.Flags().StringVar(&listOrderby, "orderby", "", "Order by property (displayName, displayName desc, mail, mail desc, onPremisesSamAccountName, onPremisesSamAccountName desc)")
	listCmd.Flags().StringArrayVar(&listSelect, "select", nil, "Properties to return (id, displayName, mail, memberOf, onPremisesSamAccountName, surname)")
	listCmd.Flags().StringArrayVar(&listExpand, "expand", nil, "Related entities to expand (drive, drives, memberOf, appRoleAssignments)")
}

func formatAPIError(body []byte, status int) error {
	var apiErr types.ODataError
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.Error.Message != "" {
		return fmt.Errorf("API error %d: %s (%s)", status, apiErr.Error.Message, apiErr.Error.Code)
	}
	return fmt.Errorf("API error %d: %s", status, string(body))
}
