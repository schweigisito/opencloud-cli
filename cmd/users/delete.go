package users

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/spf13/cobra"
)

var deleteForce bool

var deleteCmd = &cobra.Command{
	Use:   "delete <user-id>",
	Short: "Delete a user",
	Long:  "Permanently delete a user by their ID or username.",
	Example: `  # Delete a user (with confirmation prompt)
  opencloud users delete alice

  # Delete without confirmation
  opencloud users delete alice --force`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]

		if !deleteForce {
			fmt.Printf("Are you sure you want to delete user %q? [y/N] ", userID)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		body, status, err := cmd.Client.Do("DELETE", "/v1.0/users/"+userID, nil, nil)
		if err != nil {
			return err
		}
		if status != 204 {
			return formatAPIError(body, status)
		}

		fmt.Printf("User %q deleted successfully.\n", userID)
		return nil
	},
}

func init() {
	deleteCmd.Flags().BoolVarP(&deleteForce, "force", "f", false, "Skip confirmation prompt")
}
