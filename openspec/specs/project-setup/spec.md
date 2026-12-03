# project-setup Specification

## Purpose

Define como o kanivet-cli transforma os requisitos de um projeto num plano revisável
e instala as versões que faltam sem trocar o padrão global da máquina. Cobre a CLI
(`kanivet-cli project`) e a TUI.

## Requirements

### Requirement: Comando project
`kanivet-cli project [dir]` SHALL detectar os requisitos do projeto em `dir` (padrão: o diretório atual), mostrar o relatório e o plano do que falta e, depois da mesma confirmação do `install`, executá-lo. Sem TTY e sem `--yes`, SHALL recusar com o mesmo código e a mesma mensagem do `install`.

#### Scenario: Projeto com versão faltando
- **WHEN** o usuário roda `kanivet-cli project` num projeto com `.nvmrc` `20`, sem nenhum node 20 instalado, e confirma
- **THEN** o node 20 é instalado e o resumo mostra node `20` como instalado para o projeto

#### Scenario: Tudo atendido
- **WHEN** todos os requisitos do projeto estão `ok`
- **THEN** o comando mostra o relatório, diz que não há nada a instalar e sai com código 0, sem pedir confirmação

#### Scenario: Diretório sem projeto
- **WHEN** o usuário roda `kanivet-cli project /tmp/vazio`, um diretório sem nenhum arquivo reconhecido
- **THEN** o comando diz que nenhum requisito de projeto foi encontrado e sai com código 0

#### Scenario: Diretório inexistente
- **WHEN** o usuário roda `kanivet-cli project ./nao-existe`
- **THEN** o comando falha com código 1 e uma mensagem com o caminho

### Requirement: Modo de verificação
`kanivet-cli project --check [dir]` SHALL mostrar o relatório sem montar nem executar plano, e SHALL sair com código 0 quando todos os requisitos gerenciados estão `ok` ou `installed`, e com código 3 quando algum está `missing`.

#### Scenario: Faltando
- **WHEN** o projeto pede go `1.23.4` e ele está `missing`
- **THEN** `kanivet-cli project --check` lista go como `missing` e sai com código 3

#### Scenario: Instalada mas não ativa
- **WHEN** o único requisito é python `3.11` com estado `installed`
- **THEN** `kanivet-cli project --check` sai com código 0 e o relatório sugere `--pin` para ativar a versão no projeto

### Requirement: Saída em JSON
`kanivet-cli project --json [dir]` SHALL imprimir o relatório (requisitos, origem, estado, versão resolvida, conflitos, não gerenciados e avisos) e o plano em JSON, sem executar nada e sem pedir confirmação.

#### Scenario: Script consome o relatório
- **WHEN** um script roda `kanivet-cli project --json` num projeto com `.nvmrc` `20`
- **THEN** a saída é um JSON válido com um requisito de `node`, origem `.nvmrc`, e o campo de estado preenchido

### Requirement: Resolução da versão a instalar
Para um requisito `missing`, a versão SHALL ser: a declarada, quando o requisito é uma versão exata, um prefixo ou um alias. Quando é uma faixa, a primeira linha do catálogo do item (na ordem de `versions`) cuja versão mais nova satisfaz a faixa e, se nenhuma satisfaz, a maior versão estável disponível no mise que satisfaz. Sem resposta do mise (ausente ou sem rede), vale a linha cujo topo satisfaz. Uma faixa que nada satisfaz SHALL virar erro do requisito no relatório, sem passo no plano.

#### Scenario: Faixa coberta por uma linha do catálogo
- **WHEN** o projeto pede node `>=20 <23` e o catálogo oferece as linhas `22`, `24` e `20`
- **THEN** a versão instalada é a linha `22`

#### Scenario: Faixa fora das linhas do catálogo
- **WHEN** o projeto pede python `>=3.9,<3.10` e nenhuma linha do catálogo satisfaz
- **THEN** a versão instalada é a maior `3.9.x` estável que o mise oferece

#### Scenario: Nenhuma versão satisfaz
- **WHEN** o projeto pede node `>=99`
- **THEN** o relatório mostra node com erro "nenhuma versão satisfaz `>=99`" e o plano não tem passo para node

#### Scenario: Mise ainda não instalado
- **WHEN** o projeto pede python `>=3.11`, o mise não está na máquina (ele entra no plano) e o catálogo oferece as linhas `3.13`, `3.12` e `3.11`
- **THEN** a versão instalada é a linha `3.13`, porque `3.13.x` satisfaz a faixa, e o `mise install python@3.13` resolve o patch na execução

#### Scenario: Versão exata
- **WHEN** o `.tool-versions` pede `nodejs 20.11.1`
- **THEN** a versão instalada é exatamente `20.11.1`

### Requirement: Instalação sem trocar o padrão global
Os passos de instalação do projeto SHALL instalar a versão resolvida ao lado das existentes, sem alterar o padrão global do mise ou do rustup e sem editar arquivos do projeto. O passo SHALL rodar mesmo quando o item já está presente noutra versão. Um requisito `ok` ou `installed` não gera passo de instalação.

#### Scenario: Outra versão já é a global
- **WHEN** o node global é `22` (instalado pelo kanivet-cli) e o projeto pede `20`
- **THEN** o plano tem um passo que instala o node `20`, e depois da execução o node global continua `22`

