// Package configs aplica as configs opinativas com backup, controle por hash e o bloco no rc do shell.
package configs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/template"
	"time"

	"github.com/eusener/kanivet-cli/internal/plan"
	"github.com/eusener/kanivet-cli/internal/platform"
	"github.com/eusener/kanivet-cli/internal/state"
)

const (
	RcMarkerStart = "# >>> kanivet-cli >>>"
	RcMarkerEnd   = "# <<< kanivet-cli <<<"
)

type Vars struct {
	HOME, XDG_CONFIG, XDG_DATA, OS, Arch string
	Extras                               []string // extras do perfil (ex.: LazyVim)
	// OmarchyKittyTheme é o kitty.conf do tema atual do Omarchy, quando existe (senão "").
	OmarchyKittyTheme string
}

// omarchyKittyTheme devolve o arquivo de cores do kitty que o Omarchy troca a cada tema.
func omarchyKittyTheme(home string, env map[string]string) string {
	stateDir := env["XDG_STATE_HOME"]
	if stateDir == "" {
		stateDir = filepath.Join(home, ".local", "state")
	}
	p := filepath.Join(stateDir, "omarchy", "current", "theme", "kitty.conf")
	if _, err := os.Stat(p); err != nil {
		return ""
	}
	return p
}

func VarsFor(p platform.Platform, env map[string]string) Vars {
	v := Vars{HOME: p.Home, XDG_CONFIG: env["XDG_CONFIG_HOME"], XDG_DATA: env["XDG_DATA_HOME"], OS: string(p.OS), Arch: p.Arch}
	if v.XDG_CONFIG == "" {
		v.XDG_CONFIG = filepath.Join(p.Home, ".config")
	}
	if v.XDG_DATA == "" {
		v.XDG_DATA = filepath.Join(p.Home, ".local", "share")
	}
	v.OmarchyKittyTheme = omarchyKittyTheme(p.Home, env)
	return v
}

func Render(fsys fs.FS, tmpl string, v Vars) ([]byte, error) {
	src, err := fs.ReadFile(fsys, tmpl)
	if err != nil {
		return nil, err
	}
	return renderString(tmpl, string(src), v)
}

