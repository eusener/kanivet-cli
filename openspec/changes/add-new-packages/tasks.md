# Tasks

Convenções:
- Testes automatizados vão em `internal/catalog/embedded_test.go`, com as
  plataformas de teste dele (`linuxSystemd`, `macARM`) e cópias alteradas
  (`Arch`, `PkgManager`, `Graphical`, `OS`). A indisponibilidade se testa com
  `detect.Unsupported(item, plataforma) != ""`, e a escolha de método com
  `backend.Choose`.
- Verificações manuais rodam nesta máquina (Arch/Omarchy, amd64, Wayland, pacman) ou
  em containers podman. Ao marcar a tarefa, cole logo abaixo dela, em uma ou duas
  linhas, a saída que comprova o resultado. Sem rede, a tarefa fica aberta, e não
  pode ser marcada.

## 1. herdr-app

- [x] 1.1 Baixar e ler `https://releases.herdr.dev/app/install.sh` (sem executar) e confirmar o que o design registra: Linux x86_64 e aarch64 aceitos, macOS só arm64. Se divergir, ajustar `requires` e a spec antes de seguir. Criar `catalog/items/herdr-app.yaml` conforme o design: categoria `terminal`, `platforms: [macos, linux]`, `requires: {graphical: true, macos_arch: [arm64]}`, `homepage: https://herdr.dev`, nome, descrição e nota (herdr-core/`hc`) em en/pt-BR, método `script` com `url: https://releases.herdr.dev/app/install.sh`, detect `command -v herdr-app >/dev/null 2>&1 || [ -d /Applications/Herdr.app ] || [ -d "$HOME/Applications/Herdr.app" ]`, sem `depends_on`. Verificar com `go test ./internal/catalog/...` (lint)
  - herdr-app.sh: `x86_64|amd64` e `arm64|aarch64` no Linux; macOS x86_64 só sob Rosetta, senão "Intel Macs aren't supported". YAML criado, lint ok.
- [x] 1.2 Acrescentar `herdr-app` a `moreItems` e testes que confirmam: em `linuxSystemd` e em Linux arm64 com ambiente gráfico, `Unsupported` vazio e `Choose` dando `script` com a URL do herdr.dev; em macOS amd64, motivo de arquitetura; em Linux com `Graphical: false`, motivo de ambiente gráfico; e o plano só com `herdr-app` não contém `herdr`. Verificar com `go test ./internal/catalog/...`
  - `TestHerdrAppPlatforms`, `TestHerdrAppWithoutHerdr`: ok.
- [ ] 1.3 Instalar de verdade nesta máquina (`kanivet-cli install`, só com `herdr-app` marcado) e verificar que `kanivet-cli status` mostra o item instalado na mesma execução

## 2. laravel-rust

- [x] 2.1 Pré-condição: `rustc --version` ≥ 1.99 e `node --version` presentes (nesta máquina: rustc 1.99.1 e Node 22; se não, rodar `rustup update stable` antes). Instalar o Laravel CLI fora do kanivet-cli (`curl -fsSL https://laravel.com/install.sh | sh`) e colar a saída de `NO_COLOR=1 ~/.laravel/bin/laravel --version`. Se não houver `Laravel CLI` na saída, parar e atualizar a spec (`openspec-update-change`) antes da 2.2. Se houver `Laravel CLI` mas não houver versão, seguir sem `version_regex`. Depois, desinstalar (`rm -rf ~/.laravel` e tirar a linha do rc) para que a 2.6 parta do zero
  - Sem instalar na máquina (decisão do usuário): binário oficial v0.4.0 (`laravel-cli-x86_64-unknown-linux-gnu.tar.xz`) extraído no scratchpad; `NO_COLOR=1 laravel --version` → `Laravel CLI 0.4.0` (código 0). O instalador grava em `$HOME/.laravel/bin`, como no design.
- [x] 2.2 Criar `catalog/items/laravel-rust.yaml` conforme o design: categoria `languages`, `platforms: [macos, linux]`, `homepage: https://laravel.com/rust`, `depends_on: [rust, node]`, nota en/pt-BR (beta, colisão com o `laravel` do Composer, `laravel new app --rust`). Método `script` `inline` que confere `rustc` ≥ 1.99 com `sort -V`; se falhar, sai com 1 e a mensagem `Laravel Rust needs Rust 1.99+; run: rustup update stable`; se passar, roda `curl -fsSL https://laravel.com/install.sh | LARAVEL_CLI_NO_MODIFY_PATH=1 sh`. Detect `out=$(NO_COLOR=1 "$HOME/.laravel/bin/laravel" --version 2>&1) && printf '%s\n' "$out" | grep 'Laravel CLI'`, com o `version_regex` fechado na 2.1. `shell.guard: sh` e `shell.init.any` acrescentando `$HOME/.laravel/bin` ao PATH quando o diretório existe e ainda não está nele. Verificar o lint
  - YAML criado com `LARAVEL_CLI_NO_MODIFY_PATH=1` (decisão do usuário), lint ok.
