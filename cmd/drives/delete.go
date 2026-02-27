package drives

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
	Use:   "delete <drive-id>",
	Short: "Delete a drive",
	Long:  "Permanently delete a drive (space) by its ID. Prompts for confirmation unless --force is given.",
	Example: `  opencloud drives delete <drive-id>
  opencloud drives delete <drive-id> --force`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		driveID := args[0]

		if !deleteForce {
			fmt.Printf("Are you sure you want to delete drive %q? [y/N] ", driveID)
			reader := bufio.NewReader(os.Stdin)
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer != "y" && answer != "yes" {
				fmt.Println("Aborted.")
				return nil
			}
		}

		body, status, err := cmd.Client.Do("DELETE", "/v1.0/drives/"+driveID, nil, nil)
		if err != nil {
			return err
		}
		if status != 204 {
			return formatAPIError(body, status)
		}

		fmt.Printf("Drive %q deleted successfully.\n", driveID)
		return nil
	},
}

func init() {
	deleteCmd.Flags().BoolVarP(&deleteForce, "force", "f", false, "Skip confirmation prompt")
}
