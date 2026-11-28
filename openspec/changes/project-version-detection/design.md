# Design

## Context

- O motor é `detect` → `plan.Build` → `executor`, orquestrado por `app.Session`,
  que é compartilhada pela CLI e pela TUI. A seleção já aceita uma linha por item
  (`Selection.Versions`, `--version node=24`), mas é sempre uma linha só por item, e
  o backend do mise instala com `mise use -g` (`internal/backend/mise.go`).
- O executor pula um passo `install` quando o item já está presente
  (`satisfied(r.det.DetectItem(...))` em `internal/executor/executor.go`). Instalar
  node 20 com o node 22 presente seria pulado como "já presente". O passo do
  projeto, portanto, não pode ser um `KindInstall`.
- A detecção roda os comandos `detect` do catálogo pelo `runner`. O PATH da
  sessão já inclui `~/.local/share/mise/shims` (`withToolPaths`), e `runner.Cmd`
  tem `Dir`. Rodar `node --version` com `Dir` no projeto devolve a versão que o mise
  ativa ali.
- No mise atual (2026.11), `idiomatic_version_file_enable_tools` vem vazio: o mise
  não lê `.nvmrc`, `.python-version` etc. sem configuração. Por isso arquivo
  idiomático também entra na oferta de fixar (spec `project-setup`).
- O backup e o restore de arquivos já existem (`configs.Applier.BackupFile` e
  `state` com o registro por run). O `restore` desfaz o que foi para o backup.
- Dependências atuais: cobra, bubbletea/lipgloss, yaml.v3. Não há parser TOML.

## Goals / Non-Goals

**Goals:**
- Um pacote puro (`internal/project`), sem executar nada, que devolve os requisitos
  a partir de um `fs.FS` e de um caminho. Assim os parsers são testáveis com
  `fstest.MapFS`.
- Resolução e estado (que executam comandos) ficam fora do pacote de leitura,
  atrás do `runner`, para os testes usarem o `runner/fake.go`.
- Reaproveitar a revisão, a execução, o journal, o resume e o resumo do install,
  sem fluxo paralelo.

**Non-Goals:**
- Não gravar as versões do projeto em `state.json` como itens "nossos". O mise e o
  rustup são a fonte da verdade das versões instaladas. O `uninstall node` continua
  removendo todas as versões (`mise uninstall --all`), como hoje.
- Não mexer na detecção global de `status`/`install`.

## Decisions

### Pacote `internal/project` com fontes registradas
Cada fonte é uma `Source { Name; Files []string; Rank int; Parse(path, data) ([]Req, []Warning) }`,
com uma lista ordenada pelo `Rank` da precedência da spec. `Scan(fsys, start, stop)`
sobe do diretório inicial até o `.git` (ou para antes do `$HOME`), guarda o arquivo
mais próximo de cada fonte, roda os parsers e consolida por ferramenta. O resultado
é `Report { Reqs []Req; Unmanaged []Unmanaged; Conflicts; Warnings }`. Cada
`Req { Tool, ItemID, Spec (exata|prefixo|alias|faixa|qualquer), Source, Path, Extra (componentes do rust) }`.
- Alternativa: delegar ao `mise ls --current --json` no diretório. Ele não lê
  manifestos nem frameworks, exige `mise trust` para `mise.toml` e só funciona com
  o mise instalado. Ler os arquivos nós mesmos funciona antes de o mise existir,
  que é justamente quando instalamos o mise.

### Faixas em `internal/version`
Um tipo `Constraint` com `Parse(syntax, s)` e `Check(v) bool`, normalizado para uma
lista de OR de AND de comparadores (`>=`, `<`, `=`, `!=`), com tradutores para npm,
PEP 440, `go.mod` (mínimo) e `rollForward` (`latestPatch` → mesma faixa de feature `<x.y.(z+1)00`,
`latestFeature` → `<x.(y+1)`, `latestMinor` → `<x+1`, `latestMajor` → sem teto,
`disable` → exata). Usa o `Compare` que já existe.
- Alternativa: `Masterminds/semver`. Cobre o npm mas não o PEP 440, e exige versões
  com três partes. Um tradutor próprio, pequeno e com tabela de testes, cobre as
  quatro sintaxes de uma vez.

### TOML: dependência `github.com/BurntSushi/toml`
`pyproject.toml`, `mise.toml` e `rust-toolchain.toml` exigem um parser de verdade
(tabelas aninhadas, strings multilinha). O BurntSushi é puro Go, sem cgo, estável e
pequeno. JSON (`package.json`, `global.json`) usa `encoding/json`. `go.mod` é lido
linha a linha (`go`/`toolchain`), sem `x/mod`. `pom.xml` e `build.gradle` usam
regex sobre as propriedades citadas na spec: é intencionalmente raso.
- Alternativa: regex também para TOML. Quebra com seções como
  `[tool.poetry.dependencies]` e valores em tabela inline.