#### Scenario: Rust pelo rustup
- **WHEN** o `rust-toolchain.toml` pede o channel `1.82.0` com o componente `clippy`, e o rustup já existe
- **THEN** o plano tem um passo que instala o toolchain `1.82.0` com `clippy`, sem trocar o toolchain padrão

#### Scenario: Revisão mostra os comandos
- **WHEN** o plano do projeto é mostrado na revisão
- **THEN** cada passo do projeto mostra o comando exato, a versão e a origem do requisito

### Requirement: Dependências do gerenciador
Quando o gerenciador que instala o requisito (mise ou rustup) não está presente, o plano SHALL incluir antes a instalação do item correspondente do catálogo, com as regras de instalação de sempre, e os passos do projeto SHALL depender dela.

#### Scenario: Máquina sem mise
- **WHEN** o projeto pede node `20` e o mise não está instalado
- **THEN** o plano instala o mise primeiro e depois o node `20`, e o passo do node depende do passo do mise

#### Scenario: Gerenciador falha
- **WHEN** a instalação do mise falha durante a execução
- **THEN** os passos do projeto que dependem dele são pulados com o motivo "dependência falhou"

### Requirement: Fixar a versão no projeto
Para um requisito instalado ou `installed` cuja origem o mise não lê nesta máquina, a revisão SHALL oferecer, desmarcada por padrão, gravar a versão no `mise.toml` do diretório do projeto. Contam como origens não lidas: manifesto, framework, `packageManager`, lockfile e arquivo idiomático com a leitura desligada no mise. `--pin` SHALL marcá-la na CLI. O arquivo, se já existe, SHALL ir para o backup antes, e `kanivet-cli restore` SHALL desfazer a mudança.

#### Scenario: Faixa do package.json com --pin
- **WHEN** o usuário roda `kanivet-cli project --pin --yes` num projeto com só `engines.node` `>=20 <23`
- **THEN** o node `22` é instalado e o `mise.toml` do projeto passa a declarar node `22`

#### Scenario: Sem --pin
- **WHEN** o mesmo projeto roda `kanivet-cli project --yes`, sem `--pin`
- **THEN** nenhum arquivo do projeto é criado ou alterado, e o resumo mostra o comando que ativaria a versão no diretório

#### Scenario: Origem que o mise já lê
- **WHEN** a versão vem do `mise.toml` ou do `.tool-versions` do projeto
- **THEN** a revisão não oferece fixar a versão

#### Scenario: Rust
- **WHEN** a versão vem do `rust-toolchain.toml`
- **THEN** a revisão não oferece fixar a versão, porque o rustup lê esse arquivo

#### Scenario: Restore
- **WHEN** um run com `--pin` alterou um `mise.toml` que já existia e o usuário roda `kanivet-cli restore <run>`
- **THEN** o `mise.toml` volta ao conteúdo anterior ao run

### Requirement: Relatório do projeto
O relatório SHALL listar, para cada requisito: a ferramenta, a versão ou faixa pedida, o arquivo de origem (caminho relativo ao diretório inicial), o estado (`ok`, `installed` ou `missing`), a versão que será instalada ou usada, e os conflitos. SHALL listar à parte as ferramentas não gerenciadas e os avisos de leitura. O texto SHALL seguir o idioma da CLI (en e pt-BR).

#### Scenario: Relatório em pt-BR
- **WHEN** o usuário roda `LANG=pt_BR.UTF-8 kanivet-cli project --check` num projeto com `.nvmrc` `20` e o node 20 ausente
- **THEN** a linha de node mostra `20`, a origem `.nvmrc` e o estado traduzido para "faltando"

### Requirement: Tela de projeto na TUI
Ao abrir a TUI num diretório de projeto com algum requisito `missing` e sem run interrompido para retomar, a TUI SHALL mostrar antes do wizard ou do dashboard uma tela com o relatório do projeto. Ela SHALL ter uma ação para ir à revisão do plano do projeto e outra para seguir ao fluxo normal. Sem requisito `missing`, a TUI SHALL abrir como antes.

#### Scenario: Projeto com versão faltando
- **WHEN** o usuário abre `kanivet-cli` dentro de um projeto que pede node `20`, ausente
- **THEN** a primeira tela lista node `20` como faltando e oferece revisar o plano ou continuar

#### Scenario: Seguir para o fluxo normal
- **WHEN** na tela de projeto o usuário escolhe continuar
- **THEN** a TUI abre o wizard (primeira execução) ou o dashboard, sem nada do projeto pré-selecionado

#### Scenario: Revisar o plano do projeto
- **WHEN** na tela de projeto o usuário escolhe revisar
- **THEN** a TUI abre a revisão com os passos do projeto e a opção de fixar no `mise.toml`, desmarcada, e a execução e o resumo seguem como num install

#### Scenario: Run interrompido tem prioridade
- **WHEN** existe um run interrompido e o diretório é um projeto com requisito faltando
- **THEN** a TUI abre na revisão do run interrompido, como hoje, e não mostra a tela de projeto

#### Scenario: Fora de um projeto
- **WHEN** o usuário abre `kanivet-cli` no `$HOME`
- **THEN** a TUI abre como antes desta mudança
