# project-requirements Specification

## Purpose

Define como o kanivet-cli descobre, a partir dos arquivos de configuração de um
projeto, quais linguagens, runtimes e gerenciadores de pacotes o projeto precisa,
em qual versão ou faixa, e se a máquina já os atende.

## Requirements

### Requirement: Busca dos arquivos do projeto
O kanivet-cli SHALL procurar os arquivos de configuração no diretório do projeto e nos diretórios pais. A busca para no primeiro diretório que contém `.git` (inclusive) ou antes de chegar ao `$HOME`. Os arquivos do `$HOME` e da config global do mise nunca contam como projeto. Para cada fonte vale o arquivo mais próximo do diretório inicial.

#### Scenario: Subdiretório de um repositório
- **WHEN** o usuário roda a detecção em `~/code/app/src`, `~/code/app` tem `.git` e `.nvmrc` com `20`, e `~/code` tem `.nvmrc` com `18`
- **THEN** o requisito de node é `20`, vindo de `~/code/app/.nvmrc`, e `~/code/.nvmrc` é ignorado

#### Scenario: Fora de um projeto
- **WHEN** a detecção roda no `$HOME`, que só tem `~/.tool-versions`
- **THEN** nenhum requisito de projeto é encontrado

### Requirement: Arquivos de versão
O kanivet-cli SHALL ler a versão declarada em `mise.toml`, `.mise.toml`, `.tool-versions`, `.nvmrc`, `.node-version`, `.python-version`, `.go-version`, `.java-version`, `.sdkmanrc`, `rust-toolchain` e `rust-toolchain.toml`. Versões exatas, prefixos (`20`, `3.12`) e aliases que o mise aceita (`lts`, `lts/iron`) são guardados como estão.

#### Scenario: .nvmrc com prefixo
- **WHEN** o projeto tem `.nvmrc` com `v20`
- **THEN** o requisito de node é a versão `20`, com origem `.nvmrc`

#### Scenario: .tool-versions com várias ferramentas
- **WHEN** o projeto tem `.tool-versions` com as linhas `nodejs 20.11.1` e `python 3.12.2`
- **THEN** os requisitos são node `20.11.1` e python `3.12.2`, ambos com origem `.tool-versions`

#### Scenario: rust-toolchain.toml
- **WHEN** o projeto tem `rust-toolchain.toml` com `channel = "1.82.0"` e `components = ["clippy"]`
- **THEN** o requisito de rust é o toolchain `1.82.0` com o componente `clippy`

### Requirement: Manifestos com faixa de versão
O kanivet-cli SHALL ler as faixas declaradas em `package.json` (`engines.node`, `engines.pnpm`, `engines.bun`), `pyproject.toml` (`project.requires-python`, `tool.poetry.dependencies.python`), `runtime.txt`, `go.mod` (`go` e `toolchain`), `global.json` (`sdk.version` com `rollForward`), `pom.xml` (`java.version`, `maven.compiler.release`) e `build.gradle(.kts)` (`JavaLanguageVersion.of`).

#### Scenario: engines.node
- **WHEN** o `package.json` tem `"engines": {"node": ">=20 <23"}`
- **THEN** o requisito de node é a faixa `>=20 <23`, com origem `package.json`

#### Scenario: requires-python
- **WHEN** o `pyproject.toml` tem `requires-python = ">=3.11,<3.13"`
- **THEN** o requisito de python é a faixa `>=3.11,<3.13`, com origem `pyproject.toml`

#### Scenario: go.mod com toolchain
- **WHEN** o `go.mod` tem `go 1.22` e `toolchain go1.23.4`
- **THEN** o requisito de go é o mínimo `>=1.23.4` e, se faltar, a versão instalada é `1.23.4`

#### Scenario: go.mod sem toolchain
- **WHEN** o `go.mod` tem só `go 1.22`
- **THEN** o requisito de go é a faixa `>=1.22`

#### Scenario: Manifesto inválido
- **WHEN** o `package.json` não é um JSON válido
- **THEN** o relatório mostra um aviso com o caminho do arquivo e o erro, e os outros arquivos continuam sendo lidos