### Tabela de frameworks e aliases no catálogo
Um novo `catalog/project.yaml`, carregado por `catalog.Load` e embutido como o
resto. Ele traz:
- `aliases`: nome da ferramenta no projeto → item (`nodejs: node`, `golang: go`,
  `python: python`, `java: java`, `dotnet-core: dotnet`...);
- `java_vendor`: prefixo aplicado a versão Java sem fornecedor (`21` →
  `temurin-21`), coerente com as linhas do item `java`;
- `frameworks`: `{ ecosystem: npm|pypi, package, versions: [{range, requires: {item: faixa}}] }`.

O `catalog lint` passa a validar que os aliases apontam para itens existentes, que
as faixas são interpretáveis e que cada item de `requires` é instalado por mise ou
rustup. Manter isso como dado (e não como código Go) segue o padrão do projeto: o
catálogo é declarativo.

### Estado: sem executar nada dentro do projeto
`project.Evaluate(ctx, runner, report, dir)`:
1. pergunta ao gerenciador o que ele pede para o diretório (`mise current <pkg>` com
   `Cmd.Dir = dir`, que não instala nada). Se essa versão está instalada e satisfaz, o
   estado é `ok`;
2. senão, roda o `detect.command` do item **no `$HOME`** e extrai a versão com o
   `version_regex`. É a versão global, que também vale no projeto quando ele não fixa
   nenhuma. Se satisfaz, o estado é `ok`;
3. senão, consulta as versões instaladas (`mise ls --installed --json <pkg>`,
   `rustup toolchain list`). Se alguma satisfaz, o estado é `installed`, com a maior delas;
4. senão, `missing`.

O rust não usa os passos 1 e 2: o rustup ativa sozinho o toolchain do `rust-toolchain.toml`,
então "instalado" equivale a "ativo".
"Satisfazer" uma versão exata ou um prefixo é casar por prefixo de componentes
(`20` casa `20.11.1`). Um alias (`lts`) é resolvido com `mise latest node@lts`
antes da comparação.

Por que não rodar `node --version` dentro do projeto (a primeira versão deste design): no
teste manual, o `node` do PATH era o wrapper do lerd (`~/.local/share/lerd/bin/node`), que
roda `mise install node@<.nvmrc>` toda vez que é chamado num diretório com `.nvmrc`. Abrir
a TUI num projeto instalava a versão antes de qualquer revisão. O mesmo vale para a
detecção geral (`detect.Detector`), que passa a rodar no `$HOME`: chamada de dentro de um
projeto, ela também acionava o wrapper.
- Alternativa: só versões instaladas, sem estado "ativa". Mais simples, mas um projeto já
  atendido pelo `mise.toml` apareceria como "instalada, não ativa".

### Resolução de faixa em versão
Só para requisitos `missing` e com faixa: para cada linha em `Method.Versions`
(na ordem do catálogo), roda `mise latest <pkg>@<linha>` e testa a faixa. A
primeira que passa é a escolhida, e o plano mostra a linha (`22`) e não o patch,
como no install. Se nenhuma linha passa, roda `mise ls-remote <pkg>`, descarta
pré-releases e pega a maior que satisfaz. As chamadas de rede têm o timeout da
detecção, e os resultados ficam em cache por sessão. Faixa "qualquer versão" (só o
lockfile) com o item ausente usa a linha padrão do catálogo.
Quando o `mise latest` falha (o mise ainda não existe e entra no próprio plano, ou não há
rede), a linha vale se o topo dela (`<linha>.99999.99999`) satisfaz a faixa. É o equivalente
offline de "a versão mais nova da linha satisfaz", e quem resolve o patch é o `mise install
<pkg>@<linha>` na execução. O teste de integração achou esse caso: numa máquina limpa, a
faixa do `pyproject.toml` ficava sem versão porque não havia mise para consultar.
- Alternativa: comparar a faixa com a linha como texto (`22` ⊂ `>=20 <23`). É
  ambíguo para `^20.11` contra a linha `20`. Resolver a linha para uma versão
  concreta elimina o caso.

### Novos tipos de passo: `runtime` e `pin`
Em `internal/plan`:
- `KindRuntime`, com ID `runtime:<item>@<versão>`, `ItemID` = item e comandos do
  backend: novo método opcional `RuntimeInstaller.InstallVersion(m, version, p)`
  no mise (`mise install <pkg>@<versão>`, com `GOTOOLCHAIN=auto` quando aplicável)
  e no rustup (`rustup toolchain install <ch> [--component c]... [--target t]...`).
  Não marca posse do item no `state`.
- `KindPin`, com ID `pin:<item>`, um `FileChange{Target: <dir>/mise.toml}` para o
  backup e o comando `mise use --path <dir>/mise.toml <pkg>@<versão>` com
  `Dir = dir`. Depende do passo `runtime` do mesmo item, quando ele existe.

