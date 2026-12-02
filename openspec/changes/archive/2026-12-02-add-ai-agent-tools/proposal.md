# Proposal

## Why

Claude Code, Codex, opencode e Spec Kit, as ferramentas de agentes de código que o
usuário usa todo dia, ainda são instaladas à mão, fora do plano, do `status` e do
`update` do kanivet-cli. O OpenSpec já está no catálogo, mas na categoria "Dados e
APIs", onde ninguém procura um agente. Juntar os cinco numa categoria própria pede
também que o wizard da TUI ganhe uma página para ela, e as páginas atuais já
misturam temas ("Ferramentas" junta git com JSON e HTTP; "Containers" não tem lugar
para dados).

## What Changes

- Nova categoria `ai-agents` ("AI agents" / "Agentes de IA"), não exclusiva.
- Novo item `claude-code`: Claude Code.
  - macOS: cask `claude-code` do Homebrew.
  - Linux: instalador nativo oficial `https://claude.ai/install.sh`, que põe o
    comando em `~/.local/bin`.
- Novo item `codex`: Codex CLI, da OpenAI.
  - macOS: cask `codex` do Homebrew.
  - Linux: binário de release do GitHub pelo mise (`aqua:openai/codex`), em vez do
    instalador oficial, que edita o rc do shell e faz perguntas.
- Novo item `opencode`: opencode.
  - macOS Apple silicon: fórmula `opencode` do Homebrew.
  - Linux e macOS Intel: instalador oficial `https://opencode.ai/v2/install` com
    `--no-modify-path`; o init de shell do kanivet-cli põe `~/.opencode/bin` no PATH.
- Novo item `spec-kit`: o CLI `specify` do GitHub Spec Kit, instalado como
  ferramenta do uv (`specify-cli` do PyPI, sempre a última versão). Depende do item
  `uv`.
- O item `openspec` muda da categoria `data-apis` para `ai-agents`; instalação,
  detecção e nota ficam iguais.
- Nenhum dos cinco exige Node, e nenhum instalador edita `.bashrc`, `.zshrc` ou
  `.profile`.
- O wizard da TUI passa de 5 para 6 páginas de categorias:
  1. Terminal e shell: `terminal`, `shell`
  2. Linha de comando: `replacements`, `navigation`, `git`
  3. Editores: `editors`, `lsp`, `neovim`
  4. Agentes de IA: `ai-agents`
  5. Linguagens: `languages`, `php-local`, `python-data`
  6. Dados e infraestrutura: `data-apis`, `container-engine`, `containers`
- A ordem das categorias em `catalog.yaml` passa a seguir a ordem das páginas, para
  `kanivet-cli list` e o painel mostrarem a mesma organização.
- Nenhum perfil muda.
- README: tabela de itens fora de perfil e descrição das páginas.

## Capabilities

### New Capabilities

- `wizard-pages`: como o wizard da TUI agrupa as categorias do catálogo em páginas,
  com título e ordem, e a regra de que toda categoria visível tem página.

### Modified Capabilities

- `catalog-packages`: requisitos novos para `claude-code`, `codex`, `opencode` e
  `spec-kit` e para a categoria `ai-agents`; o requisito "Item openspec" muda de
  categoria; "Perfis inalterados" passa a cobrir os itens novos.

## Impact

- `catalog/categories/ai-agents.yaml` (novo) e `catalog/catalog.yaml` (categoria
  nova e ordem).
- `catalog/items/`: `claude-code.yaml`, `codex.yaml`, `opencode.yaml`,
  `spec-kit.yaml` (novos) e `openspec.yaml` (categoria).
- `internal/tui/categories.go`: páginas e títulos; `internal/i18n/messages.go`:
  títulos das páginas em en e pt-BR.
- Testes: `internal/catalog/embedded_test.go`, `internal/shellinit` (linha do
  `~/.opencode/bin`), `internal/tui/wizard_test.go` e goldens da TUI que mostram o
  contador de páginas, a página 2 ou a contagem de itens.
- `README.md`.
- Nenhum backend novo.
- Dependências externas: Homebrew (`claude-code`, `codex`, `opencode`),
  claude.ai/install.sh, opencode.ai/v2/install, releases do GitHub de openai/codex
  (via aqua no mise) e o pacote `specify-cli` do PyPI.
