# catalog-packages Specification

## Purpose

Define quais pacotes o catálogo do kanivet-cli oferece e o contrato de cada um:
categoria, plataformas, pré-requisitos, como é instalado em cada plataforma, como é
detectado e quais avisos mostra ao usuário.

## Requirements

### Requirement: Item herdr-app
O catálogo SHALL oferecer o item `herdr-app` (app desktop Herdr) na categoria `terminal`, com nome, descrição e nota em en e pt-BR, para macOS e Linux, exigindo ambiente gráfico. A nota SHALL avisar que o instalador também instala o herdr-core (`hc`) quando ele falta. O item SHALL ser independente do item `herdr`.

#### Scenario: Listado na categoria terminal
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `herdr-app` aparece na categoria `terminal`, com descrição no idioma ativo

#### Scenario: Escolhido sem o herdr
- **WHEN** o usuário seleciona só `herdr-app` e monta o plano
- **THEN** o plano instala `herdr-app` e não adiciona o item `herdr`

#### Scenario: Nota sobre o herdr-core
- **WHEN** o usuário abre o detalhe de `herdr-app` na TUI
- **THEN** a nota diz, no idioma ativo, que o herdr-core (`hc`) é instalado junto quando falta

### Requirement: Instalação do herdr-app
O `herdr-app` SHALL ser instalado pelo instalador oficial `https://releases.herdr.dev/app/install.sh` no macOS Apple silicon e no Linux (x86_64 e arm64). No macOS Intel e em máquinas sem ambiente gráfico, o item SHALL aparecer como indisponível, com o motivo, e nunca entrar no plano.

#### Scenario: Linux com ambiente gráfico
- **WHEN** o usuário instala `herdr-app` num Linux amd64 com ambiente gráfico
- **THEN** o plano roda o instalador oficial do herdr.dev, e `kanivet-cli status` mostra o item instalado logo depois

#### Scenario: Linux arm64
- **WHEN** o catálogo é lido num Linux arm64 com ambiente gráfico
- **THEN** `herdr-app` aparece disponível, com o mesmo instalador oficial

#### Scenario: Mac Intel
- **WHEN** o catálogo é lido num macOS amd64
- **THEN** `herdr-app` aparece como indisponível por arquitetura, e selecioná-lo não gera passo de instalação

#### Scenario: Sem ambiente gráfico
- **WHEN** o catálogo é lido num Linux sem `DISPLAY` nem `WAYLAND_DISPLAY` (por exemplo, numa sessão SSH)
- **THEN** `herdr-app` aparece como indisponível por falta de ambiente gráfico

### Requirement: Detecção do herdr-app
O `herdr-app` SHALL contar como instalado quando o comando `herdr-app` existe no PATH (incluindo `~/.local/bin`) ou quando `Herdr.app` existe em `/Applications` ou em `~/Applications`.

#### Scenario: Instalado pelo DMG
- **WHEN** o usuário instalou o Herdr arrastando o DMG para `/Applications` e não há `herdr-app` no PATH
- **THEN** `kanivet-cli status` mostra `herdr-app` como instalado

### Requirement: Item laravel-rust
O catálogo SHALL oferecer o item `laravel-rust` (CLI `laravel` do Laravel Rust) na categoria `languages`, para macOS e Linux, com dependência dos itens `rust` e `node`, e com nota em en e pt-BR. A nota SHALL avisar que o projeto está em beta e que o comando `laravel` pode colidir com o instalador do Composer.

#### Scenario: Dependências entram no plano
- **WHEN** o usuário seleciona `laravel-rust` numa máquina sem Rust e sem Node
- **THEN** o plano também instala `rust` e `node`, e os dois vêm antes de `laravel-rust`

#### Scenario: Nota visível
- **WHEN** o usuário abre o detalhe de `laravel-rust` na TUI
- **THEN** a nota sobre o beta e a colisão com o `laravel` do Composer aparece no idioma ativo

### Requirement: Instalação do laravel-rust
O `laravel-rust` SHALL ser instalado pelo instalador oficial `https://laravel.com/install.sh`, que MUST NOT editar os arquivos de inicialização do shell do usuário (`.profile`, `.bashrc`, `.zshrc`). O init de shell gerado pelo kanivet-cli SHALL pôr `~/.laravel/bin` no PATH quando esse diretório existir e o item estiver selecionado.

#### Scenario: rc do usuário intocado
- **WHEN** o `laravel-rust` é instalado pelo kanivet-cli
- **THEN** o comando de instalação passa `LARAVEL_CLI_NO_MODIFY_PATH=1` ao instalador oficial, e `.profile`, `.bashrc` e `.zshrc` não mudam

