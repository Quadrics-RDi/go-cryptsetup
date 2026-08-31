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

func Dump(devspec string) error {

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}

	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	tracer.Tracef(1, "dump: reading LUKS2 header from %s", device)

	if err := tools.LuksDump(device); err != nil {
		return errors.Wrap(err, "dump failed for "+device)
	}

	return nil
}
