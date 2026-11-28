# Tasks

## 1. Faixas de versão

- [x] 1.1 Criar `version.Constraint` em `internal/version` (OR de AND de comparadores, sobre o `Compare` existente) com `Check(v)` e casamento por prefixo para versões parciais (`20` casa `20.11.1`), e verificar com testes de tabela em `go test ./internal/version`
- [x] 1.2 Implementar os tradutores npm (`^`, `~`, `x`, hífen, `||`), PEP 440 (`~=`, `==3.12.*`, `!=`, vírgula), mínimo do `go.mod` e `rollForward` do `global.json` (`latestPatch`, `latestFeature`, `latestMinor`, `latestMajor`), com erro para entrada ilegível, e verificar com os cenários de "Sintaxe das faixas" da spec `project-requirements` como testes

## 2. Dados do catálogo

- [x] 2.1 Adicionar `catalog/project.yaml` (aliases, `java_vendor`, frameworks) e o tipo correspondente em `internal/catalog/types.go`, carregado por `catalog.Load` e pelo embed, e verificar com `go test ./internal/catalog` (incluindo o teste do catálogo embutido)
- [x] 2.2 Preencher a tabela de frameworks (Next.js, Nuxt, Angular, Vite, Astro, SvelteKit, Django) com as faixas mínimas da documentação de cada um, citando a fonte num comentário YAML por entrada, e verificar que `kanivet-cli catalog lint` passa
- [x] 2.3 Estender o `catalog lint` (`internal/catalog/lint.go`): alias para item inexistente, faixa ilegível na tabela e item de `requires` que não usa mise ou rustup. Verificar com casos novos em `lint_test.go` e em `internal/catalog/testdata`

## 3. Leitura dos arquivos do projeto

- [x] 3.1 Adicionar a dependência `github.com/BurntSushi/toml` e criar `internal/project` com `Source`, `Req`, `Report` e `Scan(fsys, start, stop)` (subida até o `.git`, parada antes do `$HOME`, arquivo mais próximo por fonte), e verificar com `fstest.MapFS` os cenários de "Busca dos arquivos do projeto"
- [x] 3.2 Implementar as fontes de arquivos de versão (`mise.toml`, `.mise.toml`, `.tool-versions`, `.nvmrc`, `.node-version`, `.python-version`, `.go-version`, `.java-version`, `.sdkmanrc`, `rust-toolchain`, `rust-toolchain.toml`) com o mapeamento por alias e o prefixo `java_vendor`, e verificar com os cenários de "Arquivos de versão" e "Mapeamento para itens do catálogo"
- [x] 3.3 Implementar as fontes de manifesto (`package.json` engines, `pyproject.toml`, `runtime.txt`, `go.mod`, `global.json`, `pom.xml`, `build.gradle(.kts)`), com aviso para arquivo inválido ou valor indireto, e verificar com os cenários de "Manifestos com faixa de versão"
- [x] 3.4 Implementar `packageManager` e os lockfiles (`pnpm-lock.yaml`, `bun.lock`, `bun.lockb`, `uv.lock`), com ferramentas fora do catálogo (yarn) em `Unmanaged`, e verificar com os cenários de "Gerenciador de pacotes do projeto"
- [x] 3.5 Implementar a inferência por framework (menor versão permitida pela faixa da dependência, aplicada só sem declaração da linguagem) e a consolidação por precedência com a lista de conflitos, e verificar com os cenários de "Requisito inferido pelo framework" e "Precedência entre as fontes"
- [x] 3.6 Criar fixtures de projeto em `internal/project/testdata` (node+pnpm, python+uv, go com toolchain, rust, .NET, Java Maven, misto com ruby/php) e um teste de golden do `Report`, e verificar com `go test ./internal/project`

## 4. Estado e resolução

- [x] 4.1 Implementar `project.Evaluate` (detecção com `Cmd.Dir` no projeto, `mise ls --installed --json`, `rustup toolchain list`, alias via `mise latest`) que devolve `ok`/`installed`/`missing`, e verificar com o `runner/fake.go` os cenários de "Estado de cada requisito"
- [x] 4.2 Implementar a resolução de faixa (linhas de `Method.Versions` via `mise latest <pkg>@<linha>`, fallback para `mise ls-remote` sem pré-releases, erro "nenhuma versão satisfaz", "qualquer versão" = linha padrão, timeout e cache por sessão), e verificar com o runner falso os cenários de "Resolução da versão a instalar"
- [x] 4.3 Ler `idiomatic_version_file_enable_tools` (`mise settings get ... --json`, vazio quando o mise não existe) para marcar quais requisitos podem ser fixados, e verificar com testes para mise ausente, lista vazia e lista com `node`
- [x] 4.4 Garantir que ler e avaliar um projeto não instala nada (achado no teste manual: o wrapper `node` do lerd instala a versão do `.nvmrc` ao rodar): a versão ativa vem do `mise current` no projeto e o detect roda no `$HOME`, inclusive na detecção geral (`detect.Detector`). Verificar com `TestEvaluateRunsNothingInsideProject`, `TestEvaluateMiseCurrent*`, `TestMiseCurrent` e `TestDetectRunsInHome`

