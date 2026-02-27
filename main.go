package main

import (
	"github.com/opencloud-eu/opencloud-cli/cmd"
	"github.com/opencloud-eu/opencloud-cli/cmd/drives"
	"github.com/opencloud-eu/opencloud-cli/cmd/users"
)

func main() {
	cmd.AddCommand(users.Cmd)
	cmd.AddCommand(drives.Cmd)
	cmd.Execute()
}
