// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/WATgroup/tracer"
	"github.com/spf13/cobra"
)

var (
	verbosity      int
	dryRun         bool
	quiet          bool
	disableLocking bool
)

var rootCmd = &cobra.Command{
	Use:   "go-cryptsetup [global-flags] <command> [command-flags] [args]",
	Short: "Manage LUKS2 encrypted volumes",
	Long: "go-cryptsetup provides a subset of cryptsetup to manage LUKS2\n" +
		"encrypted volumes, as part of the Aizen Security data governance\n" +
		"suite.",

	SilenceUsage: true,

	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		tracer.SetLevel(verbosity)
		initUI()
		return nil
	},

	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func Root() *cobra.Command {
	return rootCmd
}

func init() {
	pf := rootCmd.PersistentFlags()

	pf.CountVarP(&verbosity, "verbose", "v", "increase verbosity (repeatable: -v, -vv, -vvv)")
	pf.BoolVarP(&dryRun, "dry-run", "n", false, "dry run: do not modify devices (read-only)")
	pf.BoolVarP(&quiet, "quiet", "q", false, "quiet: skip prompts where possible (for scripts)")
	pf.BoolVar(&disableLocking, "disable-locking", false, "disable on-disk metadata lock protection (LUKS2 only)")
}
