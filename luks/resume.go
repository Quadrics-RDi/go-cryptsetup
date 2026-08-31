// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package luks

import (
	"os"
	"path/filepath"

	"github.com/WATgroup/errors"
	"github.com/WATgroup/tracer"
	"oss.quadrics.eu/luks2/tools"
)

func Resume(devspec string, name string, passphrase []byte, dryRun bool) error {

	if "" == name {
		return errors.New("empty mapping name")
	}

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}

	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	mapping := filepath.Join(k_MAPPER_DIR, name)

	if _, err := os.Stat(mapping); nil != err {
		return errors.Wrap(err, "no active mapping named "+name)
	}

	if dryRun {
		tracer.Infof("dry-run: would resume mapping %s backed by %s", mapping, device)
		return nil
	}

	tracer.Tracef(1, "resume: resuming mapping %s backed by %s", mapping, device)

	return tools.LuksResume(device, passphrase, name)
}
