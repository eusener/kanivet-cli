# Tasks

Convenções:
- Testes automatizados vão em `internal/catalog/embedded_test.go`, com as
  plataformas de teste dele (`linuxSystemd`, `macARM`) e cópias alteradas (`Arch`,
  `OS`), e com os helpers que já existem (`chosen`, `unsupported`, `planWith`,
  `hasStep`, `detectWith`). Cada item novo entra em `moreItems`.
- Cada grupo termina com `go test ./...` verde. Nenhum grupo deixa teste
  quebrado para o seguinte.
- Verificações manuais rodam nesta máquina (Arch/Omarchy, amd64, pacman) ou num
  container preparado assim: `CGO_ENABLED=0 go build -o /tmp/kv ./cmd/kanivet-cli`;
  `podman run --rm -it -v /tmp/kv:/usr/local/bin/kv:ro ubuntu:24.04`; dentro dele,
  `apt-get update && apt-get install -y curl ca-certificates git`. O mise e o uv
  não são pré-instalados: entram pelo plano (dependência implícita do backend
  `mise` e `depends_on` do `spec-kit`). O subcomando `kv install <item> --yes` já
  existe e foi usado na change add-new-packages.
- "rc do usuário" nas verificações são `~/.bashrc`, `~/.bash_profile`, `~/.profile`,
  `~/.zshrc`, `~/.zprofile`, `~/.zshenv` e `~/.config/fish/config.fish`: crie os
  que faltarem vazios e compare `md5sum` antes e depois.
- Ao marcar uma tarefa manual, cole logo abaixo dela, em uma ou duas linhas, a
  saída que comprova o resultado, incluindo a saída real de `<comando> --version`
  e a versão que o `status` mostra (as duas têm de bater). Sem rede, a tarefa fica
  aberta.

## 1. Categoria ai-agents, openspec e páginas do wizard

- [x] 1.1 Criar `catalog/categories/ai-agents.yaml` (`id: ai-agents`, nome "AI agents"/"Agentes de IA", descrição en/pt-BR, `exclusive: false`) e reescrever `categories:` de `catalog/catalog.yaml` na ordem do design (terminal, shell, replacements, navigation, git, editors, lsp, neovim, ai-agents, languages, php-local, python-data, data-apis, container-engine, containers, managers). Teste em `embedded_test.go` que fixa essa ordem em `Categories`. Verificar com `go test ./internal/catalog/...`
- [x] 1.2 Mudar `catalog/items/openspec.yaml` para `category: ai-agents`, sem tocar no resto. Teste novo: a categoria `ai-agents` existe, não é exclusiva e contém `openspec`, que não está em `data-apis`. O `TestOpenSpec` existente (brew no macOS, instalador standalone no Linux, sem Node, versão `1.17.0`) tem de seguir passando sem alteração. Verificar com `go test ./internal/catalog/...`
- [x] 1.3 Em `internal/tui/categories.go`, trocar `categoryPages` pelas seis páginas da spec `wizard-pages`, estender `pageTitle` para seis casos com chaves literais `tui.page.1..6` e corrigir o comentário das "5 páginas". Em `internal/i18n/messages.go`, títulos en/pt-BR: "Terminal and shell"/"Terminal e shell", "Command line"/"Linha de comando", "Editors"/"Editores", "AI agents"/"Agentes de IA", "Languages"/"Linguagens", "Data and infrastructure"/"Dados e infraestrutura". Verificar com `go test ./internal/i18n/...` (`TestAllUsedKeysExist`)
- [x] 1.4 Testes em `internal/tui/selection_test.go`: um que fixa as seis páginas e a ordem das categorias de cada uma; e `TestEveryCategoryHasWizardPage` endurecido para exigir uma e só uma página por categoria (fora `managers`). Em `internal/tui/wizard_test.go`: trocar a espera por "CATEGORY 1 OF 6"; em pt-BR, o subtítulo da primeira página contém "categoria 1 de 6" e a quarta página tem título "Agentes de IA"; em en, a sexta tem "Data and infrastructure". Confirmar que o teste de `review_test.go` (voltar da revisão leva a `len(categoryPages)-1`) segue passando. Verificar com `go test ./internal/tui/...` (goldens podem falhar; ver 1.5)
- [x] 1.5 Regenerar os goldens (`go test ./internal/tui/... -update`) e revisar `git diff internal/tui/testdata`: só podem mudar o contador de páginas ("OF 5" → "OF 6"), títulos de página, a ordem das abas do painel e a linha do `openspec`. No golden do painel, conferir que as 16 abas não quebram a linha. Qualquer outra diferença é bug. Fecha o grupo com `go test ./...` verde, sem `-update`
  - Só `categories.golden` mudou ("CATEGORY 1 OF 5" → "1 OF 6"). O painel não mudou: as abas já são cortadas com "…" (`Theme.Tabs`), então 16 abas não quebram a linha. `go test ./...` verde.

