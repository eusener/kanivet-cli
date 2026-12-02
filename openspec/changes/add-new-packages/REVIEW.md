---
change: add-new-packages
---

# Revisão elephant-goldfish

## Rodada 1 · 2026-12-02

Rodada feita com três itens (herdr-app, laravel-rust e dbeaver), antes de o usuário
pedir terminal-browser e openspec. Os dois entraram depois, já seguindo as
respostas abaixo (tasks 4 e 5).

- [x] **[bloqueante]** (tasks.md 2.1/2.2, spec "Detecção do laravel-rust") Se a saída real de `laravel --version` não trouxer "Laravel CLI", o que acontece? E sem `version_regex`, o código de saída 0 de qualquer binário não faria o item contar como instalado?
  - Elephant: no código (`internal/detect/detect.go`), o regex só extrai a versão, e quem decide se o item está presente é o código de saída. Agora o próprio comando de detecção filtra com `grep 'Laravel CLI'`, e o filtro nunca é retirado. A tarefa 2.1 tem uma regra de decisão: sem `Laravel CLI` na saída, a implementação para e a spec é atualizada; sem versão, só o regex cai. Artefatos atualizados: `design.md` (laravel-rust, detecção), `tasks.md` (2.1, 2.2) e `spec.md` (cenário "Outro binário no caminho").
- [x] **[importante]** (tasks.md 2.3b) O teste com o FakeRunner só prova que o caminho absoluto é usado, não que `Laravel Installer` naquele caminho seja rejeitado.
  - Elephant: incluí a 2.4, que roda o comando de detecção de verdade com `sh -c` contra um `~/.laravel/bin/laravel` falso que imprime `Laravel Installer 5.9.0` e espera código diferente de zero. Artefatos atualizados: `tasks.md` (2.3, 2.4) e `spec.md`.
- [x] **[importante]** (design.md laravel-rust) Rust abaixo de 1.99 já instalado conta como `rust` presente e o instalador do Laravel falha. Como o item reage?
  - Elephant: o método virou `script` `inline`, que confere `rustc` ≥ 1.99 antes do instalador e falha com uma mensagem que sugere `rustup update stable`. Rodar `rustup update` automaticamente e usar `min_version` no `rust` foram rejeitados, com o motivo escrito no design. Artefatos atualizados: `spec.md` (requisito "Rust mínimo do laravel-rust"), `design.md` e `tasks.md` (2.2, 2.5).
- [x] **[importante]** (tasks.md 2.4 antiga) O "se o laravel-rust entrar no conjunto testado" deixava a linha do PATH sem teste obrigatório.
  - Elephant: a 2.5 agora é um teste obrigatório em `shellinit_test.go`, com e sem o item. A spec ganhou o cenário "Linha no init do shell". Artefatos atualizados: `tasks.md` e `spec.md`.
- [x] **[importante]** (design.md / tasks 3.1) Os `script` de apt e dnf não citavam `when`, e a URL da chave apt não estava fixada.
  - Elephant: o design tem uma tabela com a ordem e os `when` exatos de cada método, a URL da chave (`https://dbeaver.io/debs/dbeaver.gpg.key`) e a explicação de por que o `system` só com `pacman=` não casa em apt, dnf ou zypper. Artefatos atualizados: `design.md` (dbeaver) e `tasks.md` (3.1).
- [x] **[importante]** (design.md dbeaver) Chave apt e RPM sem verificação de integridade, rodando como root.
  - Elephant: a decisão está escrita no design. No apt, os pacotes são verificados pela chave baixada por HTTPS do dbeaver.io, o mesmo modelo do `vscode`. No dnf, o RPM vem por HTTPS, sem gpgcheck, no mesmo nível dos `curl | sh` já aceitos. Fingerprint e SHA256 não são fixados, e o motivo também está no design. Artefato atualizado: `design.md`.
