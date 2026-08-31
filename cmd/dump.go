// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var dumpCmd = &cobra.Command{
	Use:     "dump <devspec>",
	Aliases: []string{"show"},

	Short: "Show the LUKS2 header of a device",
	Long: "Print the LUKS2 header of a device: metadata, keyslots, segments,\n" +
		"digests and tokens. This is a read-only operation.\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(1),
	RunE: doDump,
}

func init() {
	rootCmd.AddCommand(dumpCmd)
}

func doDump(cmd *cobra.Command, args []string) error {
	return luks.Dump(args[0])
}
