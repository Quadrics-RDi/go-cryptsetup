// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package luks

import (
	"os"

	"github.com/WATgroup/errors"
	"github.com/WATgroup/tracer"
	misc "oss.quadrics.eu/luks2/misc"
	"oss.quadrics.eu/luks2/tools"
)

func Format(devspec string, passphrase []byte, dryRun bool) error {

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}

	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	if dryRun {
		tracer.Infof("dry-run: would write a LUKS2 header to %s", device)
		return nil
	}

	tracer.Tracef(1, "format: writing LUKS2 header to %s", device)

	masterKey := misc.RandomBytes(64)
	argonSalt := misc.RandomBytes(32)
	digestSalt := misc.RandomBytes(32)
	headerSalt := misc.RandomBytes(64)
	headerSalt2 := misc.RandomBytes(64)

	tools.LuksFormat(device, passphrase, masterKey, argonSalt, digestSalt, headerSalt, headerSalt2)

	return nil
}