- [x] 2.3 Acrescentar `laravel-rust` a `moreItems` e testes que confirmam: (a) o plano numa máquina vazia contém `rust` e `node` antes de `laravel-rust`; (b) a detecção com `runner.FakeRunner` dá ausente quando o comando de detecção falha (sem `~/.laravel/bin/laravel`, ou com saída `Laravel Installer 5.9.0`, já que o `grep` falha) e dá presente, com a versão extraída, quando a saída é a da 2.1. Verificar com `go test ./internal/catalog/...`
  - `TestLaravelRustPlanOrder`, `TestLaravelRustDetection`: ok.
- [x] 2.4 Testar o comando de detecção de verdade, sem o FakeRunner: num diretório temporário usado como `HOME`, criar um `~/.laravel/bin/laravel` falso que imprime `Laravel Installer 5.9.0`, rodar o detect por `sh -c` e confirmar que sai com código diferente de zero; trocar a saída pela da 2.1 e confirmar código 0. Pode ser um teste Go com `t.TempDir()` e `exec.Command("sh", "-c", ...)`, pulado com `t.Skip` se não houver `sh`. Verificar com `go test ./internal/catalog/...`
  - `TestLaravelRustDetectCommandFilters`: sem binário e com `Laravel Installer 5.9.0` o detect falha; com `Laravel CLI 0.4.0` sai 0.
- [x] 2.5 Em `internal/shellinit/shellinit_test.go`, teste que gera o init com o item `laravel-rust` do catálogo embutido e confirma a linha de `$HOME/.laravel/bin`, e que gera sem o item e confirma que a linha não aparece. Testar também o inline do Rust mínimo, extraído do YAML e rodado por `sh -c`, com um `rustc` falso no PATH que imprime `rustc 1.85.0`: o comando sai com 1 e a mensagem, sem chamar `curl` (`curl` falso que falha o teste se for chamado). Verificar com `go test ./internal/shellinit/... ./internal/catalog/...`
  - `TestLaravelRustPath` (zsh e bash, linha única no PATH mesmo com o init carregado duas vezes) e `TestLaravelRustRequiresRust199` (1.85 recusa sem chamar curl; 1.99.1 e 1.100.0 passam): ok.
- [ ] 2.6 Instalar de verdade nesta máquina pelo kanivet-cli e verificar que o `status` mostra `laravel-rust` instalado, com versão, na mesma execução, e que num shell novo `command -v laravel` dá `~/.laravel/bin/laravel`

## 3. dbeaver

- [x] 3.1 Criar `catalog/items/dbeaver.yaml` conforme a tabela do design, com os quatro métodos nesta ordem e com os `when` exatos: `brew cask:dbeaver-community` `{os: macos}`; `script` inline apt `{os: linux, pkg_manager: apt}` `needs_sudo: true` (chave `https://dbeaver.io/debs/dbeaver.gpg.key` passada por `gpg --dearmor` para `/usr/share/keyrings/dbeaver.gpg`, repositório `https://dbeaver.io/debs/dbeaver-ce /`, `apt-get install -y dbeaver-ce`); `script` inline dnf `{os: linux, pkg_manager: dnf, arch: amd64}` `needs_sudo: true` (`sudo dnf install -y https://dbeaver.io/files/dbeaver-ce-latest-stable.x86_64.rpm`); `system` `pacman=dbeaver`. `requires: {graphical: true}`, `homepage: https://dbeaver.io`, nome e descrição en/pt-BR, e o detect do design (`dbeaver`, `dbeaver-ce`, `/usr/share/dbeaver-ce/dbeaver`, `DBeaver.app`). Verificar o lint
  - YAML criado, lint ok.
- [x] 3.2 Acrescentar `dbeaver` a `moreItems` e testes de `Choose` e `Unsupported`: macOS dá `brew`; apt dá o `script` com `dbeaver-ce`; dnf amd64 dá o `script` com o RPM; pacman dá `system`, e o comando gerado contém `pacman -S --needed --noconfirm dbeaver`; dnf arm64, zypper e Linux sem ambiente gráfico dão motivo de indisponível. Verificar com `go test ./internal/catalog/...`
  - `TestDBeaverMethods`: ok.
