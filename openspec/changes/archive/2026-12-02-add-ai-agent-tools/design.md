# Design

## Context

O catálogo é declarativo: cada item é um YAML em `catalog/items/`, cada categoria
um YAML em `catalog/categories/`, e `catalog/catalog.yaml` lista as categorias na
ordem em que `kanivet-cli list` e as abas do painel as mostram (`Category.Order`).
Os backends existentes cobrem os quatro itens novos: `brew` (inclusive `cask:`),
`mise` (inclusive `aqua:`) e `script` (instalador baixado com `args`, ou comando
`inline`). O `jupyter` já é instalado com `uv tool install` por `script` inline, e o
`laravel-rust` já põe um diretório próprio no PATH pelo init de shell.

O wizard da TUI não lê páginas do catálogo: elas estão fixas em `categoryPages`
(`internal/tui/categories.go`), com títulos em `tui.page.1..5`
(`internal/i18n/messages.go`). O contador "CATEGORY n OF m" e a volta da revisão
usam `len(categoryPages)`. O teste `TestEveryCategoryHasWizardPage` falha se uma
categoria (fora `managers`) não tiver página.

O `openspec` já instala sem Node: fórmula `openspec` do Homebrew no macOS e
instalador standalone `https://openspec.dev/cli/install.sh` no Linux (requisitos
"Instalação do openspec" e "Detecção do openspec" em
`openspec/specs/catalog-packages/spec.md`, que esta change não altera).

Atualização e instalação externa já funcionam assim no planner
(`internal/plan/plan.go`): `kanivet-cli update [item...]` gera um passo
`update:<id>` só para itens instalados pelo kanivet-cli (`owned`), chamando o
`Update` do backend escolhido; item externo ganha o aviso `warn.not_owned`. O
`Update` do `script` é o próprio `Install` (roda o instalador de novo), o do
`brew` é `brew upgrade` e o do `mise` atualiza a ferramenta. Só `brew` e `mise`
sabem dizer a versão mais nova (`Latest`), então só eles marcam um item como
desatualizado no `status`; itens `script` atualizam quando o usuário pede
`update`, como o `herdr`, o `openspec` e o `terminal-browser` hoje. Itens
detectados como externos não ganham passo de instalação (`willInstall`). Os
backends `mise` e `brew` puxam os itens `mise` e `homebrew` como dependência
implícita (`implicitDeps`), sem `depends_on` no YAML.

Depois de instalar, o kanivet-cli detecta de novo no mesmo processo, com o PATH
acrescido de `~/.local/bin`, dos shims do mise, de `~/.cargo/bin` e do Homebrew
(`withToolPaths`), mas não de `~/.opencode/bin`.

Os instaladores oficiais foram lidos nesta proposta (2026-12-02):

- `claude.ai/install.sh`: baixa o binário nativo (glibc ou musl, x64 ou arm64),
  confere o checksum e roda `claude install`, que põe o launcher em
  `~/.local/bin/claude`. Não lê `/dev/tty` nem edita rc.
- `chatgpt.com/codex/install.sh`: instala em `~/.local/bin`, mas acrescenta um
  bloco de PATH em `.zshrc`/`.bashrc`/`.profile` e pode perguntar via `/dev/tty`.
- `opencode.ai/v2/install`: instala em `~/.opencode/bin` e edita os rc do shell,
  a menos que receba `--no-modify-path`. Não pergunta nada.
- Spec Kit: o README atual manda `uv tool install specify-cli`; o pacote
  `specify-cli` do PyPI acompanha as releases do repositório `github/spec-kit`
  (as duas estão em 1.4.7). `specify --version` imprime `specify <versão>`.

No Homebrew: cask `claude-code` (2.1.331), cask `codex` (0.173.0) e fórmula do
core `opencode` (2.4.3). No mise: `aqua:openai/codex` existe e lista versões.

## Goals / Non-Goals

**Goals:**
- Itens novos só em YAML, sem backend novo.
- Nenhum instalador edita rc do usuário; o PATH vem do init do kanivet-cli ou de
  diretórios que ele já põe no PATH.
- Reagrupar as páginas mudando só os dados das páginas e seus títulos, sem tocar
  no layout das telas.