#### Scenario: Linha no init do shell
- **WHEN** o init de shell é gerado com `laravel-rust` entre os itens
- **THEN** ele contém a linha que acrescenta `$HOME/.laravel/bin` ao PATH; gerado sem o item, não contém

#### Scenario: Comando disponível num shell novo
- **WHEN** o `laravel-rust` foi instalado e o usuário abre um shell novo com o init do kanivet-cli
- **THEN** `command -v laravel` aponta para `~/.laravel/bin/laravel`

### Requirement: Rust mínimo do laravel-rust
Antes de rodar o instalador oficial, a instalação do `laravel-rust` SHALL conferir que o `rustc` ativo é 1.99 ou mais novo. Se não for, ou se não houver `rustc`, o passo SHALL falhar sem rodar o instalador, com uma mensagem dizendo a versão exigida e como atualizar.

#### Scenario: Rust antigo
- **WHEN** o usuário instala `laravel-rust` com `rustc 1.85` ativo
- **THEN** o passo do `laravel-rust` falha com uma mensagem que pede Rust 1.99+ e sugere `rustup update stable`, e o instalador do laravel.com não roda

### Requirement: Detecção do laravel-rust
O `laravel-rust` SHALL contar como instalado só quando `~/.laravel/bin/laravel --version` sai com sucesso e a saída contém `Laravel CLI`. A versão mostrada SHALL vir dessa saída. O instalador `laravel` do Composer MUST NOT fazer o item contar como instalado.

#### Scenario: Só o instalador do Composer presente
- **WHEN** existe um `laravel` do Composer no PATH e não existe `~/.laravel/bin/laravel`
- **THEN** `kanivet-cli status` mostra `laravel-rust` como não instalado

#### Scenario: Outro binário no caminho
- **WHEN** `~/.laravel/bin/laravel --version` sai com sucesso e imprime `Laravel Installer 5.9.0`
- **THEN** `kanivet-cli status` mostra `laravel-rust` como não instalado

#### Scenario: Detectado sem shell novo
- **WHEN** o `laravel-rust` acabou de ser instalado na mesma execução
- **THEN** a verificação depois da instalação o encontra como instalado, com a versão lida de `laravel --version`

### Requirement: Item dbeaver
O catálogo SHALL oferecer o item `dbeaver` (DBeaver Community) na categoria `data-apis`, com nome e descrição em en e pt-BR, para macOS e Linux, exigindo ambiente gráfico.

#### Scenario: Listado em dados e APIs
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `dbeaver` aparece na categoria `data-apis`

#### Scenario: Sem ambiente gráfico
- **WHEN** o catálogo é lido num Linux sem ambiente gráfico
- **THEN** `dbeaver` aparece como indisponível por falta de ambiente gráfico

### Requirement: Instalação do dbeaver
O `dbeaver` SHALL ser instalado no macOS pelo cask `dbeaver-community` do Homebrew. No Linux SHALL usar o pacote `dbeaver` com pacman, o pacote `dbeaver-ce` do repositório apt oficial do DBeaver com apt, e o RPM oficial do DBeaver CE com dnf em x86_64. Sem um desses casos, o item SHALL aparecer como indisponível.

#### Scenario: Arch Linux
- **WHEN** o usuário instala `dbeaver` num Linux com pacman
- **THEN** o plano roda, com sudo, a instalação do pacote `dbeaver` pelo pacman

#### Scenario: Ubuntu
- **WHEN** o usuário instala `dbeaver` num Linux com apt
- **THEN** o plano adiciona o repositório apt do DBeaver, com a chave dele, e instala `dbeaver-ce` com sudo

#### Scenario: Fedora x86_64
- **WHEN** o usuário instala `dbeaver` num Linux com dnf em amd64
- **THEN** o plano instala, com sudo, o RPM oficial do DBeaver CE

#### Scenario: Fedora arm64
- **WHEN** o catálogo é lido num Linux com dnf em arm64
- **THEN** `dbeaver` aparece como indisponível

#### Scenario: openSUSE
- **WHEN** o catálogo é lido num Linux com zypper
- **THEN** `dbeaver` aparece como indisponível

#### Scenario: macOS
- **WHEN** o usuário instala `dbeaver` no macOS
- **THEN** o plano instala o cask `dbeaver-community` pelo Homebrew

### Requirement: Detecção do dbeaver
O `dbeaver` SHALL contar como instalado quando existe o comando `dbeaver` ou `dbeaver-ce` no PATH, o executável `/usr/share/dbeaver-ce/dbeaver`, ou `DBeaver.app` em `/Applications` ou `~/Applications`.

#### Scenario: Instalado pelo pacote deb
- **WHEN** o DBeaver CE foi instalado pelo pacote apt e só o comando `dbeaver-ce` existe
- **THEN** `kanivet-cli status` mostra `dbeaver` como instalado

