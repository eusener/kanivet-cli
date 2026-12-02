# Design

## Context

O catálogo é declarativo: cada item é um YAML em `catalog/items/`, carregado por
`internal/catalog` e validado por `catalog.Lint` (categoria conhecida, backend
conhecido, URL `https://` no `script`, `depends_on` existente). Os backends
disponíveis já cobrem os cinco itens: `script` (instalador baixado ou comando
`inline`), `brew` (inclusive `cask:`) e `system` (apt/dnf/pacman/zypper, com sudo).
Um item sem método que sirva na plataforma, ou que falhe em `requires`, aparece
como indisponível na TUI (`tui.stag.unavailable`).

Depois de instalar, o kanivet-cli detecta de novo no mesmo processo. O PATH desse
processo recebe `~/.local/bin`, `~/.cargo/bin`, os shims do mise e o Homebrew
(`withToolPaths` em `internal/cli/root.go`), mas não `~/.laravel/bin`.

Os modelos mais próximos são `zed` e `kitty` (app gráfico por instalador oficial,
detecção por comando ou `.app`), `vscode` (repositório de pacotes adicionado com
`script` inline por gerenciador) e `rust` (init de shell com `guard: sh`).

## Goals / Non-Goals

**Goals:**
- Cinco itens só em YAML, sem backend novo e sem mudança em Go fora dos testes.
- Detecção que funciona na mesma execução da instalação e que não confunde o
  Laravel Rust com o instalador do Composer.

**Non-Goals:**
- Desinstalação: os métodos `script` seguem com remoção manual e aviso do planner.
  `brew` e `system` desinstalam como já fazem.
- Fixar SHA256 dos instaladores: os instaladores oficiais são versionados pelo
  fornecedor e mudam a cada release, como os do `herdr`, `zed` e `lerd`.

## Decisions

### herdr-app: instalador oficial único, restrito por arquitetura no macOS

`install: [{backend: script, url: https://releases.herdr.dev/app/install.sh}]`, com
`requires: {graphical: true, macos_arch: [arm64]}`. A base é o script oficial, lido nesta proposta: ele mapeia `arm64`/`aarch64` para o alvo `linux-aarch64`, aceita x86_64 no Linux e recusa Macs Intel (manda compilar do código), tratando shells sob Rosetta como arm64. A tarefa 1.1 confere de novo antes do YAML. O mesmo script serve macOS e
Linux: lê o manifesto `latest.json`, confere o sha256 do tarball e instala em
`~/.local/share/herdr-app` (Linux) ou `~/Applications/Herdr.app` (macOS), com link em
`~/.local/bin/herdr-app` e entrada `.desktop` no Linux. Rodar de novo atualiza, o
que serve para o `update` do backend `script`.

- Alternativa: o DMG no macOS. Rejeitada porque exige montar e copiar à mão, e o
  script já instala no macOS.
- O script também instala o herdr-core (`hc`) quando ele não existe. Não há item
  `herdr-core` no catálogo, então não há conflito. O item `herdr` (TUI) continua
  independente: `depends_on` fica vazio.

Detecção: `command -v herdr-app >/dev/null 2>&1 || [ -d /Applications/Herdr.app ] ||
[ -d "$HOME/Applications/Herdr.app" ]`. Sem `version_regex`, porque o app não
documenta `--version`. É o mesmo padrão de `zed` e `vscode`.

Nota (en/pt-BR): o instalador também instala o herdr-core (`hc`) em `~/.local/bin`
quando ele não existe.

### laravel-rust: detecção pelo caminho absoluto de `~/.laravel/bin`, filtrada por `Laravel CLI`

No detector (`internal/detect`), o `version_regex` só extrai a versão. Quem decide
se o item está presente é o código de saída do comando. Por isso a identificação
`Laravel CLI` fica dentro do próprio comando:

```sh
out=$(NO_COLOR=1 "$HOME/.laravel/bin/laravel" --version 2>&1) && printf '%s\n' "$out" | grep 'Laravel CLI'
```

com `version_regex: 'Laravel CLI v?([\d]+\.[\d]+(?:\.[\d]+)?)'`. O `grep` devolve só
a linha que identifica o binário (é dela que sai a versão) e falha se a linha não
existir. `NO_COLOR=1` evita códigos ANSI no meio do texto.

- O caminho absoluto resolve dois problemas sem tocar em Go: o PATH do processo
  não tem `~/.laravel/bin` logo depois da instalação, e um `laravel` do Composer
  (`Laravel Installer x.y`) no PATH não pode contar como Laravel Rust.