## 2. claude-code

- [x] 2.1 Criar `catalog/items/claude-code.yaml` conforme o design: categoria `ai-agents`, `platforms: [macos, linux]`, `homepage: https://claude.com/product/claude-code`, nome "Claude Code", descrição e nota en/pt-BR (login no primeiro `claude`; atualização automática no instalador nativo). Métodos: `brew` `cask:claude-code` `{os: macos}` e `script` `url: https://claude.ai/install.sh`. Detect `claude --version`, `version_regex: '([\d]+\.[\d]+\.[\d]+)'`. Verificar o lint com `go test ./internal/catalog/...`
- [x] 2.2 Testes: `chosen` dá `brew` com `--cask claude-code` em `macARM` e em macOS amd64, e `script` com `https://claude.ai/install.sh` em `linuxSystemd` e em Linux arm64 (`unsupported` vazio nos quatro); `detectWith` respondendo `2.1.331 (Claude Code)` dá versão `2.1.331`. Fecha com `go test ./...`
  - `TestClaudeCode` (macOS arm64/amd64 → cask; Linux amd64/arm64 → install.sh; versão 2.1.331): ok.
- [x] 2.3 No container, rodar `kv install claude-code --yes` e verificar que o `status` mostra `claude-code` instalado na mesma execução, com a versão de `claude --version`, e que os rc do usuário não mudaram
  - ubuntu:24.04 (usuário dev): `[ok] install:claude-code` (script); `status` → `claude-code installed 2.1.334`; `claude --version` → `2.1.334 (Claude Code)`; os sete rc com md5sum igual (sem passo de shell).

## 3. codex

- [x] 3.1 Criar `catalog/items/codex.yaml` conforme o design: categoria `ai-agents`, `platforms: [macos, linux]`, `homepage: https://developers.openai.com/codex/cli`, nome "Codex CLI", descrição e nota en/pt-BR (login com a conta do ChatGPT ou chave de API). Métodos: `brew` `cask:codex` `{os: macos}` e `mise` `aqua:openai/codex`. Sem `depends_on` (o mise entra como dependência implícita). Detect `codex --version`, `version_regex: '([\d]+\.[\d]+\.[\d]+)'`. Verificar o lint
- [x] 3.2 Testes: `chosen` dá `brew` com `--cask codex` em `macARM` e macOS amd64 e `mise` com `aqua:openai/codex` em `linuxSystemd` e Linux arm64; o plano só com `codex` numa máquina sem mise contém `install:mise` antes de `install:codex` e não contém `install:node`; `detectWith` respondendo `codex-cli 0.173.0` dá `0.173.0`. Fecha com `go test ./...`
  - `TestCodex` (cask nos dois Macs, `aqua:openai/codex` nos dois Linux, `install:mise` antes de `install:codex`, sem node, versão 0.173.0): ok.
