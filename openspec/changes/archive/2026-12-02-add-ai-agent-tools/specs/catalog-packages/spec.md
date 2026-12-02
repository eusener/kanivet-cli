# Spec Delta

## ADDED Requirements

### Requirement: Categoria ai-agents
O catálogo SHALL ter a categoria `ai-agents`, com nome "AI agents" em en e "Agentes de IA" em pt-BR e descrição nos dois idiomas, não exclusiva. Ela SHALL conter os itens `claude-code`, `codex`, `opencode`, `openspec` e `spec-kit`.

#### Scenario: Listada com os cinco itens
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** a categoria `ai-agents` aparece com `claude-code`, `codex`, `opencode`, `openspec` e `spec-kit`

#### Scenario: Vários itens marcados ao mesmo tempo
- **WHEN** o usuário marca `claude-code`, `codex` e `opencode` e monta o plano
- **THEN** o plano instala os três

### Requirement: Itens de agentes sem Node
A instalação de `claude-code`, `codex`, `opencode`, `openspec` e `spec-kit` MUST NOT exigir Node, em nenhuma plataforma: nenhum deles depende do item `node`.

#### Scenario: Plano numa máquina sem Node
- **WHEN** o usuário seleciona os cinco itens de `ai-agents` num Linux sem Node e monta o plano
- **THEN** o plano não adiciona o item `node`

#### Scenario: Plano no macOS sem Node
- **WHEN** o usuário seleciona os cinco itens de `ai-agents` num macOS sem Node e monta o plano
- **THEN** o plano não adiciona o item `node`

### Requirement: Item claude-code
O catálogo SHALL oferecer o item `claude-code` (Claude Code) na categoria `ai-agents`, com nome, descrição e nota em en e pt-BR, para macOS e Linux, em amd64 e arm64. A nota SHALL dizer que o primeiro `claude` pede login e que o Claude Code se atualiza sozinho quando instalado pelo instalador nativo.

#### Scenario: Nota no detalhe
- **WHEN** o usuário abre o detalhe de `claude-code` na TUI
- **THEN** a nota sobre o login e a atualização automática aparece no idioma ativo

### Requirement: Instalação do claude-code
O `claude-code` SHALL ser instalado no macOS pelo cask `claude-code` do Homebrew e no Linux pelo instalador nativo oficial `https://claude.ai/install.sh`, que põe o comando `claude` em `~/.local/bin`.

#### Scenario: macOS
- **WHEN** o usuário instala `claude-code` no macOS
- **THEN** o plano instala o cask `claude-code` pelo Homebrew

#### Scenario: Linux arm64
- **WHEN** o usuário instala `claude-code` num Linux arm64
- **THEN** o plano roda o instalador nativo oficial, e `kanivet-cli status` mostra o item instalado logo depois

### Requirement: Detecção do claude-code
O `claude-code` SHALL contar como instalado quando `claude --version` sai com sucesso, e a versão mostrada SHALL vir dessa saída (formato `2.1.331 (Claude Code)`).

#### Scenario: Versão lida
- **WHEN** `claude --version` imprime `2.1.331 (Claude Code)`
- **THEN** `kanivet-cli status` mostra `claude-code` instalado na versão `2.1.331`

#### Scenario: Instalado pelo npm
- **WHEN** o usuário já tem o Claude Code instalado pelo npm e `claude --version` funciona
- **THEN** `kanivet-cli status` mostra `claude-code` presente, como instalação externa

### Requirement: Item codex
O catálogo SHALL oferecer o item `codex` (Codex CLI, da OpenAI) na categoria `ai-agents`, com nome, descrição e nota em en e pt-BR, para macOS e Linux, em amd64 e arm64. A nota SHALL dizer que o primeiro `codex` pede login com a conta do ChatGPT ou uma chave de API.

#### Scenario: Listado em agentes de IA
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `codex` aparece na categoria `ai-agents`, com descrição no idioma ativo

### Requirement: Instalação do codex
O `codex` SHALL ser instalado no macOS pelo cask `codex` do Homebrew e no Linux pelo binário de release oficial do repositório `openai/codex`. A instalação no Linux MUST NOT editar os arquivos de inicialização do shell e MUST NOT fazer perguntas no terminal.

#### Scenario: macOS
- **WHEN** o usuário instala `codex` no macOS
- **THEN** o plano instala o cask `codex` pelo Homebrew

