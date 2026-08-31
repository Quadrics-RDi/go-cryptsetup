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

func Erase(devspec string, dryRun bool) error {

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}

	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	if dryRun {
		tracer.Infof("dry-run: would erase all keyslots on %s", device)
		return nil
	}

	tracer.Tracef(1, "erase: removing all keyslots on %s", device)
	tools.LuksErase(device)

	return nil
}
