#!/usr/bin/env bash
# Teste de integração do `kanivet-cli project`: num container limpo (sem mise, sem node), um
# projeto com .nvmrc 20 e pyproject.toml requires-python >=3.11 recebe as versões que pede,
# fixadas no mise.toml, sem mudar o padrão global.
# Uso: test/integration/project.sh [ubuntu|debian|fedora|arch|opensuse]
# Precisa de Docker (ou Podman com CONTAINER=podman). Use GITHUB_TOKEN para evitar o limite
# de requisições da API do GitHub nos downloads do mise.
set -euo pipefail

distro=${1:-ubuntu}
engine=${CONTAINER:-docker}
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)

case "$(uname -m)" in
  x86_64 | amd64) goarch=amd64 ;;
  arm64 | aarch64) goarch=arm64 ;;
  *) echo "arquitetura não suportada: $(uname -m)" >&2; exit 1 ;;
esac

bin="$root/.build/kanivet-cli-linux-$goarch"
mkdir -p "$root/.build"
(cd "$root" && CGO_ENABLED=0 GOOS=linux GOARCH=$goarch go build -o "$bin" ./cmd/kanivet-cli)

image="kanivet-cli-it-$distro"
"$engine" build -q -t "$image" -f "$here/Dockerfile.$distro" "$here" >/dev/null

"$engine" run --rm \
  -e GITHUB_TOKEN="${GITHUB_TOKEN:-}" \
  -v "$bin:/usr/local/bin/kanivet-cli:ro" \
  "$image" bash -c '
    set -uo pipefail
    export PATH="$HOME/.local/bin:$HOME/.local/share/mise/shims:$PATH"
    app="$HOME/code/app"
    mkdir -p "$app/.git"
    echo 20 > "$app/.nvmrc"
    printf "[project]\nname = \"app\"\nrequires-python = \">=3.11\"\n" > "$app/pyproject.toml"
    cd "$app"

    rc=0
    fail() { echo "FALHOU: $*"; rc=1; }

    kanivet-cli project --check; check_rc=$?
    [ $check_rc -eq 3 ] || fail "project --check antes devia sair com 3 (saiu com $check_rc)"

    kanivet-cli project --yes --pin || fail "project --yes --pin saiu com $?"
    echo "--- mise.toml"
    cat "$app/mise.toml" || fail "mise.toml não foi criado"

    node_v=$(mise exec -- node --version 2>/dev/null)
    echo "node no projeto: $node_v"
    case "$node_v" in v20.*) ;; *) fail "node no projeto devia ser 20.x" ;; esac

    py_v=$(mise exec -- python3 --version 2>&1 | grep -o "[0-9][0-9.]*" | head -1)
    echo "python no projeto: $py_v"
    py_minor=$(echo "$py_v" | cut -d. -f2)
    { [ "$(echo "$py_v" | cut -d. -f1)" = 3 ] && [ "${py_minor:-0}" -ge 11 ]; } || fail "python no projeto devia ser >= 3.11"

    # Fora do projeto o padrão global não mudou: o project não define versão global.
    cd "$HOME"
    global_node=$(mise current node 2>/dev/null)
    echo "node global: ${global_node:-(nenhum)}"
    [ -z "$global_node" ] || fail "o project não devia definir um node global ($global_node)"

    cd "$app"
    kanivet-cli project --check || fail "project --check depois devia sair com 0 (saiu com $?)"
    exit $rc
  '
