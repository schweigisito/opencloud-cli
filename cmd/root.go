package cmd

import (
	"fmt"
	"os"

	"github.com/opencloud-eu/opencloud-cli/internal/client"
	"github.com/spf13/cobra"
)

var (
	serverURL string
	username  string
	password  string
	token     string
	skipTLS   bool
	outputFmt string
)

// Client is the shared API client, initialized in PersistentPreRunE.
var Client *client.Client

var rootCmd = &cobra.Command{
	Use:   "opencloud",
	Short: "OpenCloud CLI - manage your OpenCloud instance",
	Long: `opencloud is a command-line tool for interacting with the OpenCloud
libre-graph API. It provides commands for managing users, groups, and more.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if serverURL == "" {
			serverURL = os.Getenv("OPENCLOUD_SERVER")
		}
		if serverURL == "" {
			return fmt.Errorf("server URL is required: use --server or set OPENCLOUD_SERVER")
		}
		if token == "" {
			token = os.Getenv("OPENCLOUD_TOKEN")
		}
		if username == "" {
			username = os.Getenv("OPENCLOUD_USERNAME")
		}
		if password == "" {
			password = os.Getenv("OPENCLOUD_PASSWORD")
		}
		Client = client.NewClient(serverURL+"/graph", token, username, password, skipTLS)
		return nil
	},
}

// AddCommand registers a subcommand with the root command.
func AddCommand(cmds ...*cobra.Command) {
	rootCmd.AddCommand(cmds...)
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&serverURL, "server", "", "OpenCloud server URL (e.g. https://cloud.example.com) [$OPENCLOUD_SERVER]")
	rootCmd.PersistentFlags().StringVar(&token, "token", "", "Bearer token for authentication [$OPENCLOUD_TOKEN]")
	rootCmd.PersistentFlags().StringVarP(&username, "username", "u", "", "Username for basic authentication [$OPENCLOUD_USERNAME]")
	rootCmd.PersistentFlags().StringVarP(&password, "password", "p", "", "Password for basic authentication [$OPENCLOUD_PASSWORD]")
	rootCmd.PersistentFlags().BoolVar(&skipTLS, "insecure", false, "Skip TLS certificate verification")
	rootCmd.PersistentFlags().StringVarP(&outputFmt, "output", "o", "json", "Output format: json or table")
}

// OutputFormat returns the requested output format.
func OutputFormat() string {
	return outputFmt
}
