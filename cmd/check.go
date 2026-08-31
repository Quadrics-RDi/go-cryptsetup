// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"os"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var checkCmd = &cobra.Command{
	Use:     "check <devspec>",
	Aliases: []string{"isLuks"},

	Short: "Check whether a device has a LUKS header",

	Long: "Check if <devspec> has a LUKS header. This is a read-only\n" +
		"Exit code: 0 = LUKS, 1 = not LUKS\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(1),
	RunE: doCheck,
}

func init() {
	rootCmd.AddCommand(checkCmd)
}

func doCheck(cmd *cobra.Command, args []string) error {
	isLuks, err := luks.Check(args[0])
	if nil != err {
		return err
	}

	if isLuks {
		if !quiet {
			//fmt.Printf("%s is LUKS2\n", args[0])
			ui.Say("Check")
			ui.Say(args[0] + " is LUKS2")
		}
		return nil
	}

	if !quiet {
		//fmt.Printf("%s is not a LUKS device\n", args[0])
		ui.Say("Check")
		ui.Say(args[0] + " is not a LUKS device")
	}
	os.Exit(1)
	return nil
}