- Alternativa: incluir `~/.laravel/bin` em `withToolPaths`. Rejeitada porque mexe em
  Go por causa de um item, e o `laravel` do Composer ainda poderia vir antes no PATH.
- A documentação oficial diz que a saída começa com `Laravel CLI`. Confirmado na
  tarefa 2.1: o binário oficial v0.4.0 (linux x86_64) imprime `Laravel CLI 0.4.0`. Se a saída não trouxer `Laravel CLI`, a
  implementação para e a spec é atualizada (`openspec-update-change`) antes de
  seguir. O filtro nunca é retirado, porque é ele que separa o Laravel Rust do
  instalador do Composer. Se a linha tiver `Laravel CLI` mas não tiver versão, o item
  fica sem `version_regex`, e a detecção continua valendo pelo filtro.

### laravel-rust: Rust mínimo conferido antes do instalador

O `depends_on: [rust]` só garante que existe um Rust. Um `rustc` da distro, ou de um
rustup desatualizado, conta como instalado e faria o instalador do Laravel falhar
mais adiante. Por isso o método é um `script` `inline` em duas partes:

1. Lê `rustc --version` e compara com `1.99` usando `sort -V`. Sem `rustc`, ou com
   versão menor, imprime (en/pt-BR conforme o init, ou só en, como os outros inline)
   `Laravel Rust needs Rust 1.99+; run: rustup update stable` e sai com 1.
2. Senão, roda `curl -fsSL https://laravel.com/install.sh | LARAVEL_CLI_NO_MODIFY_PATH=1 sh`.

Decisão do usuário na implementação: `LARAVEL_CLI_NO_MODIFY_PATH=1` impede o instalador
(cargo-dist) de editar `.profile`, `.bashrc`, `.bash_profile`, `.bash_login`, `.zshrc` e
`.zshenv`. O PATH fica só por conta do init do kanivet-cli.

- Alternativa: rodar `rustup update stable` automaticamente. Rejeitada: troca a
  toolchain padrão do usuário sem perguntar, e não ajuda quem tem o Rust da distro.
- Alternativa: `min_version` no item `rust`. Rejeitada: viraria regra para todo
  mundo que instala Rust, não só para quem escolhe o Laravel Rust.
- O inline perde o `Display` "curl … | bash" do método `url`. A revisão mostra o
  comando inline inteiro, o que é aceitável (o `vscode` faz igual).

PATH no shell: `shell.guard: sh` e `shell.init.any` com um `case ":$PATH:"` que
acrescenta `$HOME/.laravel/bin` quando o diretório existe, igual ao `rust`. É a
única fonte desse PATH, porque o instalador roda com `LARAVEL_CLI_NO_MODIFY_PATH=1`.

`depends_on: [rust, node]`: o Laravel Rust exige Rust 1.99+ (o item `rust` instala
`stable` pelo rustup) e Node para o frontend. Git costuma já estar na máquina e não
é item do catálogo. Banco de dados fica de fora (INTENT).

`notes` em en e pt-BR: beta, com mudanças incompatíveis possíveis antes da 1.0;
colisão possível com o `laravel` do Composer (conferir com `which -a laravel`); e
`laravel new app --rust` para começar.

### dbeaver: um método por gerenciador

Ordem dos métodos no YAML (o `backend.Choose` pega o primeiro que casa com o `when`
e é suportado):

| # | `when` | Método |
| --- | --- | --- |
| 1 | `{os: macos}` | `brew` `cask:dbeaver-community` |
| 2 | `{os: linux, pkg_manager: apt}` | `script` inline, `needs_sudo: true`: `sudo install -d -m 0755 /usr/share/keyrings && curl -fsSL https://dbeaver.io/debs/dbeaver.gpg.key \| gpg --dearmor \| sudo tee /usr/share/keyrings/dbeaver.gpg >/dev/null && echo "deb [signed-by=/usr/share/keyrings/dbeaver.gpg] https://dbeaver.io/debs/dbeaver-ce /" \| sudo tee /etc/apt/sources.list.d/dbeaver.list >/dev/null && sudo apt-get update && sudo apt-get install -y dbeaver-ce` (o deb já traz a JRE) |
| 3 | `{os: linux, pkg_manager: dnf, arch: amd64}` | `script` inline, `needs_sudo: true`: `sudo dnf install -y https://dbeaver.io/files/dbeaver-ce-latest-stable.x86_64.rpm` |
| 4 | (sem `when`) | `system` `pacman=dbeaver` (repositório extra; puxa um Java runtime) |

