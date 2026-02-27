package drives

import (
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

// Cmd is the parent "drives" command.
var Cmd = &cobra.Command{
	Use:   "drives",
	Short: "Manage drives (spaces)",
	Long:  "Commands for listing, creating, updating, and deleting drives (spaces) via the libre-graph API.",
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(createCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(deleteCmd)
	Cmd.AddCommand(getRootCmd)
}

func printDrives(drives []types.Drive) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tNAME\tTYPE\tALIAS\tQUOTA USED\tQUOTA TOTAL\tSTATE")
	fmt.Fprintln(w, "--\t----\t----\t-----\t----------\t-----------\t-----")
	for _, d := range drives {
		used, total, state := "", "", ""
		if d.Quota != nil {
			used = fmt.Sprintf("%d", d.Quota.Used)
			total = fmt.Sprintf("%d", d.Quota.Total)
			state = d.Quota.State
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			d.ID, d.Name, d.DriveType, d.DriveAlias, used, total, state)
	}
	w.Flush()
}

func printDrive(d types.Drive) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "FIELD\tVALUE")
	fmt.Fprintln(w, "-----\t-----")
	fmt.Fprintf(w, "ID\t%s\n", d.ID)
	fmt.Fprintf(w, "Name\t%s\n", d.Name)
	fmt.Fprintf(w, "Type\t%s\n", d.DriveType)
	fmt.Fprintf(w, "Alias\t%s\n", d.DriveAlias)
	fmt.Fprintf(w, "Description\t%s\n", d.Description)
	fmt.Fprintf(w, "Web URL\t%s\n", d.WebURL)
	fmt.Fprintf(w, "Created\t%s\n", d.CreatedDateTime)
	fmt.Fprintf(w, "Last Modified\t%s\n", d.LastModifiedDateTime)
	if d.Owner != nil && d.Owner.User != nil {
		fmt.Fprintf(w, "Owner\t%s (%s)\n", d.Owner.User.DisplayName, d.Owner.User.ID)
	}
	if d.Quota != nil {
		fmt.Fprintf(w, "Quota Total\t%d bytes\n", d.Quota.Total)
		fmt.Fprintf(w, "Quota Used\t%d bytes\n", d.Quota.Used)
		fmt.Fprintf(w, "Quota Remaining\t%d bytes\n", d.Quota.Remaining)
		fmt.Fprintf(w, "Quota State\t%s\n", d.Quota.State)
	}
	w.Flush()
}

func outputJSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func formatAPIError(body []byte, status int) error {
	var apiErr types.ODataError
	if err := json.Unmarshal(body, &apiErr); err == nil && apiErr.Error.Message != "" {
		return fmt.Errorf("API error %d: %s (%s)", status, apiErr.Error.Message, apiErr.Error.Code)
	}
	return fmt.Errorf("API error %d: %s", status, string(body))
}