**Non-Goals:**
- Desligar o atualizador automático dos agentes.
- Desinstalação pelos métodos `script` (segue manual, com o aviso do planner).
- Fixar SHA256 dos instaladores: mudam a cada release, como os do `herdr` e do
  `terminal-browser`.
- Ler as páginas do wizard do catálogo (YAML). Ficam em Go, como hoje.

## Decisions

### Categoria `ai-agents` não exclusiva

Os agentes convivem (o usuário costuma ter mais de um), então `exclusive: false`.
O `openspec` muda só o campo `category`.

### claude-code: cask no macOS, instalador nativo no Linux

macOS: `brew` com `cask:claude-code`. O cask é o canal estável e o `update` do
kanivet-cli o enxerga pelo `brew outdated`. Linux: `script` com
`url: https://claude.ai/install.sh`, sem `args` (canal padrão). O binário fica em
`~/.local/bin`, que o init de shell e `withToolPaths` já cobrem.

Alternativas: o instalador nativo também no macOS (se atualiza sozinho, mas foge
do padrão do catálogo, que usa Homebrew no macOS); npm (exige Node 22+, recusado
na entrevista); `aqua:anthropics/claude-code` no mise (funciona, mas a Anthropic
recomenda o instalador nativo, que traz o atualizador próprio).

Detecção: `claude --version`, `version_regex: '([\d]+\.[\d]+\.[\d]+)'`.

### codex: cask no macOS, `aqua:openai/codex` pelo mise no Linux

O instalador oficial edita rc e pode perguntar no terminal, o que contraria o
requisito. O binário de release (musl, x86_64 e aarch64) pelo mise não faz nada
disso, e atualiza com o `update` do mise, como o `uv` e o `ruff`. macOS: `brew` com
`cask:codex`.

Alternativa: instalador oficial com `CODEX_NON_INTERACTIVE=1` e
`CODEX_INSTALL_DIR`. Ainda edita rc (não há opção para desligar), por isso ficou
fora.

Detecção: `codex --version` (`codex-cli 0.173.0`), mesmo regex genérico.

### opencode: fórmula do core no Apple silicon, instalador oficial no resto, com PATH próprio

macOS Apple silicon: `brew` com `package: opencode` e `when: {os: macos, arch: arm64}`.
A fórmula só tem bottles para `arm64_*` e Linux (conferido na tarefa 6.3); no Mac
Intel o Homebrew compilaria do fonte (bun, rust e zig@0.16). Por isso o Mac Intel cai
no mesmo `script` do Linux, que tem build `darwin-x64`; a linha de PATH do init vale
nos dois sistemas. A fórmula do core está em 2.x; o tap
`anomalyco/tap/opencode-v2` é atualizado com mais frequência, mas um nome com tap
complica o casamento com o `brew outdated` e foge do padrão do catálogo.

Linux: `script` com `url: https://opencode.ai/v2/install` e
`args: [--no-modify-path]`. Como `~/.opencode/bin` não está no PATH, o item ganha
`shell.init.any` com a mesma linha protegida do `laravel-rust`
(`[ -d "$HOME/.opencode/bin" ] && case ":$PATH:" in ...`) e `shell.guard: sh`.

Detecção: `"$HOME/.opencode/bin/opencode" --version 2>/dev/null || opencode --version`.
O primeiro ramo acha o binário na mesma execução da instalação; o segundo acha
instalações por Homebrew, pacman, mise ou npm. A precedência de `~/.opencode/bin`
é a mesma que o init de shell dá a esse diretório (ele vai para a frente do PATH),
então o `status` mostra a cópia que o usuário de fato executa. Se essa cópia
existir mas falhar, o `||` cai para a do PATH.

Alternativa: `aqua:anomalyco/opencode` pelo mise, que dispensa a linha de PATH.
Ficou fora porque o registro do mise só passou a ter o `opencode` em versões
recentes (2026.10.9+) e o instalador oficial é o caminho documentado pelo projeto.
Também não se mexe em `withToolPaths` (Go) por um item só.

### spec-kit: `uv tool install --upgrade specify-cli`

`script` inline `uv tool install --upgrade specify-cli`, com `depends_on: [uv]`,
como o `jupyter`. O `--upgrade` faz o mesmo comando servir para instalar e
atualizar, porque o backend `script` usa `Install` também em `Update`. O comando
`specify` vai para `~/.local/bin`, já coberto pelo PATH. O uv baixa um Python 3.11+
gerenciado se não houver um no sistema, então o item não depende de `python`.

