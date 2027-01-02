//go:build !suzuka_dev

package main

import (
	"log"
	"os"
	"path/filepath"
	"strings"
)

func init() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	// LaunchServices may inherit the calling Alma instance’s environment.
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "ALMA_") {
			os.Unsetenv(key)
		}
	}
	for key, value := range map[string]string{
		"SUZUKA_NATIVE_PREFS": filepath.Join(home,
			"Library/Application Support/SuzukaData/ui-prefs.json"),
		"SUZUKA_PORT": "23015",
		"SUZUKA_DATA_DIR": filepath.Join(home,
			"Library/Application Support/SuzukaData"),
		"SUZUKA_NATIVE_IDENTIFIER": "com.midou.suzuka",
		"ALMA_NO_ELECTRON_IMPORT":  "1",
		"ALMA_FA6_NO_CLI":          "1",
		"UV_THREADPOOL_SIZE":       "32",
	} {
		if err := os.Setenv(key, value); err != nil {
			log.Fatal(err)
		}
	}
}
