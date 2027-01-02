package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFa6NSISHooks(t *testing.T) {
	for _, takeover := range []bool{true, false} {
		s := fa6NSIS(takeover, "com.midou.suzuka")
		want := map[string]int{
			"!macro customUnInstall":              1,
			"!macro customInit":                   0,
			"!macro customInstall":                1,
			"!macro fa6OpenWithInstall":           1,
			"!macro fa6OpenWithUnInstall":         1,
			"  !insertmacro fa6OpenWithInstall":   1,
			"  !insertmacro fa6OpenWithUnInstall": 1,
		}
		if takeover {
			want["!macro customInit"] = 1
			want["!macro z1Init"], want["!macro z1Install"] = 1, 1
			want["!macro fa6MachineInit"], want["!macro fa6MachineInstall"] = 1, 1
			want["!insertmacro z1Init"], want["!insertmacro fa6MachineInit"] = 1, 1
		}
		for m, n := range want {
			if got := strings.Count(s, m+"\n"); got != n {
				t.Errorf("takeover=%v: %q %d times, want %d", takeover, m, got, n)
			}
		}
		for _, line := range []string{
			`WriteRegStr HKCU "Software\Classes\Directory\shell\OpenWithSuzuka" "" "Open with Suzuka"`,
			`WriteRegStr HKCU "Software\Classes\Directory\shell\OpenWithSuzuka" "Icon" '"$INSTDIR\Suzuka.exe",0'`,
			`WriteRegStr HKCU "Software\Classes\Directory\shell\OpenWithSuzuka\command" "" '"$INSTDIR\Suzuka.exe" "%1"'`,
			`WriteRegStr HKCU "Software\Classes\Directory\Background\shell\OpenWithSuzuka" "" "Open with Suzuka"`,
			`WriteRegStr HKCU "Software\Classes\Directory\Background\shell\OpenWithSuzuka" "Icon" '"$INSTDIR\Suzuka.exe",0'`,
			`WriteRegStr HKCU "Software\Classes\Directory\Background\shell\OpenWithSuzuka\command" "" '"$INSTDIR\Suzuka.exe" "%V"'`,
			`WriteRegStr HKCU "Software\Classes\*\shell\OpenWithSuzuka" "" "Open with Suzuka"`,
			`WriteRegStr HKCU "Software\Classes\*\shell\OpenWithSuzuka" "Icon" '"$INSTDIR\Suzuka.exe",0'`,
			`WriteRegStr HKCU "Software\Classes\*\shell\OpenWithSuzuka\command" "" '"$INSTDIR\Suzuka.exe" "%1"'`,
			`WriteRegStr HKCU "Software\Classes\Applications\Suzuka.exe\shell\open\command" "" '"$INSTDIR\Suzuka.exe" "%1"'`,
			`LangString SUZUKA_WELCOME_TITLE ${LANG_ENGLISH}`,
			`LangString SUZUKA_WELCOME_TITLE ${LANG_SIMPCHINESE}`,
			`DeleteRegKey HKCU "Software\Classes\Directory\shell\OpenWithSuzuka"`,
			`DeleteRegKey HKCU "Software\Classes\Directory\Background\shell\OpenWithSuzuka"`,
			`DeleteRegKey HKCU "Software\Classes\*\shell\OpenWithSuzuka"`,
			`DeleteRegKey HKCU "Software\Classes\Applications\Suzuka.exe"`,
			`DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "com.midou.suzuka"`,
			`DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run" "com.midou.suzuka"`,
		} {
			if !strings.Contains(s, line) {
				t.Errorf("takeover=%v: no %s", takeover, line)
			}
		}
		if takeover {
			// Explorer context menu keys are written before z1Install may relaunch Alma.
			if strings.Index(s, "!insertmacro fa6OpenWithInstall") > strings.Index(s, "!insertmacro z1Install") {
				t.Error("fa6OpenWithInstall must run before z1Install")
			}
		}
	}
	// Electron's shortcuts keep their AppUserModelID: z1 no longer makes
	// them again.
	if strings.Contains(z1NSIS, `CreateShortCut "$DESKTOP\Suzuka.lnk"`) {
		t.Error("z1Install recreates the desktop shortcut")
	}
	s := fa6NSIS(true, "com.midou.suzuka")
	for _, want := range []string{
		`ExecShellWait "runas" "$EXEPATH" "/S --fa6-machine-cleanup"`,
		`ExecWait '"$R9\Uninstall Alma.exe" /S /allusers _?=$R9'`,
		`DeleteRegKey HKLM "Software\Microsoft\Windows\CurrentVersion\Uninstall\` + z1ElectronGUID + `"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("no %s", want)
		}
	}
	if strings.Contains(s, "{{") {
		t.Error("an unreplaced placeholder")
	}
	const g = "0123abcd-0000-5000-8000-0123456789ab"
	t.Setenv("ALMA_E2E_FA6_MACHINE_ID", g+";AlmaFa6")
	s = fa6NSIS(true, "com.midou.suzuka")
	for _, want := range []string{
		`ExecWait '"$R9\Uninstall AlmaFa6.exe" /S /allusers _?=$R9'`,
		`DeleteRegKey HKLM "Software\` + g + `"`,
		`ReadRegStr $R8 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\` + z1ElectronGUID + `"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("e2e id: no %s", want)
		}
	}
	if strings.Contains(s, `HKLM "Software\`+z1ElectronGUID) {
		t.Error("e2e id: Alma's own per-machine keys are still touched")
	}
	for _, bad := range []string{g + ";Alma Fa6", "nope;AlmaFa6", g + `;a"b`} {
		t.Setenv("ALMA_E2E_FA6_MACHINE_ID", bad)
		if gg, n := fa6MachineID(); gg != z1ElectronGUID || n != "Alma" {
			t.Errorf("%q accepted: %s %s", bad, gg, n)
		}
	}
	if got := fa6NSISString(`a"b$c`); got != `"a$\"b$$c"` {
		t.Errorf("fa6NSISString = %s", got)
	}
}

