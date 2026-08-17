# AGENTS.md

Guia para agentes de IA (e humanos) trabalhando neste repositório. Descreve arquitetura, convenções e armadilhas conhecidas do projeto.

## O que é este projeto

`pomodoro-tui` é uma TUI (terminal UI) em Go para rastrear sessões de foco (Pomodoro), construída com **Bubble Tea** (arquitetura Elm: Model/Update/View). Ela navega em uma hierarquia **Project → Task → Session**, persistida via uma API HTTP externa (tipicamente um webhook n8n + Postgres — não há backend neste repo).

Também mostra o status da sessão atual (projeto + tempo restante) na **barra de menu do macOS** via `fyne.io/systray`.

O módulo Go vive em `src/` (não na raiz do repo) — **sempre rode `go build`/`go test`/`go run` a partir de `src/`, não da raiz**.

## Estrutura de diretórios

```
pomodoro-tui/
├── README.md              # docs para usuários finais (instalação, config, navegação)
├── AGENTS.md               # este arquivo
├── db-scripts/init.sql     # schema Postgres de referência
├── n8n-workflows/          # workflows n8n de referência (a "API")
└── src/                    # módulo Go raiz (module: "pomodoro-tui")
    ├── main.go              # entry point: carrega config, cria client, orquestra systray+bubbletea
    ├── model.go              # struct `model` central + dispatch Init/Update/View
    ├── projects.go           # tela: lista de projetos
    ├── tasks.go              # tela: lista de tasks da semana do projeto selecionado
    ├── sessions.go           # tela: seletor de tipo de sessão (work/break/etc)
    ├── timer.go              # tela: countdown timer (o "coração" do pomodoro)
    ├── newTask.go            # tela: formulário de nova task
    ├── newTaskForm.go        # struct do form + validações
    ├── deleteTask.go         # tela: confirmação de delete de task
    ├── view.go               # estilos lipgloss compartilhados + dispatch de View()
    ├── item.go               # adapter para bubbles/list.Item
    ├── utils.go              # helper genérico `Map[T,U]`
    ├── *_test.go              # testes (ver "Convenções de teste" abaixo)
    ├── apiclient/            # cliente HTTP + tipos de domínio + DTOs de request/response
    ├── config/               # carregamento/validação de config.json
    └── tray/                 # integração com a barra de status do OS (fyne.io/systray)
```

## Stack técnica

- **Go 1.25** (`go.mod` na pasta `src/`)
- **Bubble Tea** (`charmbracelet/bubbletea`) — framework TUI, arquitetura Elm
- **Bubbles** (`charmbracelet/bubbles`) — componentes: `list`, `timer`, `spinner`, `textinput`, `textarea`
- **Lip Gloss** (`charmbracelet/lipgloss`) — estilização
- **beeep** (`gen2brain/beeep`) — notificações desktop + beep (cross-platform)
- **fyne.io/systray** — ícone/menu na barra de status do OS (requer **cgo** no macOS)
- **google/uuid**, **dustin/go-humanize**

Não há framework de mocking (sem testify) — testes usam `testing` puro da stdlib.

## Arquitetura central (Bubble Tea)

O `model` (`src/model.go`) é um **value type** (não ponteiro) — segue o padrão idiomático do Bubble Tea onde cada `Update` retorna uma nova cópia do model. Não existem goroutines/canais no core da aplicação (single-threaded, dirigido inteiramente pelo loop de eventos do `tea.Program`) — **exceto** na integração com o tray (ver abaixo), que é a única parte do código que roda fora desse loop único.

Fluxo de telas (cada uma em seu próprio arquivo, seguindo o padrão `start<Screen>View()` / `update<Screen>(msg)` / `view<Screen>()`):

```
projectsView → tasksView → sessionsView → timerView
                  ↓
              newTaskView / deleteTaskView
```

`model.Update(msg)` (`model.go`) despacha para a função `update<Screen>` correta baseado em `model.state` (uma constante `uint`). `view.go` faz o mesmo para renderização.

### Conceitos de domínio

