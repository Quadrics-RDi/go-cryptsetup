// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package luks

import (
	"os"

	"github.com/WATgroup/errors"
	"github.com/WATgroup/tracer"
	"oss.quadrics.eu/luks2/tools"
)

func Backup(devspec string, file string, dryRun bool) error {

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}

	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	if _, err := os.Stat(file); nil == err {
		return errors.New("backup file " + file + " already exists; refusing to overwrite")
	}

	if dryRun {
		tracer.Infof("dry-run: would back up metadata of %s to %s", device, file)
		return nil
	}

	tracer.Tracef(1, "backup: saving LUKS2 metadata of %s to %s", device, file)

	tools.LuksBackup(device, file)

	return nil
}
