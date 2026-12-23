---
change: catalog-ai-git-clis
created: 2026-12-22
depends_on: []
issues: []
alerts: []
---

# Intent: CLIs do Gitea e do GitLab no catálogo

## Pedido original

> adicione a lista de instalações o claude code, codex e opencode
> gh, client do gitea e gitlab , openspec

## Atualização (2026-12-23)

Ao rebasear no master, os itens `claude-code`, `codex`, `opencode` e `openspec`
já existiam (changes `add-new-packages` e `add-ai-agent-tools`, arquivadas), na
categoria `ai-agents`, e o `gh` também. O escopo desta change ficou só com o que
faltava: `tea` (Gitea) e `glab` (GitLab).

## Problema

O catálogo já tem o CLI do GitHub (`gh`) e os agentes de IA, mas não os CLIs dos
outros forges que o usuário usa, Gitea e GitLab: quem trabalha com eles ainda
instala à mão.

## Objetivo

Poder escolher e instalar o `tea` (Gitea) e o `glab` (GitLab) pelo kanivet-cli,
no macOS e no Linux, ao lado do `gh`, como qualquer outro item do catálogo.

## Fora de escopo

- Login/autenticação nas ferramentas (`claude login`, `gh auth login`, `tea login`,
  `glab auth login` etc.): o kanivet só instala.
- Configurações (arquivos de config, chaves de API, MCP servers, settings dos agentes).
- Windows.

## Critérios de sucesso

- `tea` e `glab` aparecem na categoria `git`, com nome, descrição e nota em en e
  pt-BR; os agentes de IA e o `gh` continuam como estão.
- `kanivet-cli catalog lint` passa.
- Cada item é detectado quando já instalado (mostra a versão) e instala no macOS e
  no Linux por um método que já existe no kanivet (brew, mise, script).
- Os testes existentes (incluindo goldens da TUI, se mudarem) continuam passando.

## Premissas e restrições

- O `gh`, os agentes de IA e o OpenSpec já existem no catálogo: nada muda neles.
- "Client do gitea" = `tea` (CLI oficial do Gitea); "client do gitlab" = `glab`
  (CLI oficial do GitLab). Ambos ficam na categoria `git`, ao lado do `gh`.
- Nenhum item novo entra em perfis existentes, a não ser que o design justifique.
