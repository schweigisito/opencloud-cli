package users

import (
	"encoding/json"
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var (
	createDisplayName  string
	createAccountName  string
	createMail         string
	createGivenName    string
	createSurname      string
	createPassword     string
	createEnabled      bool
	createForceChange  bool
	createLanguage     string
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new user",
	Long:  "Add a new user to the OpenCloud instance.",
	Example: `  # Create a minimal user
  opencloud users create --display-name "Alice Smith" --account-name alice --password secret

  # Create a user with full details
  opencloud users create \
    --display-name "Bob Jones" \
    --account-name bob \
    --mail bob@example.com \
    --given-name Bob \
    --surname Jones \
    --password secret123 \
    --force-change-password`,
	RunE: func(c *cobra.Command, args []string) error {
		if createDisplayName == "" {
			return fmt.Errorf("--display-name is required")
		}
		if createAccountName == "" {
			return fmt.Errorf("--account-name is required")
		}

		enabled := createEnabled
		user := types.User{
			DisplayName:              createDisplayName,
			OnPremisesSamAccountName: createAccountName,
			Mail:                     createMail,
			GivenName:                createGivenName,
			Surname:                  createSurname,
			AccountEnabled:           &enabled,
			PreferredLanguage:        createLanguage,
		}

		if createPassword != "" {
			user.PasswordProfile = &types.PasswordProfile{
				Password:                      createPassword,
				ForceChangePasswordNextSignIn: createForceChange,
			}
		}

		body, status, err := cmd.Client.Do("POST", "/v1.0/users", nil, user)
		if err != nil {
			return err
		}
		if status != 201 {
			return formatAPIError(body, status)
		}

		var created types.User
		if err := json.Unmarshal(body, &created); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			fmt.Printf("User created successfully.\n\n")
			printUser(created)
			return nil
		}

		return outputJSON(created)
	},
}

func init() {
	createCmd.Flags().StringVar(&createDisplayName, "display-name", "", "Display name (required)")
	createCmd.Flags().StringVar(&createAccountName, "account-name", "", "Username / SAM account name (required)")
	createCmd.Flags().StringVar(&createMail, "mail", "", "Email address")
	createCmd.Flags().StringVar(&createGivenName, "given-name", "", "First name")
	createCmd.Flags().StringVar(&createSurname, "surname", "", "Last name / surname")
	createCmd.Flags().StringVar(&createPassword, "password", "", "Initial password")
	createCmd.Flags().BoolVar(&createEnabled, "account-enabled", true, "Whether the account is enabled")
	createCmd.Flags().BoolVar(&createForceChange, "force-change-password", false, "Require password change on next sign-in")
	createCmd.Flags().StringVar(&createLanguage, "language", "", "Preferred language (ISO-639-1 code, e.g. 'en', 'de')")
}
