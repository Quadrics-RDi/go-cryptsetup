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

func Status(name string) error {

	if "" == name {
		return errors.New("empty mapping name")
	}
	mapping := filepath.Join(k_MAPPER_DIR, name)
	if _, err := os.Stat(mapping); nil != err {
		return errors.Wrap(err, "no active mapping named "+name)
	}

	tracer.Tracef(1, "status: reading state of %s", mapping)

	tools.LuksStatus(name)

	return nil
}
