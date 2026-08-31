// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package luks

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/WATgroup/errors"
)

const (
	k_UUID_PREFIX = "UUID="
	k_BY_UUID_DIR = "/dev/disk/by-uuid"
)

func ResolveDevSpec(spec string) (string, error) {

	if "" == spec {
		return "", errors.New("empty devspec")
	}

	if !strings.HasPrefix(spec, k_UUID_PREFIX) {
		return spec, nil
	}

	uuid := strings.TrimPrefix(spec, k_UUID_PREFIX)
	if "" == uuid {
		return "", errors.New(fmt.Sprintf("devspec %q: missing UUID value", spec))
	}

	device, err := filepath.EvalSymlinks(filepath.Join(k_BY_UUID_DIR, uuid))
	if nil != err {
		return "", errors.Wrap(err, "no device found with UUID "+uuid)
	}

	return device, nil
}