Fonte do pacote: o PyPI em vez de `git+https://github.com/github/spec-kit.git`.
Na entrevista a escolha foi "sempre a última versão, sem fixar"; o PyPI entrega a
última release publicada e é o método que o README atual recomenda. O git
entregaria o branch padrão, que pode ter código ainda não lançado.

Detecção: `specify --version`, `version_regex: 'specify v?([\d]+\.[\d]+\.[\d]+)'`.
O prefixo `specify` no regex evita contar como instalado outro comando
`specify` sem relação.

### Páginas do wizard

`categoryPages` passa a ter seis entradas, na ordem da spec `wizard-pages`, e
`pageTitle` lê `tui.page.1..6`, com os títulos novos em en e pt-BR (a página 2
deixa de ser "Tools"/"Ferramentas" e a 5 de ser "Containers"). `pageTitle`
continua um `switch` com chaves literais, agora com seis casos: o teste
`TestAllUsedKeysExist` (`internal/i18n/coverage_test.go`) só enxerga chaves
literais em `i18n.T("...")`, e montar a chave com `fmt.Sprintf` tiraria os títulos
dessa checagem. O comentário "as 5 páginas" é corrigido.

O resto da TUI já usa `len(categoryPages)`. A trilha de passos (`Trail`, 5 passos:
boas-vindas, perfil, itens, revisão, instalação) não conta páginas de categoria e
não muda.

### Ordem em `catalog.yaml`

`categories:` passa a seguir as páginas: terminal, shell, replacements,
navigation, git, editors, lsp, neovim, ai-agents, languages, php-local,
python-data, data-apis, container-engine, containers, managers. Muda a ordem de
`kanivet-cli list` e das abas do painel, nada mais: `Order` só é usado para
ordenar a listagem.

## Risks / Trade-offs

- [O `--version` dos agentes muda de formato] → os regex pegam o primeiro
  `x.y.z`, o que resiste a prefixos e sufixos; os testes fixam os formatos atuais.
- [Instaladores oficiais mudam de URL ou de opções (o opencode já foi para `/v2/`)]
  → os testes conferem a URL e o `--no-modify-path` no comando gerado; quebra de
  URL aparece no `doctor`/instalação, e corrigir é editar um YAML.
- [A fórmula `opencode` do core atrasa em relação ao tap] → aceito; a versão do
  core já é 2.x e o `update` a acompanha.
- [O cask do Claude Code não se atualiza sozinho] → o `update` do kanivet-cli
  cobre; a nota fala da atualização automática só no instalador nativo.
- [O usuário já tem `claude` ou `codex` instalados pelo npm] → aparecem como
  instalação externa, como o `openspec` pelo npm; o kanivet-cli não reinstala.
- [`specify` já instalado pelo pipx] → é detectado como externo: o plano não o
  instala e o `update` não roda `uv tool install` (só avisa). Só haveria duas
  cópias se o usuário instalasse pelo pipx depois do kanivet-cli.
- [Download do instalador falha ou vem incompleto] → o `script` roda com
  `curl -fsSL` para um arquivo temporário e só executa se o download der certo;
  qualquer saída diferente de zero falha o passo, como nos demais itens `script`.
  A detecção depois da instalação confirma o resultado.
- [Sem Mac nem máquina arm64 para testar] → aceito como limite desta change:
  macOS e Linux arm64 são cobertos por testes de unidade da escolha de método e por
  uma conferência de que os pacotes e assets existem para cada arquitetura
  (API do Homebrew, assets do release `openai/codex`, ramos de arquitetura dos
  instaladores, lidos nesta proposta). A instalação real roda só em Linux amd64.
- [Uma aba a mais no painel estoura terminais estreitos] → o painel já tem 15 abas
  e o golden do painel é revisado na regeneração; uma aba a mais que quebre a
  linha conta como bug.
- [Goldens da TUI mudam bastante (contador 1 OF 6, abas do painel, página 2)] →
  regenerar e revisar o diff de cada golden, conferindo que só mudaram textos de
  página, contagens e ordem de abas.

## Migration Plan

Nada a migrar: estado salvo guarda IDs de itens, não páginas nem categorias. Quem
tinha o `openspec` instalado continua com ele; ele só aparece em outra categoria.
Reverter é reverter o commit.