### Requirement: Sintaxe das faixas
O kanivet-cli SHALL interpretar faixas na sintaxe do npm (`^`, `~`, `>=`, `<`, `x`, `||`, hífen), na do PEP 440 (`>=`, `<`, `~=`, `==3.12.*`, `!=`, vírgula como E), o mínimo do `go.mod` e o `rollForward` do `global.json`. Uma faixa que não consegue interpretar SHALL virar um aviso no relatório, sem interromper a detecção.

#### Scenario: Caret do npm
- **WHEN** a faixa de node é `^20.11`
- **THEN** `20.18.1` satisfaz e `21.0.0` não satisfaz

#### Scenario: Compatível do PEP 440
- **WHEN** a faixa de python é `~=3.11`
- **THEN** `3.12.4` satisfaz e `4.0.0` não satisfaz

#### Scenario: rollForward do .NET
- **WHEN** o `global.json` tem `"version": "8.0.100"` e `"rollForward": "latestFeature"`
- **THEN** a faixa é `>=8.0.100 <8.1` (mesmo major e minor)

#### Scenario: Faixa ilegível
- **WHEN** `engines.node` vale `"node, qualquer uma"`
- **THEN** o relatório mostra um aviso de faixa inválida para node e não cria requisito de node a partir dela

### Requirement: Gerenciador de pacotes do projeto
O kanivet-cli SHALL inferir o gerenciador de pacotes pelo campo `packageManager` do `package.json` (`pnpm@9.12.0`, `bun@1.1.0`) e pelos lockfiles `pnpm-lock.yaml`, `bun.lock`, `bun.lockb` e `uv.lock`. O `packageManager` define a versão. O lockfile só diz que a ferramenta é necessária, em qualquer versão.

#### Scenario: packageManager
- **WHEN** o `package.json` tem `"packageManager": "pnpm@9.12.0+sha512.abc"`
- **THEN** o requisito de pnpm é a versão `9.12.0`, com origem `package.json (packageManager)`

#### Scenario: Só o lockfile
- **WHEN** o projeto tem `uv.lock` e nenhuma outra menção ao uv
- **THEN** o requisito de uv é "qualquer versão", com origem `uv.lock`

#### Scenario: Gerenciador fora do catálogo
- **WHEN** o `package.json` tem `"packageManager": "yarn@4.5.0"`
- **THEN** o relatório lista o yarn como não gerenciado pelo kanivet-cli, sem criar requisito instalável

### Requirement: Requisito inferido pelo framework
O kanivet-cli SHALL manter no catálogo uma tabela que associa faixas de versão de frameworks à faixa mínima da linguagem, e SHALL usá-la só quando o projeto não declara a versão dessa linguagem em nenhuma outra fonte. A versão do framework é a menor permitida pela faixa declarada nas dependências do manifesto.

#### Scenario: Next.js sem versão de node declarada
- **WHEN** o `package.json` depende de `"next": "^15.0.0"` e o projeto não declara a versão do node em nenhum arquivo
- **THEN** o requisito de node é a faixa que a tabela associa ao Next.js 15, com origem `framework: next 15`

#### Scenario: Projeto já declara a linguagem
- **WHEN** o projeto depende de `next` 15 e tem `.nvmrc` com `22`
- **THEN** o requisito de node é `22`, vindo do `.nvmrc`, e a tabela de frameworks não é consultada para node

#### Scenario: Django
- **WHEN** o `pyproject.toml` depende de `django>=5.1` e não declara `requires-python`
- **THEN** o requisito de python é a faixa que a tabela associa ao Django 5.1, com origem `framework: django 5.1`

### Requirement: Precedência entre as fontes
Quando várias fontes declaram a mesma ferramenta, o kanivet-cli SHALL escolher pela ordem: `mise.toml`/`.mise.toml`, `.tool-versions`, arquivos idiomáticos (`.nvmrc`, `.python-version`...), manifestos, `packageManager`/lockfile e, por último, framework. As fontes mais fracas que a versão escolhida não satisfaz SHALL aparecer como conflito no relatório.

