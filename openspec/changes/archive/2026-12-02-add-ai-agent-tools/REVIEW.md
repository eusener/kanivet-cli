---
change: add-ai-agent-tools
---

# Revisão elephant-goldfish

## Rodada 1 · 2026-12-02

Três goldfish (intenção, lacunas e riscos, executabilidade). Nenhuma pergunta bloqueante; perguntas repetidas entre lentes foram unidas.

- [x] **[importante]** (INTENT.md, tasks.md) Quem prova que os cinco itens instalam em macOS arm64/amd64 e Linux arm64/amd64, se as verificações reais rodam só em Linux amd64 e não se confere se os casks e os assets arm64 existem?
  - Elephant: não há Mac nem máquina arm64 disponível; isso é limite aceito. Ficou escrito como premissa no `INTENT.md` e como risco no `design.md`. Os testes de unidade passam a cobrir as quatro combinações (2.2, 3.2, 4.2), e a nova tarefa 6.3 confere pela API do Homebrew, pelo release do `openai/codex` e pela leitura dos instaladores que existe pacote/asset para cada arquitetura, marcando o item como indisponível onde faltar.
- [x] **[importante]** (spec catalog-packages, tasks.md) Onde estão o requisito e as tarefas de atualização de `claude-code`, `codex` e `opencode`? O `update` faz algo útil para itens `script`?
  - Elephant: sim. `kanivet-cli update [item]` gera `update:<id>` para itens instalados pelo kanivet-cli chamando o `Update` do backend; no `script` ele roda o instalador de novo. Só `brew`/`mise` marcam "desatualizado" no `status`. Artefatos atualizados: requisito novo "Atualização dos agentes de IA" na spec, seção de contexto no `design.md` e testes na tarefa 6.1, mais `kv update spec-kit` na 5.3.
- [x] **[importante]** (spec catalog-packages) Como ficam as instalações externas (npm, pipx) no install e no update? `--upgrade` cria uma segunda cópia do `specify`?
  - Elephant: um item detectado como externo não ganha passo de instalação (`willInstall`) nem de atualização (`owned`), só o aviso `warn.not_owned`; então o kanivet-cli nunca roda `uv tool install` sobre um `specify` do pipx. Requisito novo "Agentes instalados por fora", risco corrigido no `design.md` e tarefa 6.2.
- [x] **[importante]** (design.md, spec "Detecção do opencode") Com duas cópias do opencode, ou com a de `~/.opencode/bin` quebrada, qual versão o `status` mostra?
  - Elephant: a de `~/.opencode/bin` tem precedência, a mesma que o init de shell dá a ela no PATH (o que o usuário executa); se ela falhar, vale a do PATH. Escrito no requisito (com cenário "Duas cópias"), no `design.md` e nos casos (c) e (d) da tarefa 4.2.
- [x] **[importante]** (INTENT.md, tasks.md) A verificação de rc cobre `.bash_profile`, `.zprofile`, fish e o `spec-kit`?
  - Elephant: agora sim. As convenções do `tasks.md` definem "rc do usuário" com os sete arquivos, e a verificação entrou também no `spec-kit` (5.3). No macOS, cask e fórmula do Homebrew não editam rc; não há máquina para conferir (premissa de plataforma).
- [x] **[importante]** (spec "Itens de agentes sem Node", tasks.md 7.1) "Sem Node" só é testado no Linux, e como o `openspec` evita Node?
  - Elephant: cenário de macOS acrescentado à spec e à 7.1/5.2. O `openspec` já instala por fórmula do Homebrew e instalador standalone, conforme os requisitos "Instalação do openspec"/"Detecção do openspec" da spec principal, que não mudam; o `design.md` agora aponta para eles e a 1.2 exige que o `TestOpenSpec` siga passando sem alteração.
- [x] **[importante]** (tasks.md 1.1 vs 6.1) A página provisória deixa a TUI quebrada no meio do caminho; quando cada grupo terminou?
  - Elephant: a página provisória saiu. As páginas do wizard e os goldens passaram para o grupo 1 (1.3 a 1.5), e cada grupo agora termina com `go test ./...` verde.
- [x] **[importante]** (tasks.md 2.3, 3.3, 4.4) `kv install --yes` existe? O container tem curl, mise e uv?
  - Elephant: `install` e `update` aceitam `--yes` (`internal/cli/install.go`). As convenções do `tasks.md` agora descrevem o container (curl, ca-certificates, git) e dizem que o mise e o uv entram pelo plano; 3.3 e 5.3 conferem isso.
- [x] **[importante]** (design.md) Sem `depends_on: [mise]`, o `codex` falha num Linux limpo?
  - Elephant: não; o planner puxa o item `mise` como dependência implícita do backend `mise` (`implicitDeps`). Escrito no `design.md`, na 3.1, e testado na 3.2 (`install:mise` antes de `install:codex`).
- [x] **[importante]** (design.md) O uv recém-instalado está no PATH quando o `spec-kit` roda?
  - Elephant: sim; no Linux o uv vem do mise (shims em `withToolPaths`) e no macOS do Homebrew (também em `withToolPaths`). A 5.3 agora roda num container sem uv, de ponta a ponta.
- [x] **[importante]** (tasks.md) Nada confere os regex contra as saídas reais de `claude --version` e `codex --version`.
  - Elephant: as convenções exigem colar a saída real de `--version` e a versão do `status` em cada tarefa manual, e as duas têm de bater.
- [x] **[importante]** (design.md) O que acontece se o download do instalador falhar?
  - Elephant: o backend `script` baixa com `curl -fsSL` para arquivo temporário e só executa se o download der certo; saída diferente de zero falha o passo. Registrado nos riscos do `design.md`; é o comportamento de todos os itens `script`.
- [x] **[menor]** (spec wizard-pages, tasks.md) O texto exato do contador não está escrito.
  - Elephant: o cenário agora cita "category 1 of 6" / "categoria 1 de 6" (chave `tui.list.sub`), e a 1.4 testa o texto em pt-BR.
- [x] **[menor]** (INTENT.md) A mudança na ordem das abas do painel e do `list` é escopo extra.
  - Elephant: é consequência aceita do reagrupamento; registrada como premissa no `INTENT.md`.
- [x] **[menor]** (tasks.md 6.4) Uma aba a mais pode estourar terminais estreitos.
  - Elephant: a 1.5 manda conferir no golden do painel que as 16 abas não quebram a linha; quebra conta como bug (risco no `design.md`).
- [x] **[menor]** (tasks.md) Nada verifica que o `openspec` mantém instalação e detecção.
  - Elephant: a 1.2 exige o `TestOpenSpec` existente passando sem alteração.
- [x] **[menor]** (design.md) macOS e Linux podem ter majors diferentes do opencode.
  - Elephant: não procede hoje: a fórmula do core e o `/v2/install` estão ambos em 2.x (2.4.3); o `update` acompanha cada canal.