- [x] 3.3 No container (sem mise), rodar `kv install codex --yes < /dev/null` e verificar que termina sem pedir nada, que o plano instalou o mise antes, que o `status` mostra `codex` instalado com a versão de `codex --version`, e que os rc do usuário não mudaram
  - ubuntu:24.04 sem mise, `< /dev/null`: plano `install:mise` → `install:codex` (`mise use -g aqua:openai/codex@latest`), sem perguntas, `[ok]`; `status` → `codex installed 0.172.0` (o mise segura a 0.173.0 por `minimum_release_age`); `codex --version` → `codex-cli 0.172.0`. Rc: só o `.bashrc` muda, com o bloco `# >>> kanivet-cli >>>` do passo `shell:all` (mesmo hash nos três containers com esse passo); nenhuma linha dos instaladores.

## 4. opencode

- [x] 4.1 Criar `catalog/items/opencode.yaml` conforme o design: categoria `ai-agents`, `platforms: [macos, linux]`, `homepage: https://opencode.ai`, nome "opencode", descrição e nota en/pt-BR (`opencode auth login`). Métodos: `brew` `opencode` `{os: macos}` e `script` `url: https://opencode.ai/v2/install` com `args: [--no-modify-path]`. `shell.guard: sh` e `shell.init.any` com a linha protegida que acrescenta `$HOME/.opencode/bin` ao PATH (mesma forma da do `laravel-rust`). Detect `"$HOME/.opencode/bin/opencode" --version 2>/dev/null || opencode --version`, `version_regex: '([\d]+\.[\d]+\.[\d]+)'`. Verificar o lint
- [x] 4.2 Testes em `embedded_test.go`: `chosen` dá `brew install opencode` em `macARM` e macOS amd64; em `linuxSystemd` e Linux arm64 dá `script` cujo comando contém `https://opencode.ai/v2/install` e `--no-modify-path`; `detectWith` respondendo `2.4.3` dá `2.4.3`. Teste do detect de verdade, como `TestLaravelRustDetectCommandFilters`, com `HOME` em `t.TempDir()` e scripts falsos: (a) só `~/.opencode/bin/opencode` imprimindo `2.4.3`, PATH sem `opencode` → sai 0 com `2.4.3`; (b) nenhum dos dois → sai diferente de zero; (c) `~/.opencode/bin/opencode` imprimindo `2.4.3` e um `opencode` no PATH imprimindo `2.3.0` → saída `2.4.3`; (d) `~/.opencode/bin/opencode` que sai com 1 e `opencode` no PATH imprimindo `2.3.0` → saída `2.3.0`. Verificar com `go test ./internal/catalog/...`
  - `TestOpencode` e `TestOpencodeDetectCommand` (casos a–d: 2.4.3 / falha / 2.4.3 / 2.3.0): ok.
- [x] 4.3 Em `internal/shellinit/shellinit_test.go`, teste como `TestLaravelRustPath`: o init gerado com `opencode` (zsh e bash) contém a linha de `$HOME/.opencode/bin` e a deixa uma só vez no PATH mesmo carregado duas vezes; gerado sem o item, não contém. Fecha com `go test ./...`
  - `TestOpencodePath` (zsh e bash: linha presente, uma vez só no PATH, `command -v opencode` → `~/.opencode/bin/opencode`; ausente sem o item): ok. `go test ./...` verde.
- [x] 4.4 No container, rodar `kv install opencode --yes` e verificar: `status` mostra `opencode` instalado na mesma execução, com a versão de `~/.opencode/bin/opencode --version`; os rc do usuário não mudaram; num `bash` novo carregando o init do kanivet-cli, `command -v opencode` dá `~/.opencode/bin/opencode`
  - ubuntu:24.04: `[ok] install:opencode`; `status` → `opencode installed 2.4.3`; `~/.opencode/bin/opencode --version` → `opencode v2.4.3`. `diff` do `.bashrc`: só o bloco do kanivet-cli; nenhum rc cita `opencode`. Num `bash -i` novo: `command -v opencode` → `/home/dev/.opencode/bin/opencode`.

## 5. spec-kit