- [x] 3.3 Num container `ubuntu:24.04` (`podman run --rm -it ubuntu:24.04`, com `apt-get install -y curl gpg sudo` antes), rodar o inline apt do YAML e verificar que `dbeaver-ce` instala e que o detect do item sai com 0. Se o binário tiver outro nome ou caminho, ajustar o detect, a spec e o design
  - ubuntu:24.04: `dbeaver-ce 26.3.0` instalado (INSTALL_RC=0), detect sai 0; o deb cria `/usr/bin/dbeaver` e `/usr/bin/dbeaver-ce` → `/usr/share/dbeaver-ce/dbeaver`. Nada a ajustar.
- [x] 3.4 Num container `fedora:41`, rodar o inline dnf do YAML e verificar que o RPM instala e que o detect do item sai com 0, ajustando como na 3.3
  - fedora:41: `dbeaver-ce-26.3.0-stable.x86_64` instalado (dnf avisa "skipped OpenPGP checks", como no design), detect sai 0, mesmos links em `/usr/bin`.
- [ ] 3.5 Instalar de verdade nesta máquina (pacman) pelo kanivet-cli e verificar que o `status` mostra `dbeaver` instalado na mesma execução

## 4. terminal-browser

- [x] 4.1 Baixar e ler `https://terminal-browser.sh/install` (sem executar) e anotar abaixo desta tarefa as combinações de sistema e arquitetura que ele aceita. Se recusar alguma (Linux arm64, macOS amd64), registrar em `requires.arch` ou `requires.macos_arch` na 4.2 e acrescentar o cenário à spec
  - terminal-browser.sh (v0.16.6): darwin-arm64, darwin-x64, linux-arm64, linux-x64; Rosetta → arm64. Nenhuma restrição de arquitetura.
- [x] 4.2 Criar `catalog/items/terminal-browser.yaml` conforme o design: categoria `terminal`, `platforms: [macos, linux]`, `homepage: https://terminal-browser.com`, sem `requires.graphical`, nome, descrição e nota en/pt-BR (protocolo gráfico do kitty; telemetria ligada e `terminal-browser config set telemetry.usage off`; o instalador roda `terminal-browser setup`, que instala as skills de agentes), método `script` com `url: https://terminal-browser.sh/install`, detect `terminal-browser --version`, `version_regex: 'terminal-browser v?([\d]+\.[\d]+\.[\d]+)'`, e os `requires` da 4.1. Verificar o lint
  - YAML criado, sem `requires`, lint ok.
- [x] 4.3 Acrescentar `terminal-browser` a `moreItems` e testes: `Choose` dá `script` com a URL oficial em `linuxSystemd` e `macARM`; a detecção com FakeRunner respondendo `terminal-browser v0.15.3` dá versão `0.15.3`; e as restrições da 4.1, se houver. Verificar com `go test ./internal/catalog/...`
  - `TestTerminalBrowser`: ok.
- [x] 4.4 Num container `ubuntu:24.04` com `curl`, compilar o kanivet-cli (`CGO_ENABLED=0 go build -o /tmp/kv ./cmd/kanivet-cli`), copiar para o container e rodar `kv install --yes` só com `terminal-browser`. Verificar que o `status` o mostra instalado, com versão, na mesma execução
  - ubuntu:24.04 + `kv install terminal-browser --yes`: `[ok]`, e o `status` mostra `installed 0.16.6`. Achado: num Ubuntu mínimo, sem as bibliotecas do Electron (`libnss3 libgtk-3-0 libasound2t64 libgbm1`), a instalação dá `[ok]`, mas `terminal-browser --version` falha (`libglib-2.0.so.0` ausente) e o status fica `absent`. Com as bibliotecas (caso de um desktop), passa. Levado ao usuário.
- [x] 4.5 Nesta máquina, onde o terminal-browser já está instalado, verificar que `kanivet-cli status` mostra `terminal-browser` presente na versão de `terminal-browser --version`
  - Nesta máquina: `status` → `terminal-browser external 0.15.3`; `terminal-browser --version` → `terminal-browser v0.15.3`.

## 5. openspec

