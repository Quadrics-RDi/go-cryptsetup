// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var suspendCmd = &cobra.Command{
	Use: "suspend <name>",

	Short: "Suspend an open LUKS2 volume and wipe its key from memory",
	Long: "Suspend the mapping <name> (/dev/mapper/<name>): all reads and writes are\n" +
		"blocked and the key is wiped from kernel memory. The mapping still exists; bring it\n" +
		"back with resume, which asks for the passphrase again.\n\n" +
		"<name> is the name used when opening it with open.",

	Args: cobra.ExactArgs(1),
	RunE: doSuspend,
}

func init() {
	rootCmd.AddCommand(suspendCmd)
}

func doSuspend(cmd *cobra.Command, args []string) error {
	return luks.Suspend(args[0], dryRun)
}