- [x] 5.1 Criar `catalog/items/spec-kit.yaml` conforme o design: categoria `ai-agents`, `platforms: [macos, linux]`, `homepage: https://github.github.com/spec-kit/`, nome "Spec Kit", descrição e nota en/pt-BR (`specify init` dentro do projeto), `depends_on: [uv]`. Método `script` `inline: "uv tool install --upgrade specify-cli"`. Detect `specify --version`, `version_regex: 'specify v?([\d]+\.[\d]+\.[\d]+)'`. Verificar o lint
- [x] 5.2 Testes: o plano só com `spec-kit` numa máquina sem uv contém `install:uv` antes de `install:spec-kit` e não contém `install:node` (Linux e macOS); o comando de instalação contém `uv tool install --upgrade specify-cli`; `detectWith` respondendo `specify 1.4.7` dá `1.4.7`. Fecha com `go test ./...`
  - `TestSpecKit` (comando `uv tool install --upgrade specify-cli`; `install:uv` antes de `install:spec-kit` no Linux e no macOS, sem node; versão 1.4.7): ok.
- [x] 5.3 No container (sem uv), rodar `kv install spec-kit --yes` e verificar que o plano instala o uv antes, que o `status` mostra `spec-kit` instalado na mesma execução com a versão de `specify --version` igual à última do PyPI (`curl -fsSL https://pypi.org/pypi/specify-cli/json`), e que os rc do usuário não mudaram. Em seguida, rodar `kv update spec-kit --yes` e verificar que sai com 0 (o mesmo comando serve para instalar e atualizar). Se o formato de `specify --version` divergir, ajustar regex, spec e design
  - ubuntu:24.04 sem uv: plano `install:mise` → `install:uv` → `install:spec-kit`, `[ok]`; `status` → `spec-kit installed 1.4.7`, igual à última do PyPI (1.4.7); `specify --version` → `specify 1.4.7`. Rc: só o bloco do kanivet-cli. `kv update spec-kit --yes` → `[ok] update:spec-kit`, rc=0.

## 6. Atualização, instalação externa e plataformas

- [x] 6.1 Testes em `embedded_test.go` com o status simulado como instalado pelo kanivet-cli: `update codex` em `linuxSystemd` gera `update:codex` pelo backend `mise`; `update opencode` em `linuxSystemd` gera `update:opencode` cujo comando contém `https://opencode.ai/v2/install` e `--no-modify-path`; `update claude-code` em `macARM` gera `update:claude-code` pelo `brew` com o cask; `update spec-kit` gera um passo com `uv tool install --upgrade specify-cli`. Verificar com `go test ./internal/catalog/...` (ou no pacote de testes do planner, se os helpers de status simulado estiverem lá)
  - `TestAgentUpdates`: codex → mise `aqua:openai/codex`; opencode → install com `--no-modify-path`; claude-code macOS → `brew upgrade --cask`; claude-code Linux → install.sh; spec-kit → `uv tool install --upgrade`: ok.
- [x] 6.2 Testes com o status simulado como externo: selecionar `codex` não gera `install:codex`; `update spec-kit` não gera passo e o plano traz o aviso `warn.not_owned` para `spec-kit`. Fecha com `go test ./...`
  - `TestExternalAgentsLeftAlone`: codex externo sem install/update; `update spec-kit` externo sem passo e com o aviso `warn.not_owned`: ok. `go test ./...` verde.
