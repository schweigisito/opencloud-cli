package users

import (
	"encoding/json"
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var (
	getSelect []string
	getExpand []string
)

var getCmd = &cobra.Command{
	Use:   "get <user-id>",
	Short: "Get a user by ID or username",
	Long:  "Retrieve a single user by their ID or onPremisesSamAccountName.",
	Example: `  # Get a user by ID
  opencloud users get 4c510ada-c86b-4815-8820-42cdf82c3d51

  # Get a user with their group memberships expanded
  opencloud users get alice --expand memberOf

  # Get only specific fields
  opencloud users get alice --select id,displayName,mail`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]
		q := buildQuery("", "", "", getSelect, getExpand)
		body, status, err := cmd.Client.Do("GET", "/v1.0/users/"+userID, q, nil)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		var user types.User
		if err := json.Unmarshal(body, &user); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			printUser(user)
			return nil
		}

		return outputJSON(user)
	},
}

func init() {
	getCmd.Flags().StringArrayVar(&getSelect, "select", nil, "Properties to return (id, displayName, drive, drives, mail, memberOf, onPremisesSamAccountName, surname)")
	getCmd.Flags().StringArrayVar(&getExpand, "expand", nil, "Related entities to expand (drive, drives, memberOf, appRoleAssignments)")
}
