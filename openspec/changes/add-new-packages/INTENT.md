---
change: add-new-packages
created: 2026-12-02
depends_on: []
---

# Intent: novos pacotes herdr-app, Laravel Rust, DBeaver Community, terminal-browser e OpenSpec

## Pedido original

> Use a skill openspec-propose para propor uma nova change: adcione novos pacotes, herdr-app (https://herdr.dev/download/) , laravel rust https://laravel.com/rust, dbeaver community

Acréscimo em 2026-12-02:

> modifique a proposta para adicionar o terminal-browser https://terminal-browser.com/ e openspec kit https://openspec.dev/

## Problema

Quem usa o kanivet-cli para montar a máquina ainda precisa instalar à mão cinco
ferramentas que usa no dia a dia:

- o app desktop do herdr;
- o CLI do Laravel Rust (framework web em Rust, do time do Laravel);
- o DBeaver Community (cliente gráfico de bancos de dados);
- o terminal-browser (navegador Chromium que roda dentro do terminal);
- o CLI do OpenSpec (framework de specs para desenvolvimento com agentes de IA).

Essas ferramentas ficam de fora da revisão, do `status`, do `update` e do `doctor`.

## Objetivo

O catálogo oferece herdr-app, Laravel Rust, DBeaver Community, terminal-browser e
OpenSpec como itens selecionáveis, instaláveis e detectáveis no macOS e no Linux,
como os outros itens.

## Fora de escopo

- Incluir os novos itens em qualquer perfil. Decisão do usuário: ficam só no
  catálogo, para escolha manual.
- Criar categorias novas. Decisão do usuário: herdr-app e terminal-browser em
  `terminal`, Laravel Rust em `languages`, DBeaver e OpenSpec em `data-apis`.
- Windows, e o app de celular do herdr.
- Configs opinativas para os cinco (temas, conexões do DBeaver, projetos Laravel,
  configurações e telemetria do terminal-browser).
- Criar projetos Laravel Rust (`laravel new --rust`), instalar banco de dados ou
  ler projetos Laravel Rust no `kanivet-cli project`.
- Rodar `openspec init` em projetos ou `openspec update`. O `terminal-browser setup`
  roda dentro do instalador oficial do terminal-browser, e o usuário decidiu manter
  isso (2026-12-02).
- Desinstalação automática dos itens instalados por script. Segue a regra atual:
  remoção manual, com aviso.

## Critérios de sucesso

- `kanivet-cli list` mostra os cinco itens nas categorias acima, com nome e
  descrição em en e pt-BR.
- `kanivet-cli install` instala cada um nas plataformas suportadas, e o `status`
  passa a mostrá-los como instalados logo depois, sem abrir um terminal novo.
- Numa plataforma sem método de instalação (por exemplo, herdr-app em Mac Intel),
  o item aparece como indisponível em vez de falhar na instalação.
- O lint do catálogo e a suíte de testes passam.

## Premissas e restrições

- "herdr-app" é o app desktop Herdr (launcher `herdr-app`), separado do item `herdr`
  que já existe. O instalador oficial é `https://releases.herdr.dev/app/install.sh`.
- "laravel rust" é o CLI `laravel` instalado por `https://laravel.com/install.sh`.
  Exige Rust 1.99+ e Node, e o projeto está em beta. Decisão do usuário: o
  instalador roda com `LARAVEL_CLI_NO_MODIFY_PATH=1` e não edita o rc do shell.
- "dbeaver community" é a edição gratuita DBeaver CE. Sem pacote oficial para
  zypper e para dnf em arm64, nessas plataformas ele aparece como indisponível
  (premissa do autor; dá para rever se o usuário quiser Flatpak).
- "terminal-browser" é o CLI `terminal-browser` (zenbu-labs), instalado pelo script
  oficial. Precisa de um terminal com o protocolo gráfico do kitty (kitty, ghostty,
  herdr), e a telemetria vem ligada por padrão.
- "openspec kit" é o CLI `openspec` (Fission-AI), na versão standalone, que não
  precisa de Node.
- Só macOS e Linux, como o resto do catálogo.
- Decisão do usuário (2026-12-02): nada é instalado de verdade nesta máquina. A
  instalação real é verificada só em containers Linux. macOS e Linux arm64 ficam cobertos só por testes automatizados da escolha
  de método e da disponibilidade.
