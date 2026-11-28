package configs

import (
	catalogfs "github.com/eusener/kanivet-cli/catalog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/eusener/kanivet-cli/internal/plan"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/state"
)

func setup(t *testing.T) (*Applier, string) {
	t.Helper()
	home := t.TempDir()
	st, _ := state.Load(filepath.Join(home, "state.json"))
	files := fstest.MapFS{"configs/bat/config": {Data: []byte("--theme={{.OS}}\n")}}
	v := VarsFor(platform.Platform{OS: platform.Linux, Arch: "amd64", Home: home}, map[string]string{})
	return &Applier{St: st, BackupDir: filepath.Join(home, "backups", "run1"), Vars: v, Files: files}, home
}

var batFC = plan.FileChange{Target: "{{.XDG_CONFIG}}/bat/config", Template: "configs/bat/config", ItemID: "bat"}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRenderVars(t *testing.T) {
	v := Vars{HOME: "/h", XDG_CONFIG: "/h/.config"}
	out, err := Render(fstest.MapFS{"t": {Data: []byte("{{.HOME}}/x")}}, "t", v)
	if err != nil || string(out) != "/h/x" {
		t.Fatalf("%q %v", out, err)
	}
	if VarsFor(platform.Platform{Home: "/h"}, map[string]string{"XDG_CONFIG_HOME": "/xdg"}).XDG_CONFIG != "/xdg" {
		t.Fatal("XDG_CONFIG_HOME must win")
	}
}

func TestApplyBacksUpExisting(t *testing.T) {
	a, home := setup(t)
	target := filepath.Join(home, ".config", "bat", "config")
	_ = os.MkdirAll(filepath.Dir(target), 0o755)
	_ = os.WriteFile(target, []byte("old\n"), 0o600)
	c, err := a.Apply(batFC, false)
	if err != nil || c == nil || !c.Preexisting || c.Target != target || !strings.Contains(c.Diff, "old") {
		t.Fatalf("arquivo pré-existente deve virar conflito: %+v %v", c, err)
	}
	if read(t, target) != "old\n" {
		t.Fatal("arquivo pré-existente não pode ser tocado sem confirmação")
	}
	if _, ok := a.St.Configs[target]; ok {
		t.Fatal("conflito não pode registrar a config")
	}
	if c, err := a.Apply(batFC, true); err != nil || c != nil {
		t.Fatalf("force: %v %v", c, err)
	}
	if read(t, target) != "--theme=linux\n" {
		t.Fatalf("content %q", read(t, target))
	}
	rec := a.St.Configs[target]
	if rec.Backup == "" || read(t, rec.Backup) != "old\n" || !strings.HasPrefix(rec.Backup, a.BackupDir) {
		t.Fatalf("backup %+v", rec)
	}
	if fi, _ := os.Stat(target); fi.Mode().Perm() != 0o600 {
		t.Fatalf("perm %v", fi.Mode().Perm())
	}
}

func TestApplyNewFileNoBackup(t *testing.T) {
	a, home := setup(t)
	if _, err := a.Apply(batFC, false); err != nil {
		t.Fatal(err)
	}
	if rec := a.St.Configs[filepath.Join(home, ".config", "bat", "config")]; rec.Backup != "" || rec.SHA256 == "" || rec.Item != "bat" {
		t.Fatalf("%+v", rec)
	}
}

func TestApplyPreexistingSameContentNoConflict(t *testing.T) {
	a, home := setup(t)
	target := filepath.Join(home, ".config", "bat", "config")
	_ = os.MkdirAll(filepath.Dir(target), 0o755)
	_ = os.WriteFile(target, []byte("--theme=linux\n"), 0o644)
	if c, err := a.Apply(batFC, false); err != nil || c != nil {
		t.Fatalf("%+v %v", c, err)
	}
	if rec, ok := a.St.Configs[target]; !ok || rec.Backup != "" {
		t.Fatalf("mesmo conteúdo deve ser registrado sem backup: %+v", rec)
	}
}

func TestApplyConflictWhenUserEdited(t *testing.T) {
	a, home := setup(t)
	target := filepath.Join(home, ".config", "bat", "config")
	_, _ = a.Apply(batFC, false)
	_ = os.WriteFile(target, []byte("mine\n"), 0o644)
	c, err := a.Apply(batFC, false)
	if err != nil || c == nil || c.Target != target || !strings.Contains(c.Diff, "mine") {
		t.Fatalf("%+v %v", c, err)
	}
	if read(t, target) != "mine\n" {
		t.Fatal("file must stay untouched on conflict")
	}
	if c, err := a.Apply(batFC, true); err != nil || c != nil || read(t, target) != "--theme=linux\n" {
		t.Fatalf("force: %+v %v", c, err)
	}
}

