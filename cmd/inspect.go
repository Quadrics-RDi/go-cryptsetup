// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"github.com/spf13/cobra"
	"oss.quadrics.eu/go-cryptsetup/luks"
)

var (
	dumpJSONMetadata bool
	dumpVolumeKey    bool
)

var inspectCmd = &cobra.Command{
	Use:   "inspect <devspec>",
	Short: "Dump the internal metadata of a LUKS2 header",
	Long: "Dump the internal LUKS2 header metadata of <devspec>.\n" +
		"Read-only, sensitive information (for debugging).\n\n" +
		"<devspec> is /dev/<devicenode> or UUID=<device_uuid>",

	Args: cobra.ExactArgs(1),
	RunE: doInspect,
}

func init() {
	f := inspectCmd.Flags()

	f.BoolVar(&dumpJSONMetadata, "dump-json-metadata", false, "dump the LUKS2 metadata as JSON (LUKS2 only)")
	f.BoolVar(&dumpVolumeKey, "dump-volume-key", false, "dump the volume key (sensitive, debug only)")

	inspectCmd.MarkFlagsMutuallyExclusive("dump-json-metadata", "dump-volume-key")

	rootCmd.AddCommand(inspectCmd)
}

func doInspect(cmd *cobra.Command, args []string) error {

	if dumpVolumeKey {
		return luks.InspectVolumeKey(args[0])
	}

	return luks.Inspect(args[0])
}