- [x] **[importante]** (design.md) O instalador do herdr-app instala o herdr-core, e o do Laravel edita o rc do shell, sem aviso ao usuário.
  - Elephant: os dois efeitos viraram nota obrigatória dos itens, com cenário na spec. Artefatos atualizados: `spec.md` (requisitos dos itens herdr-app e laravel-rust) e `design.md` (riscos).
- [x] **[importante]** (INTENT vs. design, dbeaver) zypper e dnf arm64 indisponíveis: quem decidiu?
  - Elephant: é premissa do autor, porque não há pacote oficial nesses casos e o kanivet-cli não tem backend Flatpak. Ficou registrada no INTENT, com a possibilidade de rever se o usuário quiser Flatpak, e virou cenários na spec ("openSUSE" e "Fedora arm64"). Artefatos atualizados: `INTENT.md` e `spec.md`.
- [x] **[importante]** (spec herdr-app, tasks 1.x) Linux arm64 e "sem ambiente gráfico" não tinham cenário nem teste. E `macARM` existe?
  - Elephant: o instalador oficial publica `linux-aarch64`, como mostra o script lido. `macARM` e `linuxSystemd` existem em `internal/catalog/embedded_test.go`, e a convenção no topo do tasks.md diz isso. Incluí cenários e testes para Linux arm64 e para Linux sem ambiente gráfico, no herdr-app e no dbeaver. Artefatos atualizados: `spec.md` e `tasks.md` (1.2, 3.2).
- [x] **[importante]** (tasks 1.4, 2.5, 3.3 antigas) As verificações manuais não tinham ambiente nem critério de término, a do dbeaver não usava o kanivet-cli, e o dnf, o pacman e o macOS nunca eram exercitados.
  - Elephant: o ambiente está definido: esta máquina e containers podman `ubuntu:24.04` e `fedora:41`. A tarefa só é marcada com a saída colada logo abaixo dela, e sem rede fica aberta. Incluí a 3.4 (dnf) e a 3.5 (instalação real do dbeaver pelo kanivet-cli, com pacman). O macOS e o Linux arm64 ficam só com os testes automatizados, e essa limitação está registrada no INTENT e no design. Artefatos atualizados: `tasks.md`, `design.md` (seção Verificação) e `INTENT.md`.
- [x] **[menor]** (detecção do dbeaver) E se o deb não criar link em `/usr/bin`?
  - Elephant: a detecção também procura `/usr/share/dbeaver-ce/dbeaver`, e as tarefas 3.3 e 3.4 confirmam o nome real e ajustam a detecção se for preciso. Artefatos atualizados: `spec.md`, `design.md` e `tasks.md`.
- [x] **[menor]** (tasks 1.3, 4.1 antigas) Não estava definido que diff dos goldens é aceitável, nem como conferir o README.
  - Elephant: a 6.2 diz quais linhas podem mudar e que qualquer outra diferença é bug. A 6.3 tem verificação com `grep -c` por nome e com `git diff`. Artefato atualizado: `tasks.md`.
- [x] **[menor]** (spec "Perfis inalterados") O requisito só era verificado com `grep` manual.
  - Elephant: virou o teste automatizado 6.1, que cobre `items`, `exclusive`, `exclusive_by_os` e `extras`. Artefatos atualizados: `tasks.md` e `spec.md`.
- [x] **[menor]** (spec "Nota visível") O cenário dizia que a nota aparece no `kanivet-cli list`.
  - Elephant: não procede no código. O `list` mostra id, categoria e descrição, e a nota aparece no detalhe e no resumo da TUI (`internal/tui/itemlist.go`, `summary.go`). Os cenários agora falam do detalhe na TUI. Artefato atualizado: `spec.md`.

## Rodada 2 · 2026-12-02

Verificação das respostas da rodada 1, já com os cinco itens.

- [x] **[importante]** (tasks.md 2.1) A 2.1 não exige Rust 1.99+ e Node antes de instalar o Laravel CLI, e pode falhar por um motivo que não é o da regra de decisão.
  - Elephant: a 2.1 passou a ter uma pré-condição explícita (`rustc` ≥ 1.99 e Node; nesta máquina há rustc 1.99.1 e Node 22). Artefato atualizado: `tasks.md` (2.1).
