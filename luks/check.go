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

func Check(devspec string) (bool, error) {

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return false, err
	}

	if _, err := os.Stat(device); nil != err {
		return false, errors.Wrap(err, "cannot access "+device)
	}

	tracer.Tracef(1, "check: probing LUKS header on %s", device)

	return 0 == tools.IsLuks(device), nil
}