- Os `script` sem `when` casariam em qualquer plataforma, por isso cada um tem
  `pkg_manager` (e `arch` no dnf). O `system` só tem `pacman=`: em apt, dnf e
  zypper, `packagesFor` devolve vazio e o `Supports` recusa. Em zypper e dnf arm64
  nenhum método casa, e o `detect.Unsupported` marca o item como indisponível.
- Confiança (apt): o pacote é verificado pelo apt com a chave do dbeaver.io, baixada
  por HTTPS do próprio dbeaver.io. É o mesmo modelo do `vscode` com a chave da
  Microsoft. Não fixamos fingerprint: o dbeaver.io não publica um fingerprint
  oficial para conferir, e fixar um valor tirado da própria chave baixada não
  acrescenta garantia.
- Confiança (dnf): o RPM vem por HTTPS do dbeaver.io, sem `gpgcheck` (o dnf não
  confere assinatura de RPM passado por URL sem a chave importada). É o mesmo nível
  dos instaladores `curl | sh` já aceitos (herdr, zed, lerd). Sem SHA256 fixo porque
  a URL `latest-stable` muda a cada release.
- Alternativa: Flatpak (`io.dbeaver.DBeaverCommunity`), que cobriria todas as
  distros. Rejeitada porque o kanivet-cli não tem backend flatpak, e criar um só para
  este item foge do escopo.
- Alternativa: Snap. Rejeitada pelo mesmo motivo, e porque não existe em toda distro.
- zypper e dnf arm64 ficam sem método, e o item aparece indisponível.

Detecção: `command -v dbeaver >/dev/null 2>&1 || command -v dbeaver-ce >/dev/null
2>&1 || [ -x /usr/share/dbeaver-ce/dbeaver ] || [ -d /Applications/DBeaver.app ] ||
[ -d "$HOME/Applications/DBeaver.app" ]`, sem versão. O caminho
`/usr/share/dbeaver-ce/dbeaver` cobre um deb ou rpm que não crie link em
`/usr/bin`. As tarefas 3.3 e 3.4 confirmam os nomes reais nos containers e ajustam a
lista se for preciso.

### terminal-browser: instalador oficial, sem exigir ambiente gráfico

`install: [{backend: script, url: https://terminal-browser.sh/install}]` para macOS
e Linux. Detect: `terminal-browser --version`, com
`version_regex: 'terminal-browser v?([\d]+\.[\d]+\.[\d]+)'`. A saída real nesta
máquina é `terminal-browser v0.15.3`, e o binário fica em `~/.local/bin`, que já está
no PATH do processo (`withToolPaths`).

- Alternativa: `brew install terminal-browser` no macOS. Rejeitada nesta change: o
  README não diz se é fórmula do homebrew-core ou de um tap, e o script oficial já
  cobre o macOS. Dá para trocar depois sem mudar a spec.
- Sem `requires.graphical`: o navegador desenha no próprio terminal pelo protocolo
  gráfico do kitty e também funciona numa sessão remota (`--ssh`). O que ele exige é
  o terminal certo, e o kanivet-cli não sabe detectar isso. Por isso vai na nota, e
  não em `requires`.
- Arquiteturas: o README não documenta. A spec assume macOS e Linux, em amd64 e
  arm64. A tarefa 4.1 lê o script de instalação antes do YAML. Se ele recusar alguma
  combinação, a spec é atualizada (`openspec-update-change`) com o cenário de
  indisponível, e o YAML ganha `requires.arch` ou `requires.macos_arch`.
- Nota (en/pt-BR): precisa de terminal com o protocolo gráfico do kitty (kitty,
  ghostty, herdr); a telemetria vem ligada e desliga com
  `terminal-browser config set telemetry.usage off` (ou `DO_NOT_TRACK=1`);
  o instalador roda `terminal-browser setup` no fim, o que instala as skills de
  agentes (decisão do usuário: mantém o comportamento oficial, sem
  `TERMINAL_BROWSER_SKIP_SETUP`).
- Confirmado na tarefa 4.1: o script aceita darwin-arm64, darwin-x64, linux-arm64
  e linux-x64 (com Rosetta tratado como arm64), então não há `requires.arch`. Ele
  confere o sha256 de cada tarball e, no Linux, avisa quando faltam bibliotecas do
  sistema (libnss3, libgtk-3, libasound2, libgbm).
- Bibliotecas do Electron (achado da tarefa 4.4, decisão do usuário): num Linux
  mínimo, a instalação termina sem erro, mas o `--version` falha e o item aparece
  ausente. O kanivet-cli não instala as bibliotecas e não exige ambiente gráfico. A
  nota cita o comando apt (`libnss3 libgtk-3-0 libasound2t64 libgbm1`), e a detecção
  continua honesta. Alternativas rejeitadas: `requires.graphical` (bloquearia o uso
  por SSH) e um passo extra com sudo (um item por script não tem método por
  gerenciador para isso).
