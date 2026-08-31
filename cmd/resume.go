// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var resumeKeyfile string

var resumeCmd = &cobra.Command{
	Use: "resume <devspec> <name>",

	Short: "Resume a suspended LUKS2 volume",
	Long: "Resume the mapping <name> (/dev/mapper/<name>) previously suspended with\n" +
		"suspend: load the key back into the kernel and unblock reads and writes.\n" +
		"It asks for the passphrase, because the key was wiped from memory on\n" +
		"suspend.\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>.\n" +
		"<name> is the name used when opening it with open.",

	Args: cobra.ExactArgs(2),
	RunE: doResume,
}

func init() {
	resumeCmd.Flags().StringVarP(&resumeKeyfile, "keyfile", "f", "",
		"read the passphrase from a file")
	rootCmd.AddCommand(resumeCmd)
}

func doResume(cmd *cobra.Command, args []string) error {

	passphrase, err := readExistingPassphrase(resumeKeyfile)
	if nil != err {
		return err
	}

	return luks.Resume(args[0], args[1], passphrase, dryRun)
}
