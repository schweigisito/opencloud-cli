package users

import (
	"encoding/json"
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update <user-id>",
	Short: "Update a user",
	Long:  "Update properties of an existing user by their ID or username.",
	Example: `  # Change a user's display name
  opencloud users update alice --display-name "Alice Wonderland"

  # Change email address
  opencloud users update alice --mail alice@newdomain.com

  # Disable an account
  opencloud users update alice --account-enabled=false

  # Set preferred language
  opencloud users update alice --language fr`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]

		// Build update payload from changed flags only.
		update := types.User{}
		changed := false

		if c.Flags().Changed("display-name") {
			update.DisplayName, _ = c.Flags().GetString("display-name")
			changed = true
		}
		if c.Flags().Changed("mail") {
			update.Mail, _ = c.Flags().GetString("mail")
			changed = true
		}
		if c.Flags().Changed("given-name") {
			update.GivenName, _ = c.Flags().GetString("given-name")
			changed = true
		}
		if c.Flags().Changed("surname") {
			update.Surname, _ = c.Flags().GetString("surname")
			changed = true
		}
		if c.Flags().Changed("language") {
			update.PreferredLanguage, _ = c.Flags().GetString("language")
			changed = true
		}
		if c.Flags().Changed("account-enabled") {
			val, _ := c.Flags().GetBool("account-enabled")
			update.AccountEnabled = &val
			changed = true
		}
		if c.Flags().Changed("password") {
			pw, _ := c.Flags().GetString("password")
			forceChange, _ := c.Flags().GetBool("force-change-password")
			update.PasswordProfile = &types.PasswordProfile{
				Password:                      pw,
				ForceChangePasswordNextSignIn: forceChange,
			}
			changed = true
		}

		if !changed {
			return fmt.Errorf("no fields to update; specify at least one flag (e.g. --display-name)")
		}

		body, status, err := cmd.Client.Do("PATCH", "/v1.0/users/"+userID, nil, update)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		var updated types.User
		if err := json.Unmarshal(body, &updated); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			fmt.Printf("User updated successfully.\n\n")
			printUser(updated)
			return nil
		}

		return outputJSON(updated)
	},
}

func init() {
	updateCmd.Flags().String("display-name", "", "New display name")
	updateCmd.Flags().String("mail", "", "New email address")
	updateCmd.Flags().String("given-name", "", "New first name")
	updateCmd.Flags().String("surname", "", "New last name")
	updateCmd.Flags().String("language", "", "New preferred language (ISO-639-1 code)")
	updateCmd.Flags().Bool("account-enabled", true, "Enable or disable the account")
	updateCmd.Flags().String("password", "", "Set a new password")
	updateCmd.Flags().Bool("force-change-password", false, "Require password change on next sign-in")
}
