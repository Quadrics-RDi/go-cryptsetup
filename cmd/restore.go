// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var restoreCmd = &cobra.Command{
	Use:   "restore <devspec> <file>",
	Short: "Restore the LUKS2 header metadata from a file",
	Long: "Write the LUKS2 metadata backup from <file> onto <devspec>\n" +
		"(headers, JSON and keyslots). Undoes a backup.\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(2),
	RunE: doRestore,
}

func init() {
	rootCmd.AddCommand(restoreCmd)
}

func doRestore(cmd *cobra.Command, args []string) error {
	return luks.Restore(args[0], args[1], dryRun)
}
