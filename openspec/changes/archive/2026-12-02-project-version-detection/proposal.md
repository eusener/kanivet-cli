# Proposal

## Why

Hoje o kanivet-cli instala uma linha fixa de cada linguagem (node 22, python 3.13,
go 1.25...) e a deixa como padrão global. Quem clona um projeto ainda precisa ler o
`.nvmrc`, o `package.json` ou o `pyproject.toml`, descobrir a versão pedida e
instalá-la à mão. Como o kanivet-cli já gerencia essas linguagens pelo mise e pelo
rustup, ele pode ler os arquivos do projeto e instalar o que falta.

## What Changes

- Novo comando `kanivet-cli project [dir]`. Ele lê os arquivos de configuração do
  projeto (no diretório informado ou no atual e nos pais, até a raiz do git) e
  mostra, para cada linguagem ou ferramenta, a versão pedida, de onde ela veio e se
  a máquina já a atende. Depois monta um plano com o que falta e instala só depois
  da mesma revisão e confirmação do `install`. Flags: `--yes`, `--pin` e `--check`
  (só relata e sai com código diferente de zero se faltar algo).
- Fontes de versão lidas, da mais forte para a mais fraca:
  - arquivos de versão: `mise.toml`/`.mise.toml`, `.tool-versions`, `.nvmrc`,
    `.node-version`, `.python-version`, `.go-version`, `.java-version`,
    `.sdkmanrc`, `rust-toolchain`/`rust-toolchain.toml`;
  - manifestos com faixa: `package.json` (`engines`), `pyproject.toml`
    (`requires-python`, `tool.poetry.dependencies.python`), `runtime.txt`,
    `go.mod` (`go`/`toolchain`), `global.json` (.NET), `pom.xml` e
    `build.gradle(.kts)` (versão do Java);
  - gerenciador de pacotes: `packageManager` do `package.json` e os lockfiles
    (`pnpm-lock.yaml`, `bun.lock`/`bun.lockb`, `uv.lock`), que pedem pnpm, bun ou uv;
  - requisito do framework: uma tabela no catálogo associa versões de frameworks
    (Next.js, Nuxt, Angular, Vite, Astro, SvelteKit, Django...) à faixa mínima da
    linguagem. Só vale quando o projeto não declara a versão da linguagem.
- Como uma faixa vira versão: se a versão ativa no diretório já atende, nada é
  instalado. Senão, se uma versão já instalada pelo mise atende, ela é reaproveitada.
  Senão, vale a primeira linha do catálogo que satisfaz a faixa e, se nenhuma
  satisfaz, a maior versão estável disponível no mise.
- A instalação não troca o padrão global: usa `mise install <ferramenta>@<versão>`
  (e `rustup toolchain install` para Rust). O `mise use -g` do `install` continua
  igual.
- Ativação: quando a versão vem de uma fonte que o mise não lê nessa máquina
  (manifesto, framework, `packageManager`, ou arquivo idiomático com a leitura
  desligada no mise), a revisão oferece gravar um `mise.toml` no projeto. A opção
  vem desmarcada, liga com `--pin` e tem backup, que o `restore` desfaz.
- TUI: aberta dentro de um projeto que pede versões ausentes, ela mostra antes do
  wizard ou do dashboard uma tela com o que o projeto pede e o que falta. Dali dá
  para ir direto à revisão desse plano ou seguir para o fluxo normal.
- Linguagens cobertas: as do catálogo instaladas pelo mise (node, python, go, java,
  dotnet, bun, pnpm, uv) e Rust pelo rustup. Ferramentas declaradas no projeto que
  não estão no catálogo aparecem no relatório como não gerenciadas.

Fora de escopo nesta mudança: PHP e Composer (`composer.json`, lerd e Flock),
Ruby e outras linguagens fora do catálogo, monorepos com vários manifestos (vale o
mais próximo do diretório), instalar as dependências do projeto (`npm install`,
`uv sync`...), alterar a configuração global do mise e instalação automática ao
entrar no diretório.

## Capabilities

### New Capabilities

- `project-requirements`: como o kanivet-cli descobre o que um projeto pede. Cobre
  quais arquivos são lidos e onde são procurados, a precedência entre as fontes, a
  interpretação de versões e faixas, a tabela de frameworks e o critério de "já
  atendido".
- `project-setup`: o que o kanivet-cli faz com esses requisitos. Cobre o comando
  `project` e suas flags, a resolução de faixa em versão instalável, os passos do
  plano (instalar sem trocar o global, fixar no `mise.toml`), as dependências (mise,
  rustup), o relatório e a tela da TUI.

### Modified Capabilities

Nenhuma. As specs existentes (`release-distribution`, `install-script` e
`cli-version`, ainda na change `public-release`) não mudam.

## Impact

- **Código novo**: pacote `internal/project` (busca dos arquivos, parsers e
  precedência), suporte a faixas em `internal/version` (sintaxe npm, PEP 440, Go e
  .NET), comando `internal/cli/project.go` e a tela de projeto na TUI
  (`internal/tui`).
- **Código alterado**: `internal/plan` (novos tipos de passo `runtime` e `pin`, que
  não são pulados quando o item já existe noutra versão), `internal/executor`
  (executa esses passos e faz backup do `mise.toml`), `internal/backend/mise.go` e
  `rustup.go` (comandos de instalação sem `-g`, `latest` e `ls-remote`),
  `internal/app/session.go` (requisitos do projeto na sessão) e
  `internal/tui/run.go` (tela inicial).
- **Catálogo**: novo arquivo da tabela de frameworks em `catalog/`, mapeamento de
  ferramenta de projeto para item (ex.: `nodejs` → `node`, `java` →
  `temurin-<n>`) e novas regras no `catalog lint`.
- **i18n**: mensagens novas em en e pt-BR em `internal/i18n/messages.go`.
- **Docs**: seção "Projetos" no README.
- **Dependências**: talvez um parser TOML (`pyproject.toml`, `mise.toml`,
  `rust-toolchain.toml`). O `go.mod` usa `golang.org/x/mod/modfile` ou leitura
  simples das diretivas.
