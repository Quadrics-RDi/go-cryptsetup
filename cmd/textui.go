// SPDX-FileCopyrightText: © 2026 W-A-T EU Operations Oü
// SPDX-License-Identifier: MPL-2.0
// SPDX-FileContributor: Roberto Fernández <rfernandez@quadrics.es>

package cmd

import (
	"oss.yggdrasil.tech/textui"
	"oss.yggdrasil.tech/textui/cli"
)

var ui textui.TextUi

func initUI() {
	if nil != ui {
		return
	}

	term := cli.OpenTerm()
	if impl, ok := textui.Instance(textui.UI_Text, term).(textui.TextUi); ok {
		ui = impl
		return
	}
	ui = cli.New()
}
