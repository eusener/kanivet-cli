# Tasks

## 1. glab

- [x] 1.1 Criar `catalog/items/glab.yaml` (categoria `git`, brew `glab`, mise `gitlab:gitlab-org/cli`, nota com `glab auth login`); verificar com `go run ./cmd/kanivet-cli catalog lint`
- [x] 1.2 Testar método por plataforma e extração de versão nos dois formatos (`internal/catalog/forges_test.go`); verificar com `go test ./internal/catalog/...`

## 2. tea

- [x] 2.1 Criar `catalog/items/tea.yaml` (brew `tea` no macOS; `script` `inline` no Linux: versão pela API do Gitea, arch por `uname -m`, checksum `.sha256`, `~/.local/bin`; nota com `tea login add`); verificar com `catalog lint` e `sh -n`
- [x] 2.2 Confirmar a saída real de `tea --version` e cobrir no teste; verificar com `go test ./internal/catalog/...`
  - Saída do tea 0.16.0: `Version: \x1b[1m0.16.0\x1b[0m\tgolang: 1.26.6\tgo-sdk: v1.2.0`.
- [x] 2.3 Rodar o script num Ubuntu 24.04 (`test/integration/Dockerfile.ubuntu`), como usuário comum, e confirmar `~/.local/bin/tea --version`
  - OK em aarch64 e amd64 (emulado), via `sh`: rc=0, tea 0.16.0.

## 3. Catálogo e documentação

- [x] 3.1 Atualizar a descrição da categoria `git` para citar os CLIs de forge; adicionar `tea` e `glab` a `moreItems`; testar que ficam fora dos perfis e que o `backend` mantém o `gh`; verificar com `go test ./...`
- [x] 3.2 Adicionar `tea` e `glab` à tabela de itens fora dos perfis no `README.md`; verificar lendo a tabela
- [ ] 3.3 Num Mac, instalar `glab` e `tea` pelo kanivet (`kanivet-cli install glab tea`) e confirmar detecção e versão em `kanivet-cli status`