### Requirement: Item terminal-browser
O catálogo SHALL oferecer o item `terminal-browser` na categoria `terminal`, com nome, descrição e nota em en e pt-BR, para macOS e Linux.

#### Scenario: Listado na categoria terminal
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `terminal-browser` aparece na categoria `terminal`, com descrição no idioma ativo

### Requirement: Nota do terminal-browser
A nota do `terminal-browser` SHALL avisar: que é preciso um terminal com o protocolo gráfico do kitty (kitty, ghostty, herdr); que a telemetria vem ligada, com o comando que a desliga; que o instalador roda `terminal-browser setup`, que instala as skills de agentes; e que no Linux ele precisa das bibliotecas do Electron, sem as quais não abre.

#### Scenario: Nota no detalhe
- **WHEN** o usuário abre o detalhe de `terminal-browser` na TUI
- **THEN** a nota cita o protocolo gráfico do kitty, o comando `terminal-browser config set telemetry.usage off`, o `terminal-browser setup` feito pelo instalador e o comando apt que instala as bibliotecas do Electron

### Requirement: Instalação do terminal-browser
O `terminal-browser` SHALL ser instalado pelo instalador oficial `https://terminal-browser.sh/install` no macOS e no Linux, em amd64 e arm64.

#### Scenario: Linux amd64
- **WHEN** o usuário instala `terminal-browser` num Linux amd64
- **THEN** o plano roda o instalador oficial, e `kanivet-cli status` mostra o item instalado logo depois, com a versão

#### Scenario: macOS Apple silicon
- **WHEN** o catálogo é lido num macOS arm64
- **THEN** `terminal-browser` aparece disponível, com o mesmo instalador oficial

### Requirement: Detecção do terminal-browser
O `terminal-browser` SHALL contar como instalado quando `terminal-browser --version` sai com sucesso, e a versão mostrada SHALL vir dessa saída (formato `terminal-browser v0.15.3`).

#### Scenario: Versão lida
- **WHEN** `terminal-browser --version` imprime `terminal-browser v0.15.3`
- **THEN** `kanivet-cli status` mostra `terminal-browser` instalado na versão `0.15.3`

#### Scenario: Linux sem as bibliotecas do Electron
- **WHEN** o instalador terminou, mas faltam as bibliotecas do Electron e `terminal-browser --version` falha
- **THEN** `kanivet-cli status` mostra `terminal-browser` como não instalado

### Requirement: Item openspec
O catálogo SHALL oferecer o item `openspec` (CLI do OpenSpec) na categoria `ai-agents`, com nome, descrição e nota em en e pt-BR, para macOS e Linux. A nota SHALL dizer que o OpenSpec é ativado por projeto com `openspec init`.

#### Scenario: Listado em dados e APIs
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `openspec` não aparece mais em `data-apis`, e sim em `ai-agents`

### Requirement: Instalação do openspec
O `openspec` SHALL ser instalado no macOS pela fórmula `openspec` do Homebrew e no Linux pelo instalador standalone oficial `https://openspec.dev/cli/install.sh`. A instalação MUST NOT exigir Node.

#### Scenario: macOS
- **WHEN** o usuário instala `openspec` no macOS
- **THEN** o plano instala a fórmula `openspec` pelo Homebrew

#### Scenario: Linux arm64
- **WHEN** o catálogo é lido num Linux arm64
- **THEN** `openspec` aparece disponível, com o instalador standalone oficial

#### Scenario: Linux sem Node
- **WHEN** o usuário instala `openspec` num Linux sem Node
- **THEN** o plano roda o instalador standalone oficial, não adiciona o item `node`, e `kanivet-cli status` mostra o item instalado logo depois

### Requirement: Detecção do openspec
O `openspec` SHALL contar como instalado quando `openspec --version` sai com sucesso, e a versão mostrada SHALL vir dessa saída (formato `1.17.0`).

#### Scenario: Instalado pelo npm
- **WHEN** o usuário já tem o `openspec` instalado pelo npm, e `openspec --version` imprime `1.17.0`
- **THEN** `kanivet-cli status` mostra `openspec` presente na versão `1.17.0`, como instalação externa

### Requirement: Perfis inalterados
A inclusão dos itens `herdr-app`, `laravel-rust`, `dbeaver`, `terminal-browser` e `openspec` MUST NOT alterar o conteúdo de nenhum perfil: nenhum deles é marcado ao escolher um perfil.

#### Scenario: Nenhum perfil cita os itens novos
- **WHEN** o catálogo embutido é carregado
- **THEN** nenhum perfil tem `herdr-app`, `laravel-rust`, `dbeaver`, `terminal-browser` ou `openspec` em `items`, `exclusive`, `exclusive_by_os` ou `extras`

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