`plan.Build` ganha `Selection.Project *ProjectSelection { Dir; Reqs (resolvidos); Pin map[item]bool }`.
Os requisitos `missing` viram `runtime`. Se o item ou o gerenciador estão ausentes,
o fechamento de dependências existente adiciona o `install:mise` (ou `install:rust`
para o rustup), e o `runtime` depende dele. Quando o próprio item está ausente
(nenhum node), só o `runtime` é criado: não instalamos a linha global padrão, de
acordo com "sem trocar o global". A exceção é o rust, em que o `install:rust`
instala o rustup com o toolchain padrão (comportamento atual do item), e o
`runtime` instala o toolchain do projeto.

No executor, `KindRuntime` roda os comandos sem o atalho `satisfied` (o
`mise install` já é idempotente). `KindPin` chama `Ap.BackupFile(target)` e depois
roda o comando. O registro do backup no journal faz o `restore` funcionar sem
código novo. Se o arquivo não existia, o backup registra "criado", e o restore o
apaga, como já acontece com configs.
- Alternativa: renderizar o `mise.toml` por template, como as configs. Teria que
  mesclar TOML existente à mão. O `mise use --path` já mescla e preserva o resto do
  arquivo.

### Sessão e CLI
`app.Session.Project(ctx, dir) (*project.Report, error)` faz scan + evaluate, só
com chamadas locais. `Session.ProjectPlan(ctx, report, pin)` resolve as faixas (a
parte que usa rede) e chama `Session.Plan` com a seleção `Project`. O `--check` usa
só o primeiro: sem rede, e a coluna "versão a instalar" mostra a versão pedida. `internal/cli/project.go`
reaproveita o fluxo de confirmação e execução do `install`, extraído para uma
função comum (`confirmAndRun`), com as flags `--yes`, `--pin`, `--check` e `--json`.
O código de saída 3 do `--check` é novo e fica documentado no `--help` e no README.

### TUI
Uma `ScreenProject` nova. `initialModel` chama `s.Project(ctx, cwd)` em goroutine
junto com a detecção. Se houver run interrompido, nada muda. Se houver requisito
`missing`, a tela inicial passa a ser `ScreenProject`, com o "voltar" apontando para
o `StartScreen` de antes. Teclas: `enter` monta o plano (`planMsg`) e abre a
`ScreenReview` com um toggle "fixar no mise.toml" por item elegível (desmarcado).
`esc`/`tab` segue para o fluxo normal. Os grupos de revisão (`app/groups.go`) ganham
`GroupRuntime` e `GroupPin`. O cwd vem do `os.Getwd()` em `cli.Execute`, guardado
na sessão para os testes poderem injetar outro.

## Risks / Trade-offs

- [A tabela de frameworks envelhece] → Ela fica no catálogo, com testes de lint, e
  só vale quando o projeto não declara a linguagem. Uma faixa desatualizada gera no
  máximo uma versão mais nova que o necessário.
- [`mise latest`/`ls-remote` exigem rede e são lentos] → Só rodam para requisitos
  `missing` com faixa, com timeout e cache. Sem rede, o requisito mostra erro de
  resolução no relatório e o resto do plano segue.
- [Abrir a TUI fica mais lento dentro de projetos] → A leitura de arquivos é local
  e barata. A detecção no diretório roda em paralelo com a detecção global, e a
  resolução de rede só acontece quando o usuário pede o plano (enter na tela de
  projeto).
- [`mise.toml` criado pelo kanivet-cli pode pedir `mise trust`] → O `mise use
  --path` marca como confiável o arquivo que ele grava. O resumo lembra o
  `mise trust` quando o arquivo já existia e não era confiável.
- [Item ausente sem versão global] → Depois de `project` numa máquina sem node,
  `node` só existe dentro do projeto (se fixado) ou via `mise exec`. O resumo diz
  isso e sugere `kanivet-cli install node` para ter um padrão global.
- [Parsers rasos de `pom.xml`/`build.gradle`] → Leem só as propriedades citadas.
  Valores com variáveis (`${java.version}` indireto) viram aviso, não requisito.

## Migration Plan

Mudança aditiva. Nenhum comando existente muda de comportamento, `state.json` não
muda de formato, e a TUI só muda dentro de diretórios de projeto com requisito
faltando. Um journal antigo sem os tipos `runtime`/`pin` continua sendo lido.
Rollback é reverter o binário.

## Open Questions

- Faixas exatas da primeira versão da tabela de frameworks (quais versões de Next,
  Nuxt, Angular, Vite, Astro, SvelteKit e Django, e os mínimos de cada uma). Saem
  da documentação de cada projeto na hora de implementar, sem mudar a abordagem.
