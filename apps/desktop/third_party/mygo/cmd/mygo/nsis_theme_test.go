package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallerScriptThemeConfig(t *testing.T) {
	dir := t.TempDir()
	welcomeBMP := filepath.Join(dir, "welcome.bmp")
	headerBMP := filepath.Join(dir, "header.bmp")
	headerNSH := filepath.Join(dir, "header.nsh")
	hookNSH := filepath.Join(dir, "hooks.nsh")
	for _, f := range []string{welcomeBMP, headerBMP} {
		if err := os.WriteFile(f, []byte("BM"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(headerNSH, []byte("!define MUI_WELCOMEPAGE_TITLE \"$(SUZUKA_WELCOME_TITLE)\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(hookNSH, []byte("LangString SUZUKA_WELCOME_TITLE ${LANG_ENGLISH} \"Welcome\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &Config{
		root:       dir,
		Name:       "Suzuka",
		Slug:       "suzuka",
		Identifier: "com.midou.suzuka",
		Version:    "0.4.3085",
		Windows: Windows{
			InstallerWelcomePage:     true,
			InstallerWelcomeBitmap:   welcomeBMP,
			InstallerHeaderBitmap:    headerBMP,
			InstallerHeaderRight:     true,
			InstallerBackgroundColor: "FFFFFF",
			InstallerHeaderInclude:   headerNSH,
			InstallerInclude:         hookNSH,
			InstallerLanguages:       []string{"en", "zh-Hans"},
		},
	}

	files := "  File \"C:\\stage\\Suzuka.exe\"\n"
	script, err := installerScript(c, `C:\stage\suzuka-setup-0.4.3085-amd64.exe`, "Suzuka.exe", files, "", "")
	if err != nil {
		t.Fatalf("installerScript: %v", err)
	}

	for _, want := range []string{
		"!define MUI_HEADERIMAGE\n",
		"!define MUI_HEADERIMAGE_RIGHT\n",
		"!define MUI_HEADERIMAGE_BITMAP " + nsisString(headerBMP) + "\n",
		"!define MUI_HEADERIMAGE_BITMAP_STRETCH AspectFitHeight\n",
		"!define MUI_HEADERIMAGE_UNBITMAP " + nsisString(headerBMP) + "\n",
		"!define MUI_WELCOMEFINISHPAGE_BITMAP " + nsisString(welcomeBMP) + "\n",
		"!define MUI_WELCOMEFINISHPAGE_BITMAP_STRETCH AspectFitHeight\n",
		"!define MUI_UNWELCOMEFINISHPAGE_BITMAP " + nsisString(welcomeBMP) + "\n",
		"!define MUI_BGCOLOR FFFFFF\n",
		"!include " + nsisString(headerNSH) + "\n",
		"!insertmacro MUI_PAGE_WELCOME\n",
		"!insertmacro MUI_LANGUAGE \"English\"\n",
		"!insertmacro MUI_LANGUAGE \"SimpChinese\"\n",
		"LangString MYGO_DESKTOP_SHORTCUT ${LANG_ENGLISH}",
		"LangString MYGO_DESKTOP_SHORTCUT ${LANG_SIMPCHINESE}",
	} {
		if !strings.Contains(script, want) {
			t.Errorf("script missing %q", want)
		}
	}

	// Header defines must appear before MUI2.nsh; welcome page before directory page;
	// hook include (with LangString definitions) after MUI_LANGUAGE macros.
	idxHeader := strings.Index(script, "!define MUI_HEADERIMAGE\n")
	idxMUI2 := strings.Index(script, "!include \"MUI2.nsh\"\n")
	idxWelcome := strings.Index(script, "!insertmacro MUI_PAGE_WELCOME\n")
	idxDir := strings.Index(script, "!insertmacro MUI_PAGE_DIRECTORY\n")
	idxLang := strings.Index(script, "!insertmacro MUI_LANGUAGE \"SimpChinese\"\n")
	idxHook := strings.Index(script, "!include "+nsisString(hookNSH)+"\n")
	if !(idxHeader < idxMUI2 && idxMUI2 < idxWelcome && idxWelcome < idxDir && idxDir < idxLang && idxLang < idxHook) {
		t.Fatalf("unexpected NSIS section order: header=%d mui2=%d welcome=%d dir=%d lang=%d hook=%d",
			idxHeader, idxMUI2, idxWelcome, idxDir, idxLang, idxHook)
	}
}