func TestFa6Include(t *testing.T) {
	p := &packer{proj: t.TempDir(), goos: "windows"}
	p.z1.takeover = true
	cfg := map[string]any{"identifier": "com.midou.suzuka"}
	if err := p.z1Config(cfg); err != nil {
		t.Fatal(err)
	}
	win := cfg["windows"].(map[string]any)
	if win["uninstallKey"] != z1ElectronGUID {
		t.Errorf("uninstallKey = %v", win["uninstallKey"])
	}
	nsh, _ := win["installerInclude"].(string)
	if b, err := os.ReadFile(nsh); err != nil || !strings.Contains(string(b), "!macro customUnInstall") {
		t.Fatalf("include %s: %v", nsh, err)
	}
	if welcomePage, _ := win["installerWelcomePage"].(bool); !welcomePage {
		t.Errorf("installerWelcomePage = %v, want true", win["installerWelcomePage"])
	}
	if headerRight, _ := win["installerHeaderRight"].(bool); !headerRight {
		t.Errorf("installerHeaderRight = %v, want true", win["installerHeaderRight"])
	}
	if hdrInc, _ := win["installerHeaderInclude"].(string); hdrInc == "" {
		t.Fatal("missing installerHeaderInclude")
	} else if b, err := os.ReadFile(hdrInc); err != nil || !strings.Contains(string(b), "MUI_WELCOMEPAGE_TITLE") {
		t.Fatalf("header include %s: %v", hdrInc, err)
	}
	checkBMP24 := func(field string, wantW, wantH uint32) {
		t.Helper()
		p, _ := win[field].(string)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("%s (%s): %v", field, p, err)
		}
		if len(b) < 54 || b[0] != 'B' || b[1] != 'M' {
			t.Fatalf("%s is not a valid BMP header", field)
		}
		gotW := binary.LittleEndian.Uint32(b[18:22])
		gotH := binary.LittleEndian.Uint32(b[22:26])
		bpp := binary.LittleEndian.Uint16(b[28:30])
		comp := binary.LittleEndian.Uint32(b[30:34])
		if gotW != wantW || gotH != wantH || bpp != 24 || comp != 0 {
			t.Errorf("%s = %dx%d %dbpp comp=%d, want %dx%d 24bpp comp=0", field, gotW, gotH, bpp, comp, wantW, wantH)
		}
	}
	checkBMP24("installerWelcomeBitmap", 328, 628)
	checkBMP24("installerHeaderBitmap", 300, 114)
	// Without takeover the uninstaller still removes the Run value.
	p.z1.takeover = false
	cfg = map[string]any{"identifier": "com.midou.suzuka"}
	if err := p.z1Config(cfg); err != nil {
		t.Fatal(err)
	}
	win = cfg["windows"].(map[string]any)
	if _, ok := win["uninstallKey"]; ok {
		t.Error("uninstallKey without takeover")
	}
	if win["installerInclude"] == nil {
		t.Error("no installerInclude without takeover")
	}
}

func TestFa6SignServer(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "alma server.exe")
	log := filepath.Join(dir, "signed.log")
	os.WriteFile(file, []byte("MZ"), 0o755)
	p := &packer{goos: "windows"}
	t.Setenv("ALMA_WIN_SIGN_COMMAND", "echo %1 > "+x4Quote(log))
	if err := p.fa6SignServer(file); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(log)
	if err != nil || !strings.Contains(string(b), "alma server.exe") {
		t.Fatalf("sign command not run on the file: %q %v", b, err)
	}
	// Unsigned builds and other targets sign nothing.
	t.Setenv("ALMA_WIN_SIGN_COMMAND", "")
	os.Remove(log)
	if err := p.fa6SignServer(file); err != nil {
		t.Fatal(err)
	}
	p.goos = "linux"
	t.Setenv("ALMA_WIN_SIGN_COMMAND", "echo %1 > "+x4Quote(log))
	if err := p.fa6SignServer(file); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(log); err == nil {
		t.Error("signed for linux")
	}
	// A failing command fails the build.
	p.goos = "windows"
	t.Setenv("ALMA_WIN_SIGN_COMMAND", "exit 3")
	if err := p.fa6SignServer(file); err == nil {
		t.Error("failing sign command passed")
	}
}
