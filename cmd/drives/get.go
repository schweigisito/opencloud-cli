package drives

import (
	"encoding/json"
	"fmt"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:   "get <drive-id>",
	Short: "Get a drive by ID",
	Long:  "Retrieve a single drive (space) by its ID.",
	Example: `  opencloud drives get 4c510ada-c86b-4815-8820-42cdf82c3d51
  opencloud drives get 4c510ada-c86b-4815-8820-42cdf82c3d51 -o table`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		driveID := args[0]
		body, status, err := cmd.Client.Do("GET", "/v1.0/drives/"+driveID, nil, nil)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		var drive types.Drive
		if err := json.Unmarshal(body, &drive); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			printDrive(drive)
			return nil
		}

		return outputJSON(drive)
	},
}
