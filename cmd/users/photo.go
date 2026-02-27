package users

import (
	"fmt"
	"os"

	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/spf13/cobra"
)

var photoOutput string

var photoCmd = &cobra.Command{
	Use:   "get-photo <user-id>",
	Short: "Download a user's profile photo",
	Long:  "Retrieve the profile photo of a user and save it to a file or print info.",
	Example: `  # Save photo to a file
  opencloud users get-photo alice --output alice.jpg

  # Print to stdout (useful for piping)
  opencloud users get-photo alice --output -`,
	Args: cobra.ExactArgs(1),
	RunE: func(c *cobra.Command, args []string) error {
		userID := args[0]

		data, contentType, status, err := cmd.Client.DoRaw("GET", "/v1.0/users/"+userID+"/photo/$value")
		if err != nil {
			return err
		}
		if status != 200 {
			return fmt.Errorf("API error %d: %s", status, string(data))
		}

		if photoOutput == "-" {
			_, err = os.Stdout.Write(data)
			return err
		}

		// Determine output filename.
		outFile := photoOutput
		if outFile == "" {
			ext := ".jpg"
			if contentType == "image/png" {
				ext = ".png"
			}
			outFile = userID + ext
		}

		if err := os.WriteFile(outFile, data, 0600); err != nil {
			return fmt.Errorf("write photo: %w", err)
		}

		fmt.Printf("Photo saved to %q (%d bytes, %s)\n", outFile, len(data), contentType)
		return nil
	},
}

func init() {
	photoCmd.Flags().StringVar(&photoOutput, "output", "", "Output file path (use '-' for stdout, default: <user-id>.jpg)")
}