#### Scenario: Arquivo de versão e manifesto concordam
- **WHEN** o projeto tem `.nvmrc` com `20` e `engines.node` com `>=18`
- **THEN** o requisito de node é `20`, vindo do `.nvmrc`, sem conflito

#### Scenario: Conflito
- **WHEN** o projeto tem `.python-version` com `3.10` e `requires-python = ">=3.11"`
- **THEN** o requisito de python é `3.10`, vindo do `.python-version`, e o relatório avisa que ele não satisfaz o `>=3.11` do `pyproject.toml`

### Requirement: Mapeamento para itens do catálogo
Cada requisito SHALL ser associado a um item do catálogo pelo nome da ferramenta no projeto (ex.: `nodejs` e `node` → `node`, `golang` → `go`). Ferramentas sem item, ou cujo item não é instalado pelo mise ou pelo rustup nesta plataforma (PHP, Ruby, Composer), SHALL aparecer no relatório como não gerenciadas.

#### Scenario: Nome alternativo no .tool-versions
- **WHEN** o `.tool-versions` tem `golang 1.23.4`
- **THEN** o requisito é associado ao item `go`

#### Scenario: Linguagem fora do escopo
- **WHEN** o `.tool-versions` tem `ruby 3.3.0` e `php 8.3.0`
- **THEN** o relatório lista ruby e php como não gerenciados, e nenhum passo é criado para eles

### Requirement: Estado de cada requisito
Para cada requisito gerenciado o kanivet-cli SHALL informar um de três estados: `ok` (a versão ativa no diretório do projeto satisfaz), `installed` (uma versão já instalada pelo mise ou pelo rustup satisfaz, mas não está ativa no diretório) ou `missing` (nenhuma versão presente satisfaz). A versão ativa é a que o mise pede para o diretório (`mise current`), se instalada, ou a que o detect do item informa rodando no `$HOME`.

#### Scenario: Ativa e compatível
- **WHEN** o projeto pede node `>=20`, o mise não fixa node para o diretório e `node --version` no `$HOME` responde `v22.11.0`
- **THEN** o estado de node é `ok`

#### Scenario: Instalada mas não ativa
- **WHEN** o projeto pede python `3.11`, a versão ativa no diretório é `3.13.1` e o mise já tem `3.11.9` instalado
- **THEN** o estado de python é `installed`, com a versão `3.11.9`

#### Scenario: Ausente
- **WHEN** o projeto pede go `1.23.4` e nem a versão ativa nem as instaladas no mise a satisfazem
- **THEN** o estado de go é `missing`

#### Scenario: Versão fixada pela config do mise do projeto
- **WHEN** o `.tool-versions` do projeto pede `nodejs 20`, o `mise current node` no diretório responde `20.18.1` e essa versão está instalada
- **THEN** o estado de node é `ok`, com a versão ativa `20.18.1`

### Requirement: Detecção sem efeitos colaterais
Ler e avaliar um projeto SHALL NOT instalar nem alterar nada. Nenhum binário de ferramenta SHALL rodar dentro do diretório do projeto: lá só rodam consultas ao gerenciador que não instalam (`mise current`). A detecção geral do kanivet-cli (`status`, wizard, painel) SHALL rodar os comandos de detecção no `$HOME`, mesmo quando chamada de dentro de um projeto.

#### Scenario: Wrapper que instala ao executar
- **WHEN** o `node` do PATH é um wrapper que instala a versão do `.nvmrc` ao rodar (como o do lerd) e o usuário abre a TUI ou roda `kanivet-cli project --check` num projeto com `.nvmrc` `20`
- **THEN** nenhuma versão de node é instalada antes da revisão, e o node 20 aparece como `missing`

#### Scenario: status dentro de um projeto
- **WHEN** o usuário roda `kanivet-cli status` dentro de um projeto
- **THEN** cada comando de detecção roda no `$HOME`, e o estado mostrado é o da máquina, não o do projeto
