# Design

## Context

Ver proposal.md. O catálogo é declarativo e os backends `brew`, `mise` e `script`
já cobrem os dois itens. `depends_on` vale para todos os métodos do item, não por
SO, então um método que precise de runtime (Go, Node) puxaria esse runtime também
no macOS.

Fontes conferidas em 2026-12-22 e 2026-12-23:

| Item | macOS | Linux | Saída de `--version` |
|------|-------|-------|----------------------|
| glab | fórmula `glab` | mise `gitlab:gitlab-org/cli` | `glab 1.140.0 (...)` |
| tea | fórmula `tea` | script (binário de `dl.gitea.com`) | `Version: \e[1m0.16.0\e[0m\tgolang: ...` |

## Goals / Non-Goals

**Goals:**
- Dois itens novos, só YAML e testes, no mesmo padrão dos itens existentes
  (nota em en e pt-BR, sem sudo, detecção de versão).

**Non-Goals:**
- Mudar `gh`, os agentes de IA ou o OpenSpec.
- Novos backends.

## Decisions

### glab pelo backend `gitlab:` do mise
É o mapeamento do próprio registro do mise para `glab`: o projeto vive no GitLab,
então aqua/ubi/github não servem.

### tea por script no Linux
O tea vive no gitea.com, fora do alcance do aqua/ubi/github do mise. O backend
`go:code.gitea.io/tea` funcionaria, mas exigiria `depends_on: [go]`, e o Go
entraria também no plano do macOS. O `script` `inline` (roda em `sh -c`, POSIX):
1. mapeia `uname -m` para `amd64`/`arm64` e falha com mensagem em outras arquiteturas;
2. lê `tag_name` de `https://gitea.com/api/v1/repos/gitea/tea/releases/latest` com
   `sed` (sem depender de `jq`); a API devolve JSON compacto (`"tag_name":"v0.16.0"`);
3. baixa `https://dl.gitea.com/tea/<versão>/tea-<versão>-linux-<arch>` e o `.sha256`
   ao lado (formato `<hash>  <arquivo>`), e compara com `sha256sum` ou `shasum -a 256`;
4. só depois instala em `~/.local/bin/tea` com `install -m 0755`, sem sudo; o
   diretório temporário sai num `trap`.

Alternativa: `go:` com Go como dependência. Rejeitada pelo custo no macOS.

### Detecção por regex sobre `--version`
- glab: `glab (?:version )?([\d.]+)` (versões antigas imprimiam `glab version X`).
- tea: `([\d]+\.[\d]+\.[\d]+)`, que ignora os códigos ANSI de negrito que o tea põe
  em volta da versão, mesmo fora de terminal.

### Fora dos perfis
CLIs de forge dependem do forge que a pessoa usa; nenhum perfil os traz. O `gh`
continua nos perfis onde já está.

## Risks / Trade-offs

- [API ou CDN do Gitea fora do ar] → o script falha com código diferente de zero e a
  mensagem do `curl`; nada fica pela metade, porque o binário só vai para
  `~/.local/bin` depois do checksum.
- [O formato do JSON ou do `.sha256` muda] → a versão vazia e o checksum divergente
  têm mensagens próprias; o teste em container (tarefas) pega a regressão.
- [`minimum_release_age` do mise esconde a release mais nova do glab] →
  comportamento esperado do mise do usuário.
- [`kanivet-cli update` do tea] → o backend `script` reinstala a última release;
  não há checagem de "versão mais nova" para ele, como nos outros itens `script`.