#### Scenario: Linux sem perguntas nem rc
- **WHEN** o usuário instala `codex` num Linux amd64
- **THEN** o plano instala o binário de release do `openai/codex` sem pedir nada no terminal, `.bashrc`, `.zshrc` e `.profile` não mudam, e `kanivet-cli status` mostra o item instalado logo depois

### Requirement: Detecção do codex
O `codex` SHALL contar como instalado quando `codex --version` sai com sucesso, e a versão mostrada SHALL vir dessa saída (formato `codex-cli 0.173.0`).

#### Scenario: Versão lida
- **WHEN** `codex --version` imprime `codex-cli 0.173.0`
- **THEN** `kanivet-cli status` mostra `codex` instalado na versão `0.173.0`

### Requirement: Item opencode
O catálogo SHALL oferecer o item `opencode` na categoria `ai-agents`, com nome, descrição e nota em en e pt-BR, para macOS e Linux, em amd64 e arm64. A nota SHALL dizer que os provedores de modelo se configuram com `opencode auth login`.

#### Scenario: Nota no detalhe
- **WHEN** o usuário abre o detalhe de `opencode` na TUI
- **THEN** a nota cita `opencode auth login` no idioma ativo

### Requirement: Instalação do opencode
O `opencode` SHALL ser instalado no macOS Apple silicon pela fórmula `opencode` do Homebrew e, no Linux e no macOS Intel, pelo instalador oficial `https://opencode.ai/v2/install`, que põe o comando em `~/.opencode/bin`. O instalador MUST NOT editar os arquivos de inicialização do shell do usuário.

#### Scenario: macOS Apple silicon
- **WHEN** o usuário instala `opencode` num macOS arm64
- **THEN** o plano instala a fórmula `opencode` pelo Homebrew

#### Scenario: macOS Intel
- **WHEN** o usuário instala `opencode` num macOS amd64
- **THEN** o plano roda o instalador oficial com `--no-modify-path`, sem compilar do fonte

#### Scenario: rc do usuário intocado
- **WHEN** o `opencode` é instalado pelo kanivet-cli num Linux
- **THEN** o instalador oficial roda com `--no-modify-path`, e `.bashrc`, `.zshrc` e `.profile` não mudam

### Requirement: PATH do opencode no init do shell
O init de shell gerado pelo kanivet-cli SHALL pôr `~/.opencode/bin` no PATH quando esse diretório existir e o item `opencode` estiver selecionado.

#### Scenario: Linha no init do shell
- **WHEN** o init de shell é gerado com `opencode` entre os itens
- **THEN** ele contém a linha que acrescenta `$HOME/.opencode/bin` ao PATH; gerado sem o item, não contém

#### Scenario: Comando disponível num shell novo
- **WHEN** o `opencode` foi instalado no Linux e o usuário abre um shell novo com o init do kanivet-cli
- **THEN** `command -v opencode` aponta para `~/.opencode/bin/opencode`

### Requirement: Detecção do opencode
O `opencode` SHALL contar como instalado quando `~/.opencode/bin/opencode --version` ou `opencode --version` sai com sucesso, e a versão mostrada SHALL vir dessa saída (formato `2.4.3`). A cópia em `~/.opencode/bin` SHALL ter precedência, a mesma que o init de shell lhe dá no PATH; se ela falhar, vale a do PATH.

#### Scenario: Detectado sem shell novo
- **WHEN** o `opencode` acabou de ser instalado no Linux, na mesma execução, e `~/.opencode/bin` não está no PATH
- **THEN** a verificação depois da instalação o encontra como instalado, com a versão

#### Scenario: Duas cópias
- **WHEN** existem `~/.opencode/bin/opencode` (imprime `2.4.3`) e um `opencode` do pacman no PATH (imprime `2.3.0`)
- **THEN** `kanivet-cli status` mostra a versão `2.4.3`, a da cópia que um shell com o init do kanivet-cli executa

#### Scenario: Instalado por outro meio
- **WHEN** não existe `~/.opencode/bin/opencode`, mas `opencode --version` imprime `2.4.3` (instalado pelo pacman, por exemplo)
- **THEN** `kanivet-cli status` mostra `opencode` presente na versão `2.4.3`, como instalação externa

### Requirement: Item spec-kit
O catálogo SHALL oferecer o item `spec-kit` (o CLI `specify` do GitHub Spec Kit) na categoria `ai-agents`, com nome, descrição e nota em en e pt-BR, para macOS e Linux, com dependência do item `uv`. A nota SHALL dizer que o Spec Kit é ativado por projeto com `specify init`.

