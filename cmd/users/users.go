package users

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/opencloud-eu/opencloud-cli/internal/types"
	"github.com/spf13/cobra"
)

// Cmd is the parent "users" command.
var Cmd = &cobra.Command{
	Use:   "users",
	Short: "Manage users",
	Long:  "Commands for listing, creating, updating, and deleting users via the libre-graph API.",
}

func init() {
	Cmd.AddCommand(listCmd)
	Cmd.AddCommand(getCmd)
	Cmd.AddCommand(createCmd)
	Cmd.AddCommand(updateCmd)
	Cmd.AddCommand(deleteCmd)
	Cmd.AddCommand(exportCmd)
	Cmd.AddCommand(photoCmd)
	Cmd.AddCommand(rolesCmd)
}

// buildQuery builds a url.Values map from optional OData params.
func buildQuery(search, filter, orderby string, selects, expands []string) url.Values {
	q := url.Values{}
	if search != "" {
		q.Set("$search", search)
	}
	if filter != "" {
		q.Set("$filter", filter)
	}
	if orderby != "" {
		q.Set("$orderby", orderby)
	}
	if len(selects) > 0 {
		q.Set("$select", strings.Join(selects, ","))
	}
	if len(expands) > 0 {
		q.Set("$expand", strings.Join(expands, ","))
	}
	return q
}

// printUsers renders a list of users as a table.
func printUsers(users []types.User) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tDISPLAY NAME\tUSERNAME\tMAIL\tENABLED\tTYPE")
	fmt.Fprintln(w, "----\t------------\t--------\t----\t-------\t----")
	for _, u := range users {
		enabled := ""
		if u.AccountEnabled != nil {
			if *u.AccountEnabled {
				enabled = "true"
			} else {
				enabled = "false"
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
			u.ID, u.DisplayName, u.OnPremisesSamAccountName, u.Mail, enabled, u.UserType)
	}
	w.Flush()
}

// printUser renders a single user as a table.
func printUser(u types.User) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "FIELD\tVALUE")
	fmt.Fprintln(w, "-----\t-----")
	fmt.Fprintf(w, "ID\t%s\n", u.ID)
	fmt.Fprintf(w, "Display Name\t%s\n", u.DisplayName)
	fmt.Fprintf(w, "Given Name\t%s\n", u.GivenName)
	fmt.Fprintf(w, "Surname\t%s\n", u.Surname)
	fmt.Fprintf(w, "Username\t%s\n", u.OnPremisesSamAccountName)
	fmt.Fprintf(w, "Mail\t%s\n", u.Mail)
	enabled := ""
	if u.AccountEnabled != nil {
		if *u.AccountEnabled {
			enabled = "true"
		} else {
			enabled = "false"
		}
	}
	fmt.Fprintf(w, "Account Enabled\t%s\n", enabled)
	fmt.Fprintf(w, "User Type\t%s\n", u.UserType)
	fmt.Fprintf(w, "Preferred Language\t%s\n", u.PreferredLanguage)
	if u.SignInActivity != nil && u.SignInActivity.LastSuccessfulSignInDateTime != nil {
		fmt.Fprintf(w, "Last Sign-In\t%s\n", u.SignInActivity.LastSuccessfulSignInDateTime.String())
	}
	w.Flush()
}

// outputJSON pretty-prints v as JSON.
func outputJSON(v interface{}) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}
