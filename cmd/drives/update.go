package drives

import (
	"encoding/json"
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update <drive-id>",
	Short: "Update a drive",
	Long:  "Update properties of an existing drive (space). Only the flags you specify are sent.",
	Example: `  # Rename a drive
  opencloud drives update <drive-id> --name "New Name"

  # Change description
  opencloud drives update <drive-id> --description "Updated description"

  # Change quota
  opencloud drives update <drive-id> --quota 21474836480

  # Set a drive image (by driveItem ID)
  opencloud drives update <drive-id> --image-id <item-id>

  # Set a drive readme (by driveItem ID)
  opencloud drives update <drive-id> --readme-id <item-id>`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		driveID := args[0]
		update := types.DriveUpdate{}
		changed := false

		if c.Flags().Changed("name") {
			update.Name, _ = c.Flags().GetString("name")
			changed = true
		}
		if c.Flags().Changed("description") {
			update.Description, _ = c.Flags().GetString("description")
			changed = true
		}
		if c.Flags().Changed("quota") {
			total, _ := c.Flags().GetInt64("quota")
			update.Quota = &types.QuotaUpdate{Total: total}
			changed = true
		}
		if c.Flags().Changed("image-id") {
			id, _ := c.Flags().GetString("image-id")
			update.Special = append(update.Special, types.DriveSpecialItem{
				ID:            id,
				SpecialFolder: &types.SpecialFolder{Name: "image"},
			})
			changed = true
		}
		if c.Flags().Changed("readme-id") {
			id, _ := c.Flags().GetString("readme-id")
			update.Special = append(update.Special, types.DriveSpecialItem{
				ID:            id,
				SpecialFolder: &types.SpecialFolder{Name: "readme"},
			})
			changed = true
		}

		if !changed {
			return fmt.Errorf("no fields to update; specify at least one flag (e.g. --name)")
		}

		body, status, err := cmd.Client.Do("PATCH", "/v1.0/drives/"+driveID, nil, update)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		var updated types.Drive
		if err := json.Unmarshal(body, &updated); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			fmt.Println("Drive updated successfully.")
			fmt.Println()
			printDrive(updated)
			return nil
		}

		return outputJSON(updated)
	},
}

func init() {
	updateCmd.Flags().String("name", "", "New drive name")
	updateCmd.Flags().String("description", "", "New drive description")
	updateCmd.Flags().Int64("quota", 0, "New storage quota in bytes")
	updateCmd.Flags().String("image-id", "", "DriveItem ID to set as the drive's image")
	updateCmd.Flags().String("readme-id", "", "DriveItem ID to set as the drive's readme")
}