- [x] 5.1 Criar `catalog/items/openspec.yaml` conforme o design: categoria `data-apis`, `platforms: [macos, linux]`, `homepage: https://openspec.dev`, sem `depends_on`, nome, descrição e nota en/pt-BR (`openspec init` dentro do projeto). Métodos: `brew` `openspec` `{os: macos}` e `script` `url: https://openspec.dev/cli/install.sh`. Detect `openspec --version`, `version_regex: '([\d]+\.[\d]+\.[\d]+)'`. Verificar o lint
  - YAML criado, lint ok. O instalador aceita x64/arm64, glibc e musl, e não edita o rc.
- [x] 5.2 Acrescentar `openspec` a `moreItems` e testes: `Choose` dá `brew` em `macARM` e `script` com a URL standalone em `linuxSystemd` e em Linux arm64 (com `Unsupported` vazio); o plano só com `openspec` não contém `node`; a detecção com FakeRunner respondendo `1.17.0` dá versão `1.17.0`. Verificar com `go test ./internal/catalog/...`
  - `TestOpenSpec`: ok.
- [x] 5.3 No mesmo tipo de container da 4.4, sem Node, rodar `kv install --yes` só com `openspec` e verificar que o plano não instala `node` e que o `status` mostra `openspec` instalado, com versão, na mesma execução
  - ubuntu:24.04 sem Node (`command -v node` vazio): o plano tem só `install:openspec` (script); `[ok]`, e o `status` mostra `openspec installed 2.2.0` e `node absent`.
- [x] 5.4 Nesta máquina, onde o openspec já está instalado, verificar que `kanivet-cli status` mostra `openspec` presente na versão de `openspec --version`
  - Nesta máquina: `status` → `openspec external 1.17.0`; `openspec --version` → `1.17.0`.

## 6. TUI, documentação e integração

- [x] 6.1 Teste em `embedded_test.go` que percorre todos os perfis do catálogo embutido e falha se algum citar `herdr-app`, `laravel-rust`, `dbeaver`, `terminal-browser` ou `openspec` em `Items`, `Exclusive`, `ExclusiveByOS` ou `Extras`. Verificar com `go test ./internal/catalog/...`
  - `TestProfilesSkipNewItems`: ok.
- [x] 6.2 Regenerar os goldens da TUI (`go test ./internal/tui/... -update`) e revisar o `git diff internal/tui/testdata`: só podem mudar as listas e contagens da categoria `terminal` (linhas de `herdr-app` e `terminal-browser`, totais "N OF M MARKED" e "N TO INSTALL") e as das categorias `languages` e `data-apis`, onde elas aparecem. Qualquer outra diferença é bug. Verificar com `go test ./internal/tui/...` sem `-update`
  - Só `categories.golden` mudou: linhas `Herdr (app)` e `terminal-browser` na categoria terminal, e "12 OF 13" → "12 OF 15 MARKED"; "41 TO INSTALL" não mudou. `go test ./internal/tui/...` ok sem `-update`.
- [x] 6.3 README: citar `herdr-app` e `terminal-browser` na seção "kitty + herdr", e `laravel-rust` (com o aviso do beta), `dbeaver` e `openspec` onde o README descreve as categorias e os itens. Verificar com `grep -c "herdr-app\|terminal-browser\|laravel-rust\|dbeaver\|openspec" README.md` (cada nome pelo menos uma vez) e conferir que a tabela de perfis não mudou (`git diff README.md`)
  - README: tabela "itens fora dos perfis" depois da seção Perfis, e um parágrafo na seção kitty + herdr. `grep -c`: herdr-app 2, terminal-browser 2, laravel-rust 1, dbeaver 1, openspec 1; a tabela de perfis não mudou.
- [x] 6.4 Rodar `go test -race ./...` e `go vet ./...`: os dois passam
  - `go test -race ./...` e `go vet ./...`: ok.
- [x] 6.5 Rodar `kanivet-cli list` com `LANG=pt_BR.UTF-8` e com `LANG=en_US.UTF-8` e verificar os cinco itens nas categorias `terminal`, `languages` e `data-apis`, com descrição no idioma ativo. Na TUI, abrir o detalhe de `herdr-app`, `laravel-rust`, `terminal-browser` e `openspec` e verificar que as notas aparecem
  - `list` em pt-BR e em en: os cinco nas categorias certas, com descrição no idioma ativo. Notas: verificadas por `TestNewItemNotes` (en e pt-BR, com o conteúdo que a spec exige), mais o caminho de renderização da nota no detalhe (`itemlist.go`, coberto por `TestDetailKeepsConfigsAndNoteAt80x24`). A TUI não foi aberta à mão.
