// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package main

import (
	"github.com/WATgroup/cliapp"
	"oss.quadrics.eu/go-cryptsetup/cmd"
)

const gitCommit = "%GIT_COMMIT%"

var appInfo = cliapp.AppInfo{
	Name:      "go-cryptsetup",
	Version:   "0.1.0",
	GitTag:    "v0.1.0",
	Copyright: "(C) 2026 Quadrics Sistemas",
	Email:     "go-cryptsetup@oss.w-a-t.dev",
}

func main() {
	app := cliapp.New(appInfo)
	app.SetMetadata(map[string]interface{}{
		"gitCommit": gitCommit,
	})
	app.SetAuthors(
		cliapp.Author{Name: "Roberto Fernández", Email: "go-cryptsetup@oss.w-a-t.dev"},
	)

	app.SetCommander(cmd.Root())

	app.Run()
}
