// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"

	"git.w-a-t.group/rfernandez/go-cryptsetup/luks"
)

var backupCmd = &cobra.Command{
	Use:   "backup <devspec> <file>",
	Short: "Save the LUKS2 header metadata to a file",
	Long: "Save a copy of the LUKS2 metadata area of <devspec> to <file>\n" +
		"(headers, JSON and keyslots). Used to recover the volume config.\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(2),
	RunE: doBackup,
}

func init() {
	rootCmd.AddCommand(backupCmd)
}

func doBackup(cmd *cobra.Command, args []string) error {
	return luks.Backup(args[0], args[1], dryRun)
}
