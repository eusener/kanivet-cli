// Package catalog define e carrega o catálogo declarativo de itens, categorias e perfis.
package catalog

import (
	"io/fs"

	"github.com/eusener/kanivet-cli/internal/i18n"
	"github.com/eusener/kanivet-cli/internal/platform"
)

const SchemaVersion = 1

// DefaultInitOrder é a posição do init de um item quando o catálogo não define outra.
const DefaultInitOrder = 50

type Catalog struct {
	Schema     int
	Version    string
	Categories []Category
	Items      map[string]*Item
	Profiles   []Profile
	Project    ProjectData // project.yaml: dados do `kanivet-cli project`
	Files      fs.FS       // raiz do catálogo, para ler os templates
}

// ProjectData liga o que os arquivos de um projeto declaram aos itens do catálogo.
type ProjectData struct {
	// Aliases: nome da ferramenta no projeto (.tool-versions, mise.toml...) → item.
	Aliases map[string]string `yaml:"aliases"`
	// JavaVendor é o prefixo aplicado a uma versão Java sem fornecedor ("21" → "temurin-21").
	JavaVendor string      `yaml:"java_vendor"`
	Frameworks []Framework `yaml:"frameworks"`
}

// Framework associa versões de um pacote à faixa mínima de uma linguagem.
type Framework struct {
	Ecosystem string             `yaml:"ecosystem"` // "npm" | "pypi"
	Package   string             `yaml:"package"`
	Versions  []FrameworkVersion `yaml:"versions"`
}

// FrameworkVersion: Range (sintaxe npm) casa a versão do framework; Requires dá item → faixa (sintaxe npm).
type FrameworkVersion struct {
	Range    string            `yaml:"range"`
	Requires map[string]string `yaml:"requires"`
}

type Category struct {
	ID          string    `yaml:"id"`
	Name        i18n.Text `yaml:"name"`
	Description i18n.Text `yaml:"description"`
	Exclusive   bool      `yaml:"exclusive"`
	Order       int       `yaml:"-"`
}

type Item struct {
	ID          string            `yaml:"id"`
	Category    string            `yaml:"category"`
	Name        i18n.Text         `yaml:"name"`
	Description i18n.Text         `yaml:"description"`
	Notes       i18n.Text         `yaml:"notes"`
	Homepage    string            `yaml:"homepage"`
	Platforms   []platform.OS     `yaml:"platforms"`
	Requires    Requires          `yaml:"requires"`
	DependsOn   []string          `yaml:"depends_on"`
	ProvidedBy  []string          `yaml:"provided_by"`
	Provides    []string          `yaml:"provides"`
	MinVersion  string            `yaml:"min_version"`
	NeedsSudo   bool              `yaml:"needs_sudo"`
	ZshOnly     bool              `yaml:"zsh_only"`
	Detect      Detect            `yaml:"detect"`
	Install     []Method          `yaml:"install"`
	PostInstall []string          `yaml:"post_install"`
	Configs     []ConfigSpec      `yaml:"configs"`
	Shell       ShellSpec         `yaml:"shell"`
	Env         map[string]string `yaml:"env"`
}

type Requires struct {
	Systemd   bool     `yaml:"systemd"`
	Graphical bool     `yaml:"graphical"`
	MinMacOS  string   `yaml:"min_macos"`
	Distros   []string `yaml:"distros"` // "<id>" ou "<id>>=<versão>"
	Arch      []string `yaml:"arch"`
	Commands  []string `yaml:"commands"`   // binários que precisam existir (ex.: nvidia-smi)
	MacOSArch []string `yaml:"macos_arch"` // arquiteturas aceitas só no macOS (ex.: Flock exige arm64)
}

type Detect struct {
	Command      string `yaml:"command"`
	VersionRegex string `yaml:"version_regex"`
}

type Method struct {
	Backend  string   `yaml:"backend"`
	Package  string   `yaml:"package"`
	Version  string   `yaml:"version"`  // linha padrão ("22", "stable")
	Versions []string `yaml:"versions"` // linhas oferecidas na TUI; a primeira é a padrão (== Version)
	When     *When    `yaml:"when"`
	URL      string   `yaml:"url"`
	Inline   string   `yaml:"inline"` // script: comando local, sem download
	// NeedsSudo vale só para este método (ex.: VS Code pede sudo no Linux, não no macOS).
	NeedsSudo bool     `yaml:"needs_sudo"`
	SHA256    string   `yaml:"sha256"`
	Args      []string `yaml:"args"`
	Repo      string   `yaml:"repo"`
	Ref       string   `yaml:"ref"`
	Dest      string   `yaml:"dest"`
	// Interactive cede o terminal ao comando (instaladores que perguntam via /dev/tty, como o do lerd).
	Interactive bool `yaml:"interactive"`
}

type When struct {
	OS         platform.OS `yaml:"os"`
	PkgManager string      `yaml:"pkg_manager"`
	Arch       string      `yaml:"arch"` // "amd64" | "arm64"
}

type ConfigSpec struct {
	ID          string       `yaml:"id"`
	Description i18n.Text    `yaml:"description"`
	Default     bool         `yaml:"default"`
	Files       []ConfigFile `yaml:"files"`
}

type ConfigFile struct {
	Template string `yaml:"template"`
	Target   string `yaml:"target"`
	// Dir: o alvo é um diretório que vai para o backup antes da instalação (ex.: ~/.config/nvim).
	Dir bool `yaml:"dir"`
}

type ShellSpec struct {
	Guard     string            `yaml:"guard"` // binário que protege o init (padrão: 1ª palavra do detect)
	Aliases   map[string]string `yaml:"aliases"`
	Init      map[string]string `yaml:"init"` // "zsh" | "bash" | "any" (aceita {{shell}})
	InitOrder int               `yaml:"init_order"`
	Env       map[string]string `yaml:"env"`
}

type Profile struct {
	ID          string            `yaml:"id"`
	Name        i18n.Text         `yaml:"name"`
	Description i18n.Text         `yaml:"description"`
	Items       []string          `yaml:"items"`
	Exclusive   map[string]string `yaml:"exclusive"`
	// ExclusiveByOS sobrescreve Exclusive por sistema (ex.: lerd no Linux, Flock no macOS).
	ExclusiveByOS map[platform.OS]map[string]string `yaml:"exclusive_by_os"`
	Extras        map[string][]string               `yaml:"extras"`
}