- [x] 6.3 Conferir, sem instalar, que os pacotes existem para cada arquitetura e colar a evidência: `https://formulae.brew.sh/api/cask/claude-code.json` e `.../cask/codex.json` sem restrição a uma só arquitetura; `https://formulae.brew.sh/api/formula/opencode.json` com bottles arm64 e x86_64; o release mais recente de `openai/codex` (`gh release view --repo openai/codex`) com assets `x86_64-unknown-linux-musl` e `aarch64-unknown-linux-musl`; e os ramos x64/arm64 em `claude.ai/install.sh` e `opencode.ai/v2/install` (baixados para o scratchpad e lidos, sem executar). Se faltar alguma combinação, marcar o item como indisponível nela (`requires.arch`/`macos_arch`) e ajustar spec e design
  - Casks `claude-code` 2.1.331 e `codex` 0.173.0: URL arm64 por padrão e variação `darwin-x64`/`x86_64-apple-darwin` (ex.: `sequoia`), sem `depends_on` de arquitetura. Release `rust-v0.173.0` do `openai/codex`: `codex-x86_64-unknown-linux-musl.tar.gz` e `codex-aarch64-unknown-linux-musl.tar.gz`. `install.sh` do Claude: x64/arm64, glibc/musl, Rosetta → arm64. `opencode.ai/v2/install`: linux-x64/arm64 e darwin-x64/arm64, mais baseline e musl. **Faltou:** a fórmula `opencode` só tem bottles `arm64_*` e Linux, então no Mac Intel compilaria do fonte (bun, rust, zig). Em vez de deixar o item indisponível, o Mac Intel passa a usar o instalador oficial (`when: {os: macos, arch: arm64}` no brew). Spec, design, proposal e `TestOpencode` foram ajustados.

## 7. Perfis, README e integração

- [x] 7.1 Teste em `embedded_test.go`, como `TestProfilesSkipNewItems`, que falha se algum perfil citar `claude-code`, `codex`, `opencode` ou `spec-kit` em `Items`, `Exclusive`, `ExclusiveByOS` ou `Extras`; e teste que o plano com os cinco itens de `ai-agents` não contém `install:node` em `linuxSystemd` nem em `macARM`. Verificar com `go test ./internal/catalog/...`
  - `TestProfilesSkipNewItems` (`newItems` com os quatro novos) e `TestAgentsWithoutNode` (Linux, macOS arm64 e amd64: os cinco instalam, sem `install:node`): ok. Extra: `TestAgentTexts` (descrição e nota en/pt-BR, nota com o comando de cada um).
- [x] 7.2 README: na tabela de itens fora dos perfis, mudar a categoria do `openspec` para "Agentes de IA" e acrescentar `claude-code`, `codex`, `opencode` e `spec-kit` (com o método no Linux e a dependência do uv no Spec Kit); onde o README descreve as páginas/categorias do wizard, refletir as seis páginas. Verificar com `grep -c "claude-code\|codex\|opencode\|spec-kit\|Agentes de IA" README.md` e com `git diff README.md` (tabela de perfis igual)
  - README: parágrafo das seis páginas e tabela de itens fora dos perfis com os quatro novos e o `openspec` em "Agentes de IA". `grep -c`: claude-code 1, codex 1, opencode 1, spec-kit 1, "Agentes de IA" 6; tabela de perfis igual.
- [x] 7.3 Rodar `go test -race ./...` e `go vet ./...`: os dois passam
  - `go test -race ./...` e `go vet ./...`: ok.
- [x] 7.4 Rodar `kanivet-cli list` com `LANG=pt_BR.UTF-8` e `LANG=en_US.UTF-8` e verificar as categorias na ordem nova, com `ai-agents` contendo os cinco itens e descrições no idioma ativo. Abrir a TUI (`kanivet-cli`) em pt-BR, avançar pelas seis páginas e verificar os títulos, o subtítulo "categoria n de 6" e a página "Agentes de IA" com os cinco itens
  - `list` em pt-BR e en: categorias na ordem nova (terminal … neovim, ai-agents, languages … containers, managers), `ai-agents` com os cinco itens e descrições no idioma ativo. TUI (tmux, pt-BR, HOME temporário): "TERMINAL E SHELL / LINHA DE COMANDO / EDITORES / AGENTES DE IA / LINGUAGENS / DADOS E INFRAESTRUTURA", cada uma com "CATEGORIA n DE 6"; a página de agentes lista Claude Code, Codex CLI, opencode, OpenSpec e Spec Kit (nesta máquina, os quatro primeiros aparecem como EXTERNO), e depois da sexta vem "REVISE O PLANO".

## Workflow follow-up

- Arquivar a change depois do merge (`openspec-archive-change`), sincronizando as specs `catalog-packages` e `wizard-pages`.
