# wizard-pages Specification

## Purpose

Define como o wizard da TUI agrupa as categorias do catálogo em páginas temáticas: quais páginas existem, em que ordem, com que título e quais categorias cada uma mostra.

## Requirements

### Requirement: Páginas do wizard
O wizard SHALL mostrar as categorias em seis páginas, nesta ordem e com estas categorias, também nesta ordem: 1) `terminal`, `shell`; 2) `replacements`, `navigation`, `git`; 3) `editors`, `lsp`, `neovim`; 4) `ai-agents`; 5) `languages`, `php-local`, `python-data`; 6) `data-apis`, `container-engine`, `containers`.

#### Scenario: Página de agentes
- **WHEN** o usuário avança no wizard até a quarta página de categorias
- **THEN** ela mostra só a categoria `ai-agents`, com seus cinco itens

#### Scenario: Dados junto da infraestrutura
- **WHEN** o usuário chega à sexta página
- **THEN** ela mostra `data-apis`, `container-engine` e `containers`, nessa ordem

#### Scenario: Contador de páginas
- **WHEN** o usuário está na primeira página de categorias
- **THEN** o subtítulo diz "category 1 of 6" em en e "categoria 1 de 6" em pt-BR, seguido da contagem de marcados

### Requirement: Títulos das páginas
Cada página SHALL ter título em en e pt-BR: 1) "Terminal and shell" / "Terminal e shell"; 2) "Command line" / "Linha de comando"; 3) "Editors" / "Editores"; 4) "AI agents" / "Agentes de IA"; 5) "Languages" / "Linguagens"; 6) "Data and infrastructure" / "Dados e infraestrutura".

#### Scenario: Título em português
- **WHEN** o idioma ativo é pt-BR e o usuário está na quarta página
- **THEN** o título da página é "Agentes de IA"

#### Scenario: Título em inglês
- **WHEN** o idioma ativo é en e o usuário está na sexta página
- **THEN** o título da página é "Data and infrastructure"

### Requirement: Toda categoria tem página
Toda categoria do catálogo, exceto `managers`, SHALL aparecer em exatamente uma página do wizard. A categoria `managers` SHALL continuar fora das páginas, entrando só como dependência.

#### Scenario: Catálogo embutido
- **WHEN** o catálogo embutido é carregado
- **THEN** cada categoria, exceto `managers`, está em uma e só uma página

### Requirement: Ordem das categorias no catálogo
A ordem das categorias no catálogo SHALL seguir a ordem das páginas do wizard, com `managers` por último, para que `kanivet-cli list` e o painel mostrem as categorias na mesma sequência do wizard.

#### Scenario: Ordem no list
- **WHEN** o usuário roda `kanivet-cli list`
- **THEN** as categorias aparecem na ordem terminal, shell, replacements, navigation, git, editors, lsp, neovim, ai-agents, languages, php-local, python-data, data-apis, container-engine, containers, managers

### Requirement: Navegação entre páginas preservada
O reagrupamento MUST NOT mudar a navegação do wizard: avançar a partir da última página SHALL levar à revisão, e voltar da revisão SHALL levar à última página de categorias.

#### Scenario: Voltar da revisão
- **WHEN** o usuário está na revisão e volta
- **THEN** o wizard mostra a sexta página de categorias
