// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var statusCmd = &cobra.Command{
	Use: "status <name>",

	Short: "Show the status of an open LUKS2 volume",
	Long: "Report whether the mapping <name> (/dev/mapper/<name>) is active and\n" +
		"print its details: type, cipher, key size, device, sector size, offset,\n" +
		"size and mode. Read-only.\n\n" +
		"<name> is the name used when opening it with open.",

	Args: cobra.ExactArgs(1),
	RunE: doStatus,
}

func init() {
	rootCmd.AddCommand(statusCmd)
}

func doStatus(cmd *cobra.Command, args []string) error {
	return luks.Status(args[0])
}
