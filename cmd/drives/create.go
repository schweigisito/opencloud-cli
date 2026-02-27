package drives

import (
	"encoding/json"
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new drive",
	Long:  "Create a new drive (space) of a specific type.",
	Example: `  # Create a minimal project space
  opencloud drives create --name "Mars Project"

  # Create a space with quota and description
  opencloud drives create \
    --name "Marketing" \
    --description "Marketing team collaboration area" \
    --quota 10737418240`,
	RunE: func(c *cobra.Command, args []string) error {
		name, _ := c.Flags().GetString("name")
		if name == "" {
			return fmt.Errorf("--name is required")
		}

		drive := types.Drive{Name: name}

		if desc, _ := c.Flags().GetString("description"); desc != "" {
			drive.Description = desc
		}
		if quota, _ := c.Flags().GetInt64("quota"); quota > 0 {
			drive.Quota = &types.Quota{Total: quota}
		}

		body, status, err := cmd.Client.Do("POST", "/v1.0/drives", nil, drive)
		if err != nil {
			return err
		}
		if status != 201 {
			return formatAPIError(body, status)
		}

		var created types.Drive
		if err := json.Unmarshal(body, &created); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			fmt.Println("Drive created successfully.")
			fmt.Println()
			printDrive(created)
			return nil
		}

		return outputJSON(created)
	},
}

func init() {
	createCmd.Flags().String("name", "", "Drive name (required)")
	createCmd.Flags().String("description", "", "Drive description")
	createCmd.Flags().Int64("quota", 0, "Storage quota in bytes (e.g. 10737418240 for 10 GiB)")
}
