package drives

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/spf13/cobra"
)

var getRootCmd = &cobra.Command{
	Use:   "get-root <drive-id>",
	Short: "Get the root item of a drive",
	Long:  "Retrieve the root driveItem of the given drive (space).",
	Example: `  opencloud drives get-root <drive-id>
  opencloud drives get-root <drive-id> -o table`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		driveID := args[0]
		body, status, err := cmd.Client.Do("GET", "/v1.0/drives/"+driveID+"/root", nil, nil)
		if err != nil {
			return err
		}
		if status != 200 {
			return formatAPIError(body, status)
		}

		// Decode as a generic map to avoid pulling in the full driveItem schema.
		var item map[string]interface{}
		if err := json.Unmarshal(body, &item); err != nil {
			return fmt.Errorf("parse response: %w", err)
		}

		if cmd.OutputFormat() == "table" {
			printRootItem(item)
			return nil
		}

		return outputJSON(item)
	},
}

func printRootItem(item map[string]interface{}) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "FIELD\tVALUE")
	fmt.Fprintln(w, "-----\t-----")
	fields := []string{"id", "name", "size", "webUrl", "eTag", "createdDateTime", "lastModifiedDateTime"}
	for _, f := range fields {
		if v, ok := item[f]; ok && v != nil {
			fmt.Fprintf(w, "%s\t%v\n", f, v)
		}
	}
	w.Flush()
}