- **Project**: não tem campo "atual" dedicado — é sempre `m.projects[m.selProject]` (índice na slice). Mesmo padrão para **Task** (`m.tasks[m.selTask]`) e **tipo de sessão** (`m.availSessions[m.selSessionType]`).
- **Timer**: `model.timer` é um `bubbles/timer.Model`. O tempo restante é o campo `m.timer.Timeout` (`time.Duration`, decrementa a cada `timer.TickMsg`). Pausar/retomar é feito via `m.timer.Toggle()/Start()/Stop()`, que retornam um `tea.Cmd` disparando um `timer.StartStopMsg` — o estado `running` só muda de fato quando esse `StartStopMsg` é processado de volta em `updateTimer` (não é síncrono).
- **FocusSession**: criada na API (`POST /tasks/focus` via `UpsertFocusSession`) no momento em que o timer inicia (`startTimerView`), e atualizada (mesmo endpoint) quando o timer para (`stopTimer`), com o tempo de término truncado para não ultrapassar a duração da sessão.

## Integração com a barra de status (pacote `tray`)

Adicionado para mostrar `Projeto - MM:SS` na barra de menu do macOS. Arquitetura pensada para manter a lógica testável isolada da integração real com o OS:

- **`tray.Status`** — struct pura (`Active`, `Paused`, `ProjectName`, `Remaining`).
- **`tray.FormatTitle(Status) string`** — função pura, 100% testável, decide o texto exibido (idle → `"Pomodoro"`; ativo → `"Projeto - MM:SS"`; pausado → sufixo `" (Paused)"`).
- **`tray.Publisher`** — interface (`Update(Status)`, `Quit()`) que o `model` usa para notificar mudanças de estado. `tray.NoopPublisher` é o no-op seguro.
- **`tray.SystrayPublisher`** — única implementação real, fina, que apenas chama `fyne.io/systray` (SetTitle/SetTooltip/MenuItem). **Não tem testes de unidade** — não há como testar unitariamente uma UI nativa do OS; a lógica de decisão fica toda em `FormatTitle`.
- **`tray.ToggleMsg`** — `tea.Msg` customizado, enviado pelo `SystrayPublisher` via `program.Send(...)` quando o usuário clica em "Pause/Resume" no menu do tray. É tratado em `updateTimer()` (chama `m.timer.Toggle()`), e ignorado no `model.Update()` de nível superior quando `m.state != timerView`.

### Como o `model` se conecta ao tray

`model.trayPublisher tray.Publisher` é um campo **nil-safe** — sempre passe por `m.publishTray(status)` (helper em `model.go`), que checa `nil` antes de chamar. Isso é importante porque testes constroem `model{}` como struct literal direto (sem passar por `NewModel`), então o campo fica `nil` por padrão.

Pontos de publicação (`timer.go`):
- `startTimerView()` → publica `Active: true` com projeto + duração total.
- `updateTimer()`, case `timer.TickMsg` → publica o `Remaining` atualizado a cada tick.
- `updateTimer()`, case `timer.StartStopMsg` → publica `Paused: !m.timer.Running()` (é aqui, não no `ToggleMsg`, que a mudança de estado pausado/rodando realmente se reflete).
- `stopTimer()` → publica `Active: false` (volta pro idle).

### Orquestração em `main.go` — cuidado com threads

`fyne.io/systray` faz `runtime.LockOSThread()` em um `init()`, e `systray.Run(onReady, onExit)` **precisa ser chamado na goroutine principal** (exigência do macOS/Cocoa — a NSApplication run loop só roda na main thread do processo). Por isso:

```go
systray.Run(func() {
    trayPublisher.Init()          // cria ícone/menu — só pode rodar dentro do onReady
    p.Run()                        // roda a TUI Bubble Tea (onReady já é sua própria goroutine)
    systray.Quit()                 // TUI fechou (ctrl+c ou "Quit" do tray) → encerra o tray também
}, func() {})
```

`onReady` já roda em uma goroutine separada (criada internamente pela lib `systray`), então é seguro bloquear ali dentro rodando `p.Run()`. **Não tente rodar `systray.Run` fora da goroutine principal/de `main()`** — vai quebrar no macOS.

Build no macOS **exige `CGO_ENABLED=1`** (padrão, desde que haja Xcode Command Line Tools instalados: `xcode-select --install`).

