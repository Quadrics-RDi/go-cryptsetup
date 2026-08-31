// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var tokenCmd = &cobra.Command{
	Use:   "token <subcommand>",
	Short: "Manipulate LUKS2 tokens",
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var tokenKeyDescription string
var tokenKeySlot int

var tokenAddCmd = &cobra.Command{
	Use:   "add <device>",
	Short: "Add a token to a LUKS2 volume",
	Long: "Add a token (luks2-keyring type) to the header of <device> and bind it\n" +
		"to the given keyslot (0 by default).\n\n" +
		"<device> is /dev/<devicenode> or UUID=<device_uuid>.",

	Args: cobra.ExactArgs(1),
	RunE: doTokenAdd,
}

func init() {
	tokenAddCmd.Flags().StringVarP(&tokenKeyDescription, "key-description", "k", "",
		"description of the key the token refers to")
	tokenAddCmd.Flags().IntVar(&tokenKeySlot, "key-slot", 0,
		"keyslot the token is bound to")
	tokenAddCmd.MarkFlagRequired("key-description")

	tokenCmd.AddCommand(tokenAddCmd)
	rootCmd.AddCommand(tokenCmd)
}

func doTokenAdd(cmd *cobra.Command, args []string) error {
	return luks.TokenAdd(args[0], tokenKeyDescription, tokenKeySlot, dryRun)
}
