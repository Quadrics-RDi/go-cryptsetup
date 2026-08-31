// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var closeCmd = &cobra.Command{
	Use:   "close <name>",
	Short: "Close an open LUKS2 volume and remove its mapping",
	Long: "Remove the mapping <name> (/dev/mapper/<name>) and wipe the key from\n" +
		"kernel memory.\n\n" +
		"<name> is the name used when opening it with open.",

	Args: cobra.ExactArgs(1),
	RunE: doClose,
}

func init() {
	rootCmd.AddCommand(closeCmd)
}

func doClose(cmd *cobra.Command, args []string) error {
	return luks.Close(args[0], dryRun)
}
