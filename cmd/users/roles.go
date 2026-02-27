package users

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var rolesCmd = &cobra.Command{
	Use:   "roles",
	Short: "Manage app role assignments for a user",
	Long:  "Commands for listing, granting, and deleting app role assignments.",
}

var rolesListCmd = &cobra.Command{
	Use:   "list <user-id>",
	Short: "List app role assignments for a user",
	Long:  "Get all global app role assignments granted to a user.",
	Example: `  opencloud users roles list alice`,
	Args:    cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]
		body, status, err := cmd.Client.Do("GET", "/v1.0/users/"+userID+"/appRoleAssignments", nil, nil)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		var list types.AppRoleAssignmentList
		if err := json.Unmarshal(body, &list); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			printRoleAssignments(list.Value)
			return nil
		}

		return outputJSON(list)
	},
}

var (
	grantPrincipalID string
	grantResourceID  string
	grantAppRoleID   string
)

var rolesGrantCmd = &cobra.Command{
	Use:   "grant <user-id>",
	Short: "Grant an app role assignment to a user",
	Long: `Assign a global app role to a user. You need three IDs:
  - principal-id: the user's ID
  - resource-id: the service principal or application ID that defines the role
  - app-role-id: the role ID to assign`,
	Example: `  opencloud users roles grant alice \
    --principal-id 4c510ada-c86b-4815-8820-42cdf82c3d51 \
    --resource-id 910367f9-4041-4db1-961b-d1e98f708eaf \
    --app-role-id 54460fa7-9571-4611-b678-f7a4e8f4c2d5`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]

		if grantPrincipalID == "" || grantResourceID == "" || grantAppRoleID == "" {
			return fmt.Errorf("--principal-id, --resource-id, and --app-role-id are all required")
		}

		assignment := types.AppRoleAssignment{
			PrincipalID: grantPrincipalID,
			ResourceID:  grantResourceID,
			AppRoleID:   grantAppRoleID,
		}

		body, status, err := cmd.Client.Do("POST", "/v1.0/users/"+userID+"/appRoleAssignments", nil, assignment)
		if err != nil {
			return err
		}
		if status != 200 && status != 201 {
			return formatAPIError(body, status)
		}

		var created types.AppRoleAssignment
		if err := json.Unmarshal(body, &created); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			fmt.Println("App role assignment granted successfully.")
			fmt.Printf("  Assignment ID: %s\n", created.ID)
			return nil
		}

		return outputJSON(created)
	},
}

var rolesDeleteCmd = &cobra.Command{
	Use:   "delete <user-id> <assignment-id>",
	Short: "Delete an app role assignment from a user",
	Long:  "Remove a global app role assignment from a user.",
	Example: `  opencloud users roles delete alice 4c510ada-c86b-4815-8820-42cdf82c3d51:54460fa7-9571-4611-b678-f7a4e8f4c2d5`,
	Args:    cobra.ExactArgs(2),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]
		assignmentID := args[1]

		body, status, err := cmd.Client.Do(
			"DELETE",
			"/v1.0/users/"+userID+"/appRoleAssignments/"+assignmentID,
			nil, nil,
		)
		if err != nil {
			return err
		}
		if status != 204 {
			return formatAPIError(body, status)
		}

		fmt.Printf("App role assignment %q deleted from user %q.\n", assignmentID, userID)
		return nil
	},
}

func init() {
	rolesGrantCmd.Flags().StringVar(&grantPrincipalID, "principal-id", "", "The user's ID (required)")
	rolesGrantCmd.Flags().StringVar(&grantResourceID, "resource-id", "", "The resource service principal / application ID (required)")
	rolesGrantCmd.Flags().StringVar(&grantAppRoleID, "app-role-id", "", "The app role ID to assign (required)")

	rolesCmd.AddCommand(rolesListCmd)
	rolesCmd.AddCommand(rolesGrantCmd)
	rolesCmd.AddCommand(rolesDeleteCmd)
}

func printRoleAssignments(assignments []types.AppRoleAssignment) {
	if len(assignments) == 0 {
		fmt.Println("No app role assignments found.")
		return
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ASSIGNMENT ID\tAPP ROLE ID\tPRINCIPAL ID\tRESOURCE ID\tPRINCIPAL TYPE")
	fmt.Fprintln(w, "-------------\t-----------\t------------\t-----------\t--------------")
	for _, a := range assignments {
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n",
			a.ID, a.AppRoleID, a.PrincipalID, a.ResourceID, a.PrincipalType)
	}
	w.Flush()
}
