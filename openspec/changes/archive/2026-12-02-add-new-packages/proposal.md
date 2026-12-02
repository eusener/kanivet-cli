# Proposal

## Why

O app desktop do herdr, o CLI do Laravel Rust, o DBeaver Community, o
terminal-browser e o CLI do OpenSpec ainda são instalados à mão, fora da revisão, do
`status`, do `update` e do `doctor` do kanivet-cli. Os cinco têm instaladores
oficiais para macOS e Linux, então cabem no catálogo declarativo sem backend novo.

## What Changes

- Novo item `herdr-app` (categoria `terminal`): o app desktop Herdr, pelo
  instalador oficial `https://releases.herdr.dev/app/install.sh` (backend `script`).
  - Exige ambiente gráfico e, no macOS, só roda em Apple silicon.
  - Fica separado do item `herdr` (o TUI) e não depende dele.
  - Uma nota avisa que o instalador também instala o herdr-core (`hc`).
- Novo item `laravel-rust` (categoria `languages`): o CLI `laravel` do Laravel Rust,
  pelo instalador oficial `https://laravel.com/install.sh`.
  - Depende de `rust` e `node`, e confere Rust 1.99+ antes de rodar o instalador.
  - Uma nota avisa do beta, da colisão possível com o `laravel` do Composer e da
    edição do rc do shell feita pelo instalador.
  - O init do shell põe `~/.laravel/bin` no PATH.
- Novo item `dbeaver` (categoria `data-apis`): DBeaver Community. Exige ambiente
  gráfico.
  - macOS: cask `dbeaver-community` do Homebrew.
  - Linux: pacote `dbeaver` no pacman, repositório oficial do DBeaver no apt e RPM
    oficial no dnf (só x86_64).
- Novo item `terminal-browser` (categoria `terminal`): navegador que roda dentro do
  terminal, pelo instalador oficial `https://terminal-browser.sh/install`.
  - Uma nota avisa que é preciso um terminal com o protocolo gráfico do kitty e
    que a telemetria vem ligada, com o jeito de desligar.
- Novo item `openspec` (categoria `data-apis`): CLI do OpenSpec.
  - macOS: fórmula `openspec` do Homebrew.
  - Linux: instalador standalone oficial `https://openspec.dev/cli/install.sh`, que
    não precisa de Node.
  - Uma nota lembra de rodar `openspec init` dentro de um projeto.
- Nenhum perfil muda e nenhuma categoria é criada.
- Os testes do catálogo passam a esperar os cinco itens, e os goldens da TUI que
  mostram a categoria `terminal` são regenerados.
- O README cita os cinco itens.

## Capabilities

### New Capabilities

- `catalog-packages`: quais pacotes o catálogo oferece e o contrato de cada um:
  plataformas, pré-requisitos, método de instalação por plataforma, detecção e
  notas. Esta change cria a capability com os requisitos dos cinco itens novos.

### Modified Capabilities

(nenhuma: `openspec/specs/` ainda não tem specs principais)

## Impact

- `catalog/items/`: cinco arquivos YAML novos (`herdr-app.yaml`,
  `laravel-rust.yaml`, `dbeaver.yaml`, `terminal-browser.yaml`, `openspec.yaml`).
- `internal/catalog/embedded_test.go`: lista `moreItems` e testes novos de
  escolha de método, disponibilidade, detecção e perfis.
- `internal/shellinit/shellinit_test.go`: teste da linha de `~/.laravel/bin`.
- `internal/tui/testdata/*.golden`: regenerar os que mostram a categoria `terminal`.
- `README.md`.
- Nenhuma mudança em Go fora dos testes, e nenhum backend novo.
- Dependências externas: os instaladores de herdr.dev, laravel.com,
  terminal-browser.sh e openspec.dev, os pacotes do Homebrew, e o repositório apt e
  o RPM do dbeaver.io.
