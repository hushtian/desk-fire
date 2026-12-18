package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func errf(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}

func logPath() string {
	return filepath.Join(os.TempDir(), "desk-fire.log")
}

func resetLog() {
	os.WriteFile(logPath(), nil, 0644)
}

func logf(format string, args ...any) {
	f, err := os.OpenFile(logPath(), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	fmt.Fprintf(f, format+"\n", args...)
	f.Close()
}