func TestRemoveRestoresBackup(t *testing.T) {
	a, home := setup(t)
	target := filepath.Join(home, ".config", "bat", "config")
	_ = os.MkdirAll(filepath.Dir(target), 0o755)
	_ = os.WriteFile(target, []byte("old\n"), 0o644)
	_, _ = a.Apply(batFC, true)
	if err := a.Remove(batFC.Target); err != nil {
		t.Fatal(err)
	}
	if read(t, target) != "old\n" {
		t.Fatalf("restored %q", read(t, target))
	}
	if _, ok := a.St.Configs[target]; ok {
		t.Fatal("record must be gone")
	}
}

func TestRemoveDeletesWhenNoBackup(t *testing.T) {
	a, home := setup(t)
	target := filepath.Join(home, ".config", "bat", "config")
	_, _ = a.Apply(batFC, false)
	if err := a.Remove(batFC.Target); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatalf("file must be deleted: %v", err)
	}
}

func TestEnsureRcBlockIdempotent(t *testing.T) {
	rc := filepath.Join(t.TempDir(), ".zshrc")
	_ = os.WriteFile(rc, []byte("export A=1\n"), 0o644)
	if ch, err := EnsureRcBlock(rc, "zsh"); !ch || err != nil {
		t.Fatalf("%v %v", ch, err)
	}
	if ch, _ := EnsureRcBlock(rc, "zsh"); ch {
		t.Fatal("second call must not change")
	}
	got := read(t, rc)
	if strings.Count(got, RcMarkerStart) != 1 || !strings.HasPrefix(got, "export A=1\n") ||
		!strings.Contains(got, `[ -f "$HOME/.config/kanivet-cli/shell/init.zsh" ] && . "$HOME/.config/kanivet-cli/shell/init.zsh"`) {
		t.Fatalf("rc:\n%s", got)
	}
}

func TestRcSymlinkPreserved(t *testing.T) {
	home := t.TempDir()
	real := filepath.Join(home, "dotfiles", "zshrc")
	_ = os.MkdirAll(filepath.Dir(real), 0o755)
	_ = os.WriteFile(real, []byte("# mine\n"), 0o644)
	rc := filepath.Join(home, ".zshrc")
	_ = os.Symlink(real, rc)
	if _, err := EnsureRcBlock(rc, "zsh"); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(rc); fi.Mode()&os.ModeSymlink == 0 {
		t.Fatal("rc must still be a symlink")
	}
	if !strings.Contains(read(t, real), RcMarkerStart) {
		t.Fatal("real file must receive the block")
	}

	a, h := setup(t)
	cfgReal := filepath.Join(h, "dotfiles", "bat")
	target := filepath.Join(h, ".config", "bat", "config")
	_ = os.MkdirAll(filepath.Dir(cfgReal), 0o755)
	_ = os.MkdirAll(filepath.Dir(target), 0o755)
	_ = os.WriteFile(cfgReal, []byte("x\n"), 0o644)
	_ = os.Symlink(cfgReal, target)
	if _, err := a.Apply(batFC, true); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Lstat(target); fi.Mode()&os.ModeSymlink == 0 || read(t, cfgReal) != "--theme=linux\n" {
		t.Fatal("config symlink must be preserved and its target written")
	}
}

func TestRestoreRun(t *testing.T) {
	a, home := setup(t)
	target := filepath.Join(home, ".config", "bat", "config")
	_ = os.MkdirAll(filepath.Dir(target), 0o755)
	_ = os.WriteFile(target, []byte("old\n"), 0o644)
	_, _ = a.Apply(batFC, true)
	got, err := RestoreRun(a.BackupDir)
	if err != nil || len(got) != 1 || got[0] != target || read(t, target) != "old\n" {
		t.Fatalf("%v %v %q", got, err, read(t, target))
	}
}

func TestBackupAndRestoreKeepPermissions(t *testing.T) {
	a, home := setup(t)
	target := filepath.Join(home, ".config", "bat", "config")
	_ = os.MkdirAll(filepath.Dir(target), 0o755)
	_ = os.WriteFile(target, []byte("secret\n"), 0o600)
	_, _ = a.Apply(batFC, true)
	rec := a.St.Configs[target]
	if fi, _ := os.Stat(rec.Backup); fi.Mode().Perm() != 0o600 {
		t.Fatalf("backup perm %v, want 0600", fi.Mode().Perm())
	}
	if fi, _ := os.Stat(a.BackupDir); fi.Mode().Perm() != 0o700 {
		t.Fatalf("backup dir perm %v, want 0700", fi.Mode().Perm())
	}
	_ = os.Chmod(target, 0o644)
	if err := a.Remove(batFC.Target); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(target); fi.Mode().Perm() != 0o600 {
		t.Fatalf("restored perm %v, want 0600", fi.Mode().Perm())
	}
	_ = os.Chmod(target, 0o644)
	if _, err := RestoreRun(a.BackupDir); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(target); fi.Mode().Perm() != 0o600 {
		t.Fatalf("RestoreRun perm %v, want 0600", fi.Mode().Perm())
	}
}

