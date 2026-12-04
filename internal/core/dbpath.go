package core

import (
	"os"
	"path/filepath"
)

// DBPath is %AppData%\jipwatch\jipwatch.db on Windows: per user, and
// outside any repository so nothing in it can be committed by mistake.
// The desktop app and the bot open the same file.
func DBPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir = filepath.Join(dir, "jipwatch")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, "jipwatch.db"), nil
}
