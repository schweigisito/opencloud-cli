package users

import (
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var exportStorageLocation string

var exportCmd = &cobra.Command{
	Use:   "export-personal-data <user-id>",
	Short: "Export personal data for a user",
	Long: `Request an export of a user's personal data. The data will be saved
as a file in the user's personal space at the specified location.`,
	Example: `  # Export personal data to a specific path
  opencloud users export-personal-data alice --storage-location "/personal-data-export.zip"

  # Export without specifying a location (server chooses default)
  opencloud users export-personal-data alice`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]

		var reqBody interface{}
		if exportStorageLocation != "" {
			reqBody = types.ExportPersonalDataRequest{StorageLocation: exportStorageLocation}
		}

		body, status, err := cmd.Client.Do("POST", "/v1.0/users/"+userID+"/exportPersonalData", nil, reqBody)
		if err != nil {
			return err
		}
		if status != 202 {
			return formatAPIError(body, status)
		}

		fmt.Printf("Personal data export requested for user %q. The file will be created in the user's personal space.\n", userID)
		return nil
	},
}

func init() {
	exportCmd.Flags().StringVar(&exportStorageLocation, "storage-location", "", "Path in the user's personal space where the export file will be created")
}