func renderString(name, src string, v Vars) ([]byte, error) {
	t, err := template.New(name).Option("missingkey=error").Parse(src)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type Applier struct {
	St        *state.State
	BackupDir string // backups/<run>
	Vars      Vars
	Files     fs.FS
}

// Conflict é uma config que não foi gravada para não perder o conteúdo atual.
// Preexisting indica que o arquivo já existia antes do kanivet-cli aplicá-la;
// do contrário, o usuário editou o arquivo depois da última aplicação.
type Conflict struct {
	Target      string
	Diff        string
	Preexisting bool
}

// ExpandTarget resolve variáveis e "~" num caminho de destino.
func (a *Applier) ExpandTarget(target string) (string, error) {
	out, err := renderString("target", target, a.Vars)
	if err != nil {
		return "", err
	}
	s := string(out)
	if s == "~" || strings.HasPrefix(s, "~/") {
		s = a.Vars.HOME + s[1:]
	}
	return filepath.Clean(s), nil
}

// realPath segue symlinks para escrever no arquivo real sem trocar o link.
func realPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// backup copia o arquivo atual para backups/<run>, com as mesmas permissões e
// diretórios 0700 (o backup pode conter segredos).
func (a *Applier) backup(target string) (string, error) {
	real := realPath(target)
	data, err := os.ReadFile(real)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	dest := filepath.Join(a.BackupDir, strings.TrimPrefix(target, "/"))
	if _, err := os.Stat(dest); err == nil {
		return dest, nil // já tem backup neste run
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return "", err
	}
	return dest, state.WriteFileAtomic(dest, data, permOf(real, 0o600))
}

// permOf devolve as permissões de path, ou fallback se ele não existir.
func permOf(path string, fallback fs.FileMode) fs.FileMode {
	if fi, err := os.Stat(path); err == nil {
		return fi.Mode().Perm()
	}
	return fallback
}

// restoreFile grava o conteúdo do backup em target com as permissões do backup.
func restoreFile(backup, target string) error {
	data, err := os.ReadFile(backup)
	if err != nil {
		return err
	}
	return state.WriteFileAtomic(target, data, permOf(backup, 0o600))
}

func (a *Applier) Apply(fc plan.FileChange, force bool) (*Conflict, error) {
	target, err := a.ExpandTarget(fc.Target)
	if err != nil {
		return nil, err
	}
	content, err := Render(a.Files, fc.Template, a.Vars)
	if err != nil {
		return nil, err
	}
	real := realPath(target)
	current, readErr := os.ReadFile(real)
	exists := readErr == nil
	prev, applied := a.St.Configs[target]
	if exists && sha(current) == sha(content) {
		a.record(fc.ItemID, target, prev.Backup, content)
		return nil, nil
	}
	// sem --force-configs, só sobrescreve o que o próprio kanivet-cli gravou e ninguém mexeu
	if exists && !force && (!applied || sha(current) != prev.SHA256) {
		return &Conflict{Target: target, Diff: Diff(string(current), string(content)), Preexisting: !applied}, nil
	}
	backup, err := a.backup(target)
	if err != nil {
		return nil, err
	}
	if applied {
		backup = prev.Backup // guarda sempre o original de antes do kanivet-cli
	}
	if err := state.WriteFileAtomic(real, content, permOf(real, 0o644)); err != nil {
		return nil, err
	}
	a.record(fc.ItemID, target, backup, content)
	return nil, nil
}

func (a *Applier) record(item, target, backup string, content []byte) {
	a.St.Configs[target] = state.AppliedConfig{Item: item, Target: target, Backup: backup, SHA256: sha(content), At: time.Now().UTC()}
}

// movedDirsFile lista, dentro de backups/<run>, os diretórios movidos inteiros.
const movedDirsFile = ".moved-dirs"

// createdFilesFile lista, dentro de backups/<run>, os arquivos que o run criou: o restore os apaga.
const createdFilesFile = ".created-files"

// BackupOrMarkCreated guarda target no backup do run ou, se ele ainda não existe, anota que o
// run vai criá-lo (ex.: o mise.toml que o `kanivet-cli project --pin` grava no projeto).
func (a *Applier) BackupOrMarkCreated(target string) error {
	real := realPath(target)
	if _, err := os.Lstat(real); err == nil {
		_, err := a.backup(target)
		return err
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	list := filepath.Join(a.BackupDir, createdFilesFile)
	if data, err := os.ReadFile(list); err == nil && slices.Contains(strings.Fields(string(data)), target) {
		return nil
	}
	if err := os.MkdirAll(a.BackupDir, 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(list, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, target)
	return err
}

// moveToBackup move target (diretório ou symlink) para backups/<run> e o registra no manifesto.
func (a *Applier) moveToBackup(target string) (string, error) {
	if _, err := os.Lstat(target); errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	dest := filepath.Join(a.BackupDir, strings.TrimPrefix(target, "/"))
	if err := os.MkdirAll(filepath.Dir(dest), 0o700); err != nil {
		return "", err
	}
	if err := os.Rename(target, dest); err != nil {
		return "", err
	}
	f, err := os.OpenFile(filepath.Join(a.BackupDir, movedDirsFile), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return dest, err
	}
	defer f.Close()
	_, err = fmt.Fprintln(f, target)
	return dest, err
}

// ApplyDir move um diretório existente para o backup do run (antes de uma instalação que o recria)
// e guarda onde ficou o original, para a desinstalação devolvê-lo.
func (a *Applier) ApplyDir(fc plan.FileChange) error {
	target, err := a.ExpandTarget(fc.Target)
	if err != nil {
		return err
	}
	dest, err := a.moveToBackup(target)
	if err != nil {
		return err
	}
	if prev, ok := a.St.Configs[target]; ok && prev.Dir {
		dest = prev.Backup // mantém o original de antes do kanivet-cli
	}
	a.St.Configs[target] = state.AppliedConfig{Item: fc.ItemID, Target: target, Backup: dest, Dir: true, At: time.Now().UTC()}
	return nil
}

// RemoveDir guarda o diretório atual no backup do run e devolve o original, se havia um.
func (a *Applier) RemoveDir(target string) error {
	target, err := a.ExpandTarget(target)
	if err != nil {
		return err
	}
	if _, err := a.moveToBackup(target); err != nil {
		return err
	}
	rec, ok := a.St.Configs[target]
	if ok && rec.Backup != "" {
		if _, err := os.Lstat(rec.Backup); err == nil {
			if err := os.Rename(rec.Backup, target); err != nil {
				return err
			}
		}
	}
	delete(a.St.Configs, target)
	return nil
}

// BackupFile copia um arquivo para backups/<run> antes de alterá-lo (ex.: o rc do shell).
func (a *Applier) BackupFile(target string) error {
	_, err := a.backup(target)
	return err
}

// Remove desfaz uma config: restaura o backup original ou apaga o arquivo se ele não existia.
func (a *Applier) Remove(target string) error {
	target, err := a.ExpandTarget(target)
	if err != nil {
		return err
	}
	rec, ok := a.St.Configs[target]
	if !ok {
		return nil
	}
	if _, err := a.backup(target); err != nil { // guarda a versão atual antes de desfazer
		return err
	}
	real := realPath(target)
	if rec.Backup != "" {
		if err := restoreFile(rec.Backup, real); err != nil {
			return err
		}
	} else if err := os.Remove(real); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	delete(a.St.Configs, target)
	return nil
}

func RcBlock(shell string) string {
	f := `$HOME/.config/kanivet-cli/shell/init.` + shell
	return RcMarkerStart + "\n" + `[ -f "` + f + `" ] && . "` + f + `"` + "\n" + RcMarkerEnd + "\n"
}

// EnsureRcBlock adiciona o bloco do kanivet-cli no fim do rc, se ainda não houver.
func EnsureRcBlock(rc, shell string) (bool, error) {
	real := realPath(rc)
	content, err := os.ReadFile(real)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	if bytes.Contains(content, []byte(RcMarkerStart)) {
		return false, nil
	}
	if len(content) > 0 && !bytes.HasSuffix(content, []byte("\n")) {
		content = append(content, '\n')
	}
	content = append(content, []byte("\n"+RcBlock(shell))...)
	return true, state.WriteFileAtomic(real, content, permOf(real, 0o644))
}

// RestoreRun copia de volta todos os arquivos de backups/<run>. Diretórios movidos inteiros
// voltam inteiros (o atual é renomeado para <alvo>.before-restore), sem mesclar. Arquivos que o
// run criou do zero (.created-files) são apagados.
func RestoreRun(backupRunDir string) ([]string, error) {
	var restored []string
	moved := map[string]bool{}
	if data, err := os.ReadFile(filepath.Join(backupRunDir, movedDirsFile)); err == nil {
		for _, target := range strings.Fields(string(data)) {
			src := filepath.Join(backupRunDir, strings.TrimPrefix(target, "/"))
			moved[src] = true
			if _, err := os.Lstat(src); err != nil {
				continue // já restaurado ou devolvido por uma desinstalação
			}
			if _, err := os.Lstat(target); err == nil {
				if err := os.Rename(target, target+".before-restore"); err != nil {
					return restored, err
				}
			}
			if err := os.Rename(src, target); err != nil {
				return restored, err
			}
			restored = append(restored, target)
		}
	}
	err := filepath.WalkDir(backupRunDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if moved[p] {
			return fs.SkipDir
		}
		if d.IsDir() || d.Name() == movedDirsFile || d.Name() == createdFilesFile || d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		rel, _ := filepath.Rel(backupRunDir, p)
		target := "/" + filepath.ToSlash(rel)
		if err := restoreFile(p, realPath(target)); err != nil {
			return err
		}
		restored = append(restored, target)
		return nil
	})
	if err != nil {
		return restored, err
	}
	// Arquivos que o run criou do zero: desfazer é apagá-los.
	if data, err := os.ReadFile(filepath.Join(backupRunDir, createdFilesFile)); err == nil {
		for _, target := range strings.Fields(string(data)) {
			if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return restored, err
			}
			restored = append(restored, target)
		}
	}
	return restored, nil
}

// Diff é um diff simples (atual vs. novo), suficiente para o usuário decidir.
func Diff(current, next string) string {
	var b strings.Builder
	b.WriteString("--- current\n+++ kanivet-cli\n")
	for _, l := range strings.SplitAfter(current, "\n") {
		if l != "" {
			fmt.Fprintf(&b, "-%s", l)
		}
	}
	for _, l := range strings.SplitAfter(next, "\n") {
		if l != "" {
			fmt.Fprintf(&b, "+%s", l)
		}
	}
	return b.String()
}
