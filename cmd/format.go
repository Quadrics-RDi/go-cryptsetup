// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/WATgroup/errors"
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var formatKeyfile string

var formatCmd = &cobra.Command{
	Use:     "format <device>",
	Aliases: []string{"create", "luksFormat"},

	Short: "Format a device as LUKS2",
	Long: "Write a new LUKS2 header on <device> and set the first passphrase\n" +
		"(keyslot 0). WARNING: this destroys the data on the device.\n\n" +
		"<device> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(1),
	RunE: doFormat,
}

func init() {
	formatCmd.Flags().StringVarP(&formatKeyfile, "keyfile", "f", "",
		"read the passphrase from a file")
	rootCmd.AddCommand(formatCmd)
}

func doFormat(cmd *cobra.Command, args []string) error {

	if !quiet && !dryRun {
		if !confirmOverwrite(args[0]) {
			return errors.New("aborted by user")
		}
	}

	passphrase, err := readNewPassphrase(formatKeyfile)
	if nil != err {
		return err
	}

	return luks.Format(args[0], passphrase, dryRun)
}

func confirmOverwrite(devspec string) bool {
	ui.Warn("WARNING: this will overwrite " + devspec + " and data will be lost.")

	answer, err := ui.Ask("Type 'yes' to continue: ")
	if nil != err {
		return false
	}
	return "yes" == answer
}
