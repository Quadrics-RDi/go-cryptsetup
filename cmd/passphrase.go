// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"bytes"
	"github.com/WATgroup/errors"
	"os"
)

func readNewPassphrase(keyfile string) ([]byte, error) {
	return readPassphrase(keyfile, true)
}

func readExistingPassphrase(keyfile string) ([]byte, error) {
	return readPassphrase(keyfile, false)
}

func readPassphrase(keyfile string, verify bool) ([]byte, error) {

	if "" != keyfile {
		data, err := os.ReadFile(keyfile)
		if nil != err {
			return nil, err
		}
		return bytes.TrimRight(data, "\r\n"), nil
	}

	secret, err := ui.AskSecret("Enter passphrase: ")
	if nil != err {
		return nil, err
	}
	passphrase := []byte(secret)

	if 0 == len(passphrase) {
		return nil, errors.New("empty passphrase")
	}

	if !verify {
		return passphrase, nil
	}

	repeat, err := ui.AskSecret("Verify passphrase: ")
	if nil != err {
		return nil, err
	}

	if !bytes.Equal(passphrase, []byte(repeat)) {
		return nil, errors.New("passphrases do not match")
	}
	return passphrase, nil
}