func TestApplyDirMovesToBackup(t *testing.T) {
	a, home := setup(t)
	nvim := filepath.Join(home, ".config", "nvim")
	_ = os.MkdirAll(filepath.Join(nvim, "lua"), 0o755)
	_ = os.WriteFile(filepath.Join(nvim, "init.lua"), []byte("-- mine\n"), 0o644)
	if err := a.ApplyDir(plan.FileChange{Target: "~/.config/nvim", Dir: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(nvim); !os.IsNotExist(err) {
		t.Fatalf("dir must be moved away: %v", err)
	}
	if read(t, filepath.Join(a.BackupDir, strings.TrimPrefix(nvim, "/"), "init.lua")) != "-- mine\n" {
		t.Fatal("backup must keep the old dir")
	}
	if err := a.ApplyDir(plan.FileChange{Target: "~/.config/nvim", Dir: true}); err != nil {
		t.Fatalf("missing dir must be a no-op: %v", err)
	}
}

func TestRenderExtras(t *testing.T) {
	out, err := Render(fstest.MapFS{"t": {Data: []byte(`{{range .Extras}}[{{.}}]{{end}}`)}}, "t", Vars{Extras: []string{"lang.php", "lang.json"}})
	if err != nil || string(out) != "[lang.php][lang.json]" {
		t.Fatalf("%q %v", out, err)
	}
}

// I9b/c: restore devolve um diretório movido inteiro (inclusive symlink), sem mesclar.
func TestRestoreRunRestoresMovedDirWhole(t *testing.T) {
	a, home := setup(t)
	real := filepath.Join(home, "dotfiles", "nvim")
	_ = os.MkdirAll(real, 0o755)
	_ = os.WriteFile(filepath.Join(real, "init.lua"), []byte("-- stow\n"), 0o644)
	nvim := filepath.Join(home, ".config", "nvim")
	_ = os.MkdirAll(filepath.Dir(nvim), 0o755)
	_ = os.Symlink(real, nvim)
	if err := a.ApplyDir(plan.FileChange{Target: "~/.config/nvim", Dir: true}); err != nil {
		t.Fatal(err)
	}
	_ = os.MkdirAll(nvim, 0o755)
	_ = os.WriteFile(filepath.Join(nvim, "new.lua"), []byte("x"), 0o644)
	if _, err := RestoreRun(a.BackupDir); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Lstat(nvim)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink must be restored as-is: %v %v", fi, err)
	}
	if _, err := os.Stat(filepath.Join(real, "new.lua")); err == nil {
		t.Fatal("restore must not merge into the original")
	}
}

func TestVarsOmarchyKittyTheme(t *testing.T) {
	home := t.TempDir()
	if v := VarsFor(platform.Platform{Home: home}, map[string]string{}); v.OmarchyKittyTheme != "" {
		t.Fatalf("no Omarchy theme must be empty, got %q", v.OmarchyKittyTheme)
	}
	theme := filepath.Join(home, ".local", "state", "omarchy", "current", "theme", "kitty.conf")
	if err := os.MkdirAll(filepath.Dir(theme), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(theme, []byte("background #000000\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v := VarsFor(platform.Platform{Home: home}, map[string]string{}); v.OmarchyKittyTheme != theme {
		t.Fatalf("got %q, want %q", v.OmarchyKittyTheme, theme)
	}
	state := t.TempDir()
	if v := VarsFor(platform.Platform{Home: home}, map[string]string{"XDG_STATE_HOME": state}); v.OmarchyKittyTheme != "" {
		t.Fatal("XDG_STATE_HOME must win")
	}
}

// No Omarchy, as configs do kitty incluem o tema atual em vez de fixar cores próprias.
func TestKittyTemplatesFollowOmarchyTheme(t *testing.T) {
	const theme = "/s/omarchy/current/theme/kitty.conf"
	for _, f := range []string{"configs/kitty/kitty.conf", "configs/kitty/theme.auto.conf"} {
		with, err := Render(catalogfs.FS, f, Vars{OmarchyKittyTheme: theme})
		if err != nil {
			t.Fatal(err)
		}
		without, err := Render(catalogfs.FS, f, Vars{})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(with), "include "+theme+"\n") {
			t.Errorf("%s: missing Omarchy include:\n%s", f, with)
		}
		if strings.Contains(string(without), "include") {
			t.Errorf("%s: include without Omarchy:\n%s", f, without)
		}
	}
	auto, _ := Render(catalogfs.FS, "configs/kitty/theme.auto.conf", Vars{OmarchyKittyTheme: theme})
	if strings.Contains(string(auto), "background") {
		t.Error("theme.auto.conf must not pin colors on Omarchy")
	}
}
