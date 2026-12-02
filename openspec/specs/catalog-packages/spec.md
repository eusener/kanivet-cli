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
O catálogo SHALL oferecer o item `openspec` (CLI do OpenSpec) na categoria `data-apis`, com nome, descrição e nota em en e pt-BR, para macOS e Linux. A nota SHALL dizer que o OpenSpec é ativado por projeto com `openspec init`.

#### Scenario: Listado em dados e APIs
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `openspec` aparece na categoria `data-apis`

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
