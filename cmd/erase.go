// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var eraseCmd = &cobra.Command{
	Use: "erase <devspec>",

	Short: "Erase all keyslots of a LUKS2 volume (DESTRUCTIVE)",
	Long: "Erase ALL keyslots of <devspec>. Irreversible: with no keyslots no\n" +
		"passphrase can open the volume and the data becomes inaccessible.\n" +
		"Asks for confirmation unless -q is given.\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(1),
	RunE: doErase,
}

func init() {
	rootCmd.AddCommand(eraseCmd)
}

func doErase(cmd *cobra.Command, args []string) error {

	if !dryRun && !quiet {
		if !confirmErase(args[0]) {
			ui.Notice("erase aborted")
			return nil
		}
	}

	return luks.Erase(args[0], dryRun)
}

func confirmErase(devspec string) bool {
	ui.Warn("WARNING: this will erase ALL keyslots on " + devspec + ".")
	ui.Warn("The volume will become unusable and the data unrecoverable.")

	answer, err := ui.Ask("Type 'YES' in capital letters to continue: ")
	if nil != err {
		return false
	}

	return "YES" == answer
}
