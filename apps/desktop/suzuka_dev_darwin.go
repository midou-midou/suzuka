//go:build suzuka_dev

package main

import (
	"log"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Only the local development bundle uses the checkout's server. Keep the
// login HOME for Security.framework, and give the server its own HOME.
func init() {
	exe, err := os.Executable()
	if err != nil {
		log.Fatal(err)
	}
	dir := filepath.Clean(filepath.Join(filepath.Dir(exe), "../../.."))
	repo := filepath.Clean(filepath.Join(dir, "../../.."))
	if err := os.Chdir(repo); err != nil {
		log.Fatal(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	profile := filepath.Join(home, "Library/Application Support/SuzukaDev")
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "ALMA_") {
			key, _, _ := strings.Cut(entry, "=")
			os.Unsetenv(key)
		}
	}
	if conn, err := net.DialTimeout("tcp", "127.0.0.1:23629", time.Second); err == nil {
		conn.Close()
		log.Fatal("Suzuka port 23629 is in use")
	}
	node, err := filepath.EvalSymlinks(filepath.Join(dir, "node"))
	if err != nil {
		log.Fatal(err)
	}
	for key, value := range map[string]string{
		"SUZUKA_DEV_LOGS":         "1",
		"SUZUKA_DATA_DIR":         filepath.Join(profile, "data"),
		"SUZUKA_NATIVE_PREFS":     filepath.Join(profile, "Library/Application Support/suzuka-native/ui-prefs.json"),
		"ALMA_NO_ELECTRON_IMPORT": "1", "SUZUKA_PORT": "23629", "ALMA_GO_ROUTES": "all",
		"SUZUKA_NATIVE_IDENTIFIER": "dev.midou.suzuka", "ALMA_FA6_NO_CLI": "1",
		"ALMA_SERVER_CMD": filepath.Join(dir, "alma-server"),
		"ALMA_NODE_BIN":   node, "ALMA_NODE_SERVER": filepath.Join(repo, "bin/server.mjs"),
		"ALMA_SERVER_HOME": profile,
		"PATH":             filepath.Dir(node) + ":/opt/homebrew/bin:/usr/local/bin:" + os.Getenv("PATH"),
	} {
		if err := os.Setenv(key, value); err != nil {
			log.Fatal(err)
		}
	}
}
