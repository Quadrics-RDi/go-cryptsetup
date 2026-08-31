package luks

import (
	"os"

	"github.com/WATgroup/errors"
	"github.com/WATgroup/tracer"
	"oss.quadrics.eu/luks2/tools"
)

func TokenAdd(devspec string, keyDescription string, keySlot int, dryRun bool) error {

	device, err := ResolveDevSpec(devspec)
	if nil != err {
		return err
	}

	if "" == keyDescription {
		return errors.New("empty key description")
	}

	if _, err := os.Stat(device); nil != err {
		return errors.Wrap(err, "cannot access "+device)
	}

	if dryRun {
		tracer.Infof("dry-run: would add a token on keyslot %d of %s", keySlot, device)
		return nil
	}

	tracer.Tracef(1, "token: adding token on keyslot %d of %s", keySlot, device)

	tools.LuksTokenAdd(device, keyDescription, keySlot)

	return nil
}