## 5. Plano e execução

- [x] 5.1 Adicionar `InstallVersion` ao mise (`mise install <pkg>@<v>`, `GOTOOLCHAIN=auto` para `go:`) e ao rustup (`rustup toolchain install <ch>` com `--component`/`--target`), e verificar em `backend_test.go` os comandos gerados e que nenhum usa `-g` ou `default`
- [x] 5.2 Adicionar `KindRuntime`, `KindPin` e `Selection.Project` em `internal/plan`. Os requisitos `missing` viram `runtime:<item>@<v>`, com dependência do `install:mise`/`install:rust` quando ausentes, sem `install:<item>` global, e `pin:<item>` só para os elegíveis marcados. Verificar em `plan_test.go` os cenários de "Instalação sem trocar o padrão global" e "Dependências do gerenciador"
- [x] 5.3 Tratar os novos tipos no `internal/executor`: `runtime` sem o atalho `satisfied` e sem posse no `state`, e `pin` com `BackupFile` antes do `mise use --path`. Verificar em `executor_test.go` que o passo roda com outra versão presente, que o dependente é pulado quando o mise falha e que o backup é registrado no journal
- [x] 5.4 Verificar o restore de um `pin`: com um teste em `internal/cli` (ou `internal/configs`), `kanivet-cli restore <run>` devolve o `mise.toml` anterior e apaga o arquivo quando o run o criou
- [x] 5.5 Adicionar `GroupRuntime` e `GroupPin` em `internal/app/groups.go`, com rótulos que mostram versão, origem e comando, e verificar com `groups_test.go`

## 6. Sessão e CLI

- [x] 6.1 Adicionar `Session.Project(ctx, dir)` (scan + evaluate, só local) e `Session.ProjectPlan(ctx, report, pin)` (resolução + plano), com o cwd injetável na sessão, e verificar com `session_test.go`
- [x] 6.2 Extrair de `install.go` o fluxo comum de confirmação, execução e resumo e criar `internal/cli/project.go` com `[dir]`, `--yes`, `--pin`, `--check` (saída 3 com `missing`) e `--json`, registrado no root, e verificar em `cli2_test.go` todos os cenários de "Comando project", "Modo de verificação" e "Saída em JSON"
- [x] 6.3 Renderizar o relatório (requisitos, origem relativa, estado, versão, conflitos, não gerenciados, avisos e a dica de `--pin` ou do comando de ativação no resumo), com mensagens en e pt-BR em `internal/i18n/messages.go`, e verificar com `go test ./internal/cli ./internal/i18n`, incluindo o teste de cobertura
- [x] 6.4 Verificar que `go test ./internal/cli` continua passando sem mudança nos testes de `install`, `plan` e `status` existentes (comportamento atual preservado)

## 7. TUI

- [x] 7.1 Criar `ScreenProject` em `internal/tui` (relatório, `enter` para revisar, `esc`/`tab` para seguir), com a detecção do projeto em paralelo à inicial e o run interrompido com prioridade em `initialModel`, e verificar com testes de modelo para os cenários de "Tela de projeto na TUI"
- [x] 7.2 Adicionar na revisão o toggle "fixar no mise.toml" por item elegível (desmarcado) e mostrar os passos de projeto no resumo, e verificar com testes de golden (`testdata/*.golden`) para a tela de projeto, a revisão e o resumo
- [x] 7.3 Verificar à mão com `go build ./cmd/kanivet-cli` num projeto de teste (`.nvmrc` 20 sem node 20): a TUI abre na tela de projeto, revisar instala o node 20 sem trocar o global (`mise ls node`) e, no `$HOME`, a TUI abre como antes

## 8. Documentação e integração

- [x] 8.1 Adicionar ao README a seção "Projetos" (fontes lidas e precedência, `project`, `--check`, `--pin`, código de saída 3, o que fica fora: PHP, Ruby, monorepos) e a linha do comando no bloco "CLI", e verificar que os comandos documentados rodam como escrito
- [x] 8.2 Adicionar um cenário a `test/integration` (container Ubuntu): projeto com `.nvmrc` 20 e `pyproject.toml` `>=3.11`, `kanivet-cli project --yes --pin`, e conferir `node --version` e `python3 --version` dentro do projeto, o global intacto fora dele e `project --check` com código 0. Verificar com `test/integration/run.sh`
- [x] 8.3 Rodar `go vet ./...`, `go test ./...` e `kanivet-cli catalog lint` e verificar que tudo passa

## Workflow follow-up

- Arquivar a change (`openspec archive project-version-detection`) depois da revisão do PR, criando as specs `project-requirements` e `project-setup` em `openspec/specs/`.
