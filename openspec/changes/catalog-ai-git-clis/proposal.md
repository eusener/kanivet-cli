# Proposal

## Why

O catálogo já oferece o CLI do GitHub (`gh`), mas não os CLIs oficiais do Gitea
(`tea`) e do GitLab (`glab`). Quem trabalha com esses forges ainda os instala à
mão numa máquina nova.

Os outros itens do pedido original (Claude Code, Codex, opencode, OpenSpec e `gh`)
já estão no catálogo, entregues pelas changes `add-new-packages` e
`add-ai-agent-tools`. Esta change não mexe neles.

## What Changes

- Item `tea` (CLI do Gitea) na categoria `git`: Homebrew no macOS; no Linux, o
  binário oficial de `dl.gitea.com`, conferido pelo `.sha256` publicado e
  instalado em `~/.local/bin`, sem sudo.
- Item `glab` (CLI do GitLab) na categoria `git`: Homebrew no macOS; no Linux, a
  release do GitLab pelo mise (`gitlab:gitlab-org/cli`).
- Os dois têm nota com o comando de login (`tea login add`, `glab auth login`).
- A descrição da categoria `git` passa a citar os CLIs de forge (GitHub, GitLab,
  Gitea).
- Nenhum perfil muda.

Fora de escopo: login e configuração das ferramentas, Windows.

## Capabilities

### New Capabilities

(nenhuma)

### Modified Capabilities

- `catalog-packages`: novos requisitos para os itens `tea` e `glab` (categoria,
  instalação, detecção) e para mantê-los fora dos perfis.

## Impact

- `catalog/items/tea.yaml` e `catalog/items/glab.yaml`: novos.
- `catalog/categories/git.yaml`: descrição.
- `internal/catalog/forges_test.go` (novo) e `moreItems` em
  `internal/catalog/embedded_test.go`.
- `README.md`: tabela de itens fora dos perfis.
- Sem código Go novo: só backends existentes (`brew`, `mise`, `script`).
