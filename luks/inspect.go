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

func Inspect(devspec string) error {

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}

	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	tracer.Tracef(1, "inspect: dumping LUKS2 metadata from %s", device)

	tools.LuksInspect(device)

	return nil
}

func InspectVolumeKey(devspec string) error {
	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}
	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	tracer.Tracef(1, "inspect: dumping volume key from %s", device)

	tools.LuksInspectMK(device)

	return nil
}