#### Scenario: uv entra no plano
- **WHEN** o usuário seleciona `spec-kit` numa máquina sem uv
- **THEN** o plano também instala `uv`, antes de `spec-kit`

### Requirement: Instalação do spec-kit
O `spec-kit` SHALL ser instalado como ferramenta do uv a partir do pacote `specify-cli` do PyPI, sempre na versão mais recente, sem release fixa no catálogo. Atualizar o item SHALL levar o `specify` à versão mais recente publicada.

#### Scenario: Instalação
- **WHEN** o usuário instala `spec-kit`
- **THEN** o plano instala `specify-cli` como ferramenta do uv, e `kanivet-cli status` mostra o item instalado logo depois

#### Scenario: Atualização
- **WHEN** o `spec-kit` está instalado numa versão antiga e o usuário roda a atualização do item
- **THEN** o `specify` passa para a versão mais recente do `specify-cli`

### Requirement: Detecção do spec-kit
O `spec-kit` SHALL contar como instalado quando `specify --version` sai com sucesso e a saída começa com `specify`, e a versão mostrada SHALL vir dessa saída (formato `specify 1.4.7`).

#### Scenario: Versão lida
- **WHEN** `specify --version` imprime `specify 1.4.7`
- **THEN** `kanivet-cli status` mostra `spec-kit` instalado na versão `1.4.7`

### Requirement: Atualização dos agentes de IA
`kanivet-cli update` SHALL atualizar cada item de `ai-agents` instalado pelo kanivet-cli pelo mesmo método que o instalou: no macOS, `brew upgrade` (cask ou fórmula); no Linux, o mise para o `codex`, o instalador oficial rodado de novo para `claude-code`, `opencode` e `openspec`, e `uv tool install --upgrade specify-cli` para o `spec-kit`.

#### Scenario: Codex no Linux
- **WHEN** o usuário roda `kanivet-cli update codex` num Linux onde o kanivet-cli instalou o `codex`
- **THEN** o plano tem um passo de atualização do `codex` pelo mise

#### Scenario: opencode no Linux
- **WHEN** o usuário roda `kanivet-cli update opencode` num Linux onde o kanivet-cli instalou o `opencode`
- **THEN** o plano roda de novo `https://opencode.ai/v2/install` com `--no-modify-path`

#### Scenario: Claude Code no macOS
- **WHEN** o usuário roda `kanivet-cli update claude-code` num macOS onde o kanivet-cli instalou o `claude-code`
- **THEN** o plano atualiza o cask `claude-code` pelo Homebrew

### Requirement: Agentes instalados por fora
Um item de `ai-agents` detectado como instalação externa (presente, mas não instalado pelo kanivet-cli, como um `claude` ou um `codex` do npm, ou um `specify` do pipx) MUST NOT ganhar passo de instalação nem de atualização; `kanivet-cli update` SHALL avisar que o item não é gerenciado pelo kanivet-cli.

#### Scenario: Codex do npm selecionado
- **WHEN** `codex --version` funciona por uma instalação do npm e o usuário seleciona `codex` e monta o plano
- **THEN** o plano não tem passo de instalação do `codex`

#### Scenario: Update de um agente externo
- **WHEN** o usuário roda `kanivet-cli update spec-kit` e o `specify` presente foi instalado pelo pipx
- **THEN** o plano não roda `uv tool install` e mostra o aviso de item não gerenciado

### Requirement: Perfis sem os agentes de IA
A inclusão dos itens `claude-code`, `codex`, `opencode` e `spec-kit` MUST NOT alterar o conteúdo de nenhum perfil: nenhum deles é marcado ao escolher um perfil.

#### Scenario: Nenhum perfil cita os itens novos
- **WHEN** o catálogo embutido é carregado
- **THEN** nenhum perfil tem `claude-code`, `codex`, `opencode` ou `spec-kit` em `items`, `exclusive`, `exclusive_by_os` ou `extras`

## MODIFIED Requirements

### Requirement: Item openspec
O catálogo SHALL oferecer o item `openspec` (CLI do OpenSpec) na categoria `ai-agents`, com nome, descrição e nota em en e pt-BR, para macOS e Linux. A nota SHALL dizer que o OpenSpec é ativado por projeto com `openspec init`.

#### Scenario: Listado em dados e APIs
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `openspec` não aparece mais em `data-apis`, e sim em `ai-agents`
