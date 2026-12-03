---
change: add-ai-agent-tools
created: 2026-12-02
depends_on: []
---

# Intent: Agentes de IA no catálogo

## Pedido original

> Use a skill openspec-propose para propor uma nova change: adicione opçoes de instalaçao do opencode,  claude code, codex e openspec e speckit , me entreviste em caso de duvidas

Na entrevista (2026-12-02), perguntado em que página do wizard a nova categoria entraria:

> redesenha toda interface para fazer mais sentido

Esclarecido em seguida: reagrupar as páginas do wizard (6 páginas, com uma só para agentes de IA), sem mudar layout nem visual das telas.

## Problema

Quem monta a máquina com o kanivet-cli não consegue instalar pelo catálogo os agentes de código com IA que usa no dia a dia (Claude Code, Codex, opencode) nem o Spec Kit; tem de procurar e rodar cada instalador à mão. O OpenSpec já está no catálogo, mas perdido na categoria "Dados e APIs", longe de onde alguém procuraria uma ferramenta de agentes.

## Objetivo

O usuário escolhe Claude Code, Codex, opencode, OpenSpec e Spec Kit num só lugar do catálogo, e o kanivet-cli instala, detecta e atualiza cada um no macOS e no Linux; as páginas do wizard passam a agrupar as categorias por tema, com uma página para os agentes de IA.

## Fora de escopo

- Configurar os agentes: login, chaves de API, `CLAUDE.md`/`AGENTS.md`, MCP, skills ou plugins.
- Rodar `openspec init` ou `specify init` em projetos.
- Apps desktop dos agentes (Claude Desktop, ChatGPT/Codex app, opencode desktop).
- Outros agentes (Gemini CLI, Copilot CLI, Aider, Cursor etc.).
- Incluir qualquer um desses itens nos perfis existentes.
- Windows.
- Mudar layout, navegação ou visual das telas da TUI (só o agrupamento das categorias em páginas muda).

## Critérios de sucesso

- `kanivet-cli list` mostra uma categoria de agentes de IA com `claude-code`, `codex`, `opencode`, `openspec` e `spec-kit`, com textos em en e pt-BR.
- Cada um dos cinco instala pelo plano no macOS (arm64 e amd64) e no Linux (amd64 e arm64), sem exigir Node.
- `kanivet-cli status` mostra cada um como instalado, com a versão, logo depois da instalação, e reconhece instalações feitas fora do kanivet-cli.
- Os instaladores não editam `.bashrc`, `.zshrc`, `.profile` nem afins; o PATH vem do init de shell do kanivet-cli.
- O wizard tem 6 páginas: Terminal e shell; Linha de comando; Editores; Agentes de IA; Linguagens; Dados e infraestrutura. Toda categoria do catálogo (fora `managers`) está em alguma página.
- Nenhum perfil muda.

## Premissas e restrições

- Decidido na entrevista: categoria nova de agentes de IA, não exclusiva; o item `openspec` existente muda para ela sem mudar instalação nem detecção.
- Decidido na entrevista: instalação nativa, sem Node: Homebrew no macOS e instalador oficial ou binário de release no Linux.
- Decidido na entrevista: Spec Kit sempre na versão mais recente, sem fixar release.
- O Spec Kit é uma ferramenta Python e depende do uv (item `uv` do catálogo).
- Os agentes têm atualizador próprio; o kanivet-cli não precisa desligá-lo.
- Não há Mac nem máquina arm64 disponível: macOS e Linux arm64 são verificados por testes de unidade e pela existência dos pacotes/assets de cada arquitetura; a instalação real é verificada só em Linux amd64.
- Consequência aceita do reagrupamento: a ordem das categorias em `kanivet-cli list` e nas abas do painel passa a seguir a das páginas do wizard.
- Atualizar segue o modelo atual do kanivet-cli: `kanivet-cli update` atualiza o que ele instalou; itens instalados por fora não são tocados.
