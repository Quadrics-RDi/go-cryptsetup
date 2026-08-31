// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var openKeyfile string

var openCmd = &cobra.Command{
	Use:     "open <devspec> <name>",
	Aliases: []string{"luksOpen"},

	Short: "Open a LUKS2 volume as /dev/mapper/<name>",

	Long: "Unlock the LUKS2 volume on <devspec> with the passphrase and create\n" +
		"the mapping <name>, available at /dev/mapper/<name>.\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(2),
	RunE: doOpen,
}

func init() {
	openCmd.Flags().StringVarP(&openKeyfile, "keyfile", "f", "",
		"read the passphrase from a file")
	rootCmd.AddCommand(openCmd)
}

func doOpen(cmd *cobra.Command, args []string) error {

	passphrase, err := readExistingPassphrase(openKeyfile)
	if nil != err {
		return err
	}

	return luks.Open(args[0], args[1], passphrase, dryRun)
}