- O `terminal-browser upgrade` existe, mas o `update` do backend `script` roda o
  instalador de novo, que é o comportamento padrão dos outros itens por script.

### openspec: Homebrew no macOS, standalone no Linux

| # | `when` | Método |
| --- | --- | --- |
| 1 | `{os: macos}` | `brew` `openspec` (homebrew-core) |
| 2 | (sem `when`) | `script` `url: https://openspec.dev/cli/install.sh` |

Detect: `openspec --version`, com `version_regex: '([\d]+\.[\d]+\.[\d]+)'`. A saída
real nesta máquina é `1.17.0`.

- O standalone publica binários para macOS e Linux, em x64 e arm64 (documentação
  de instalação do openspec.dev), então não há `requires.arch`. No macOS, o backend
  `brew` sempre é suportado (`Supports` aceita qualquer macOS), como nos outros
  itens por Homebrew.
- O instalador standalone grava o binário em `~/.local/bin` (já no PATH do
  processo) e não edita o rc do shell.
- Alternativa: `npm install -g @fission-ai/openspec` (backend `mise` com `npm:`).
  Rejeitada porque exige Node 22.20+, e o standalone não precisa de nada.
- Sem `depends_on`: o standalone traz o próprio runtime.
- Quem já tem o openspec pelo npm ou pelo Homebrew vê o item como instalação
  externa, como acontece com os outros itens. O kanivet-cli não reinstala por cima.
- Nota (en/pt-BR): rode `openspec init` dentro de um projeto para ativar as specs e
  as skills dos agentes.

### Verificação

- Automática (CI, sem rede): lint do catálogo; `backend.Choose` e
  `detect.Unsupported` com as plataformas de teste de
  `internal/catalog/embedded_test.go` (`linuxSystemd`, `macARM`) e variações delas
  (macOS amd64, Linux arm64, Linux sem ambiente gráfico, dnf, pacman, zypper);
  detecção com o `runner.FakeRunner`; plano com dependências; init do shell;
  perfis.
- Manual, com rede, registrada no `tasks.md` com a saída relevante: nesta máquina
  de desenvolvimento (Arch/Omarchy, amd64, Wayland, pacman), instalar de verdade
  `herdr-app`, `laravel-rust`, `dbeaver`, `terminal-browser` e `openspec`; em containers `ubuntu:24.04` e
  `fedora:41` (podman), rodar os comandos apt e dnf do dbeaver.
- Fora do alcance desta change: instalação real no macOS (cask, herdr-app arm64,
  laravel-rust) e em Linux arm64. Esses casos ficam cobertos só pelos testes de
  `Choose` e `Unsupported`, e a limitação vai registrada no INTENT.

## Risks / Trade-offs

- [O formato de `laravel --version` não está documentado além do prefixo `Laravel
  CLI`] → A tarefa 2.1 confere a saída real antes do YAML. A regra de decisão está
  em Decisions: o filtro `Laravel CLI` fica sempre, e só o regex de versão pode cair.
- [A chave apt do dbeaver.io pode vir em formato ASCII armored, que o `signed-by`
  não lê] → O comando já passa a chave por `gpg --dearmor`. Por isso o método exige
  `gpg`, que o Ubuntu traz por padrão. A tarefa 3.3 testa num container.
- [O terminal-browser liga telemetria por padrão] → É declarado na nota, com o
  comando que desliga. O kanivet-cli não muda a configuração do usuário (configs
  estão fora de escopo).
- [Os instaladores de herdr.dev, laravel.com, terminal-browser.sh e openspec.dev podem mudar de caminho ou de
  comportamento] → O mesmo risco já aceito para `herdr`, `zed` e `lerd`. O `doctor`
  e a falha do passo mostram o erro.
- [O instalador do Laravel editaria o rc do shell] → Desligado com
  `LARAVEL_CLI_NO_MODIFY_PATH=1`. Quem rodar o instalador fora do kanivet-cli tem o
  rc editado, mas a linha do kanivet-cli continua idempotente.
- [O instalador do herdr-app instala o herdr-core (`hc`) sem o usuário escolher] →
  É declarado na nota do item. Não há item `herdr-core` no catálogo com que colidir.
- [Os itens `herdr-app` e `terminal-browser` aumentam a lista da categoria `terminal`] → Regenerar os goldens
  da TUI que a mostram.

## Migration Plan

Só adiciona itens. Nada muda para quem já usa o kanivet-cli até escolher um dos
cinco. Para reverter, basta remover os YAML.