## Convenções de teste

- `testing` puro da stdlib — **sem testify**, sem libs de mock.
- Nomenclatura: `Test<Função/Cenário>_<Caso>` (ex.: `TestUpdateTasks_PressDToOpenConfirmation`, `TestFormatTitle_ActivePaused`).
- Dois estilos de pacote de teste, ambos em uso:
  - **White-box** (`package main`): para testar `model`/telas diretamente, com acesso a campos não exportados. Ex.: `tasks_test.go`, `timer_test.go`. Constrói `model{...}` como struct literal direto (não via `NewModel`) — **então qualquer novo campo adicionado ao `model` precisa ser nil/zero-safe** ou os testes existentes quebram.
  - **Black-box** (`package <pkg>_test`): para pacotes de domínio isolados (`apiclient_test`, `config_test`, `tray_test`).
- Mock de API: **sempre via `httptest.NewServer`** com um `http.HandlerFunc` que inspeciona método/path/body — nunca mock de interface (o `apiclient.Client` é um struct concreto, não uma interface).
- Para lógica dependente de estado externo (tray, notificações), use um **fake/stub que implemente a interface** (ex.: `stubPublisher` em `timer_test.go`, que grava as chamadas de `Update`/`Quit` recebidas) em vez de tentar testar a integração real.
- Para testar mensagens assíncronas do Bubble Tea (`tea.Cmd`), execute o `cmd()` retornado para obter o `tea.Msg` resultante e realimente-o no `Update`/`updateX` — é assim que se testa, por exemplo, o ciclo `tray.ToggleMsg → timer.StartStopMsg`.
- Rode os testes sempre com `CGO_ENABLED=1` (necessário por causa do pacote `tray`): `CGO_ENABLED=1 go test ./...` a partir de `src/`.

## Convenções de código

- Formatação com tabs para alinhamento manual de structs é comum em arquivos mais antigos (`model.go`, `timer.go`, `apiclient/*.go`) — esses arquivos **não passam em `gofmt -l`** intencionalmente/historicamente; não reformate em massa arquivos que você não está editando, para não gerar diffs gigantes e não relacionados. Arquivos novos (ex.: `tray/`) devem seguir `gofmt` normalmente.
- Import interno usa alias curto por convenção: `api "pomodoro-tui/apiclient"`.
- `log.Fatalf` é usado livremente em erros de API/config considerados fatais para o fluxo atual (ex.: `startProjectsView`, `startTimerView`) — isso significa que testes que exercitam esses caminhos de erro **derrubam o processo de teste inteiro**; ao escrever testes, sempre monte um `httptest.NewServer` que responda com sucesso para evitar esse caminho.
- Não existe abstração de interface para `apiclient.Client` — é um `*Client` concreto passado direto no `model`.

## Comandos úteis

Sempre a partir de `src/`:

```bash
# build
CGO_ENABLED=1 go build ./...

# testes
CGO_ENABLED=1 go test ./...

# rodar localmente (precisa de config.json — ver README.md)
CGO_ENABLED=1 go run .

# checar formatação (apenas para arquivos que você criou/editou)
gofmt -l <arquivo.go>
```

## Coisas fáceis de esquecer

1. O módulo Go está em `src/`, não na raiz — `go.mod`/`go.sum` ficam lá.
2. `config.json` é lido do diretório **do executável**, não do CWD (`filepath.Dir(os.Executable())`) — relevante ao testar binários buildados em locais diferentes.
3. Adicionar um novo campo a `model` (`model.go`) que não seja nil-safe quebra os testes white-box existentes, que constroem `model{}` sem passar por `NewModel`.
4. `NewModel` agora recebe 3 argumentos: `(apiClient *api.Client, sessions []sessionType, trayPublisher tray.Publisher)`. Passe `tray.NoopPublisher{}` (ou `nil`, que é nil-safe) quando não precisar de integração real com o tray.
5. Testar `timer.StartStopMsg`/`timer.TickMsg` manualmente exige atenção ao campo `ID` (`timer.Model.ID()`) — mensagens com ID diferente do timer atual são ignoradas silenciosamente pela lib `bubbles/timer`.
