# Spec Delta

## ADDED Requirements

### Requirement: Item tea
O catálogo SHALL oferecer o item `tea` (CLI do Gitea) na categoria `git`, com nome, descrição e nota em en e pt-BR, para macOS e Linux, em amd64 e arm64. A nota SHALL citar `tea login add` para conectar a um servidor Gitea.

#### Scenario: Listado na categoria git
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `tea` aparece na categoria `git`, ao lado de `gh`, com descrição no idioma ativo

#### Scenario: Nota de login
- **WHEN** o usuário abre o detalhe de `tea` na TUI
- **THEN** a nota cita `tea login add` no idioma ativo

### Requirement: Instalação do tea
O `tea` SHALL ser instalado no macOS pela fórmula `tea` do Homebrew e no Linux pelo binário oficial da última release em `dl.gitea.com`, conferido pelo `.sha256` publicado ao lado e instalado em `~/.local/bin/tea`. A instalação MUST NOT pedir sudo nem exigir Go.

#### Scenario: Linux arm64
- **WHEN** o usuário instala `tea` num Linux `aarch64`
- **THEN** o binário `linux-arm64` vai para `~/.local/bin/tea`, sem sudo, e `tea --version` responde

#### Scenario: Checksum divergente
- **WHEN** o binário baixado não confere com o `.sha256` publicado
- **THEN** a instalação falha com mensagem de checksum e `~/.local/bin/tea` não é criado nem trocado

#### Scenario: Arquitetura não suportada
- **WHEN** a instalação roda num Linux `armv7l`
- **THEN** ela falha com mensagem citando a arquitetura, sem baixar nada

### Requirement: Detecção do tea
O `tea` SHALL contar como instalado quando `tea --version` sai com sucesso, e a versão mostrada SHALL vir dessa saída, ignorando os códigos de cor que o tea imprime.

#### Scenario: Saída com negrito
- **WHEN** `tea --version` imprime `Version: 0.16.0` com o número entre códigos ANSI de negrito
- **THEN** `kanivet-cli status` mostra `tea` presente na versão `0.16.0`

### Requirement: Item glab
O catálogo SHALL oferecer o item `glab` (CLI do GitLab) na categoria `git`, com nome, descrição e nota em en e pt-BR, para macOS e Linux, em amd64 e arm64. A nota SHALL citar `glab auth login`.

#### Scenario: Listado na categoria git
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** `glab` aparece na categoria `git`, com descrição no idioma ativo

### Requirement: Instalação do glab
O `glab` SHALL ser instalado no macOS pela fórmula `glab` do Homebrew e no Linux pela release do projeto `gitlab-org/cli` no GitLab, via mise. A instalação MUST NOT pedir sudo.

#### Scenario: macOS
- **WHEN** o usuário instala `glab` no macOS
- **THEN** o plano instala a fórmula `glab` pelo Homebrew

#### Scenario: Linux
- **WHEN** o usuário instala `glab` num Linux amd64 ou arm64
- **THEN** o plano instala `gitlab:gitlab-org/cli` pelo mise, sem sudo

### Requirement: Detecção do glab
O `glab` SHALL contar como instalado quando `glab --version` sai com sucesso, e a versão SHALL vir dessa saída, nos formatos `glab 1.140.0 (...)` e `glab version 1.36.0 (...)`.

#### Scenario: Formato atual
- **WHEN** `glab --version` imprime `glab 1.140.0 (2026-12-01)`
- **THEN** `kanivet-cli status` mostra `glab` presente na versão `1.140.0`

### Requirement: Perfis sem os CLIs de forge novos
A inclusão de `tea` e `glab` MUST NOT alterar nenhum perfil: nenhum deles é marcado ao escolher um perfil, e os perfis que já trazem `gh` continuam trazendo.

#### Scenario: Perfil backend
- **WHEN** o usuário escolhe o perfil `backend` sem ajustar categorias
- **THEN** o plano inclui `gh` e não inclui `tea` nem `glab`
