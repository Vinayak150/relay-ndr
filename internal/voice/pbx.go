package voice

import (
	"context"
	"errors"
	"os"
	"path/filepath"
)

// LocalPBX hands one synthetic call to a network-isolated Asterisk test
// instance. No user-supplied number, channel, filename or dialplan.
type LocalPBX struct{ Root string }

func (p LocalPBX) PlaceTest(ctx context.Context, lang string) (string, error) {
	if !filepath.IsAbs(p.Root) {
		return "", errors.New("invalid spool root")
	}
	if lang == "hinglish" {
		lang = "hi"
	}
	if lang != "hi" && lang != "en" && lang != "ta" {
		return "", errors.New("unsupported voice")
	}
	f, err := os.CreateTemp(p.Root, "relay-*.call")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString("Channel: PJSIP/200@receiver\nCallerID: Relay <100>\nMaxRetries: 0\nWaitTime: 10\nApplication: Playback\nData: /clips/" + lang + "\n")
	closeErr := f.Close()
	if err != nil || closeErr != nil || ctx.Err() != nil {
		return "", errors.New("voice request aborted")
	}
	name := filepath.Base(f.Name())
	if err = os.Rename(f.Name(), filepath.Join(p.Root, "outgoing", name)); err != nil {
		return "", errors.New("voice spool unavailable")
	}
	return name, nil
}