- [x] **[importante]** (REVIEW vs. design, herdr-app) A evidência de `linux-aarch64` e da recusa de Mac Intel estava só no REVIEW.
  - Elephant: está registrada no design, com o que o script faz, e a 1.1 confere o script de novo antes do YAML. Artefatos atualizados: `design.md` (herdr-app) e `tasks.md` (1.1).
- [x] **[importante]** (spec terminal-browser) "nas arquiteturas que esse instalador publica" deixava a spec indefinida.
  - Elephant: a spec agora afirma macOS e Linux, em amd64 e arm64, com cenário de macOS arm64. O design diz que, se a 4.1 achar recusa, a spec é atualizada pelo fluxo de update. Artefatos atualizados: `spec.md` e `design.md`.
- [x] **[menor]** (openspec e terminal-browser sem revisão própria) Faltavam arm64 do openspec e indisponibilidade no macOS sem Homebrew. Faltava Linux sem Node no terminal-browser.
  - Elephant: incluí cenário e teste de Linux arm64 para o openspec, porque o standalone publica x64 e arm64. O macOS sem Homebrew não procede: o backend `brew` aceita qualquer macOS (`internal/backend/brew.go`), como nos outros itens. O terminal-browser não depende de Node, então não há o que testar. Artefatos atualizados: `spec.md`, `design.md` e `tasks.md` (5.2).
- [x] **[menor]** (tasks 4.4/5.3) Nenhuma instalação real do terminal-browser e do openspec pelo kanivet-cli, só leitura do que já existe.
  - Elephant: incluí a 4.4 e a 5.3, que instalam pelo kanivet-cli num container `ubuntu:24.04` (a do openspec sem Node) e verificam o `status` na mesma execução. A leitura do que já existe nesta máquina passou para a 4.5 e a 5.4. Artefato atualizado: `tasks.md`.

## Decisões na implementação · 2026-12-02

Ao ler os instaladores (tarefas 1.1, 2.1 e 4.1), apareceram efeitos colaterais que os artefatos não previam. O usuário decidiu:

- [x] **[importante]** (laravel-rust) O instalador (cargo-dist) edita `.profile`, `.bashrc` e `.zshrc`. Desligar?
  - Elephant (decisão do usuário): sim. O instalador roda com `LARAVEL_CLI_NO_MODIFY_PATH=1`, o PATH fica só no init do kanivet-cli e a nota deixa de falar da edição do rc. Artefatos atualizados: `spec.md` (requisito de instalação e cenário "rc do usuário intocado"), `design.md`, `INTENT.md` e `tasks.md` (2.2).
- [x] **[importante]** (terminal-browser) O instalador roda `terminal-browser setup` (skills de agentes), que o INTENT deixava fora do escopo.
  - Elephant (decisão do usuário): manter o comportamento oficial. A nota avisa do setup. Artefatos atualizados: `INTENT.md` (fora de escopo), `spec.md`, `design.md` e `tasks.md` (4.2).
- [x] **[importante]** (tasks 1.3, 2.6 e 3.5) Instalar de verdade nesta máquina?
  - Elephant (decisão do usuário): não. As três tarefas ficam abertas, e a instalação real é verificada só em containers. Artefato atualizado: `INTENT.md`.
- [x] **[importante]** (terminal-browser, tarefa 4.4) Num Linux sem as bibliotecas do Electron, a instalação termina sem erro, mas o programa não abre e o item aparece ausente. O que fazer?
  - Elephant (decisão do usuário): citar as bibliotecas na nota (opção 1). A detecção continua como está. Artefatos atualizados: `spec.md` (requisito do item e cenário "Linux sem as bibliotecas do Electron"), `design.md`, `catalog/items/terminal-browser.yaml` e `TestNewItemNotes`.
