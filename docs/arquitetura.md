# Arquitetura

## Estrutura de pastas

```
helpdesk/
├── main.go                    # laravel.Run(bootstrap.Options())
├── bootstrap/app.go           # descrição da aplicação: rotas, middleware, banco, filas, serviços
├── routes/
│   ├── web.go                 # rotas com sessão, CSRF e Inertia
│   ├── api.go                 # rotas JSON com Bearer token (prefixo /api)
│   └── channels.go            # autorização dos canais privados de WebSocket
├── handlers/                  # um pacote por recurso, ações CRUD
│   ├── tickets/               # Index, Create, Store, Show
│   ├── comments/              # Store (responder um chamado)
│   ├── assignments/           # Store (atendente assume o chamado)
│   ├── closures/              # Store (fechar o chamado)
│   ├── attachments/           # Show (baixar anexo)
│   ├── dashboard/             # Show (fila do atendente)
│   ├── sessions/              # Create, Store, Destroy (login/logout)
│   ├── registrations/         # Create, Store (cadastro)
│   └── apitokens/             # Store (emitir token) + guard da API
├── actions/tickets.go         # regras de negócio que mudam o estado (transações)
├── models/                    # structs do banco + regras puras (StatusAfterReply, ShouldEscalate)
├── policies/                  # quem pode fazer o quê
├── events/tickets.go          # TicketUpdated e seus canais de broadcast
├── workflows/                 # TicketEscalation (workflow durável de 24 h)
├── mails/                     # TicketReplied + mailer SMTP próprio
├── commands/                  # comandos de console e agenda
├── jobs/, listeners/          # registrados, ainda vazios
├── services/                  # serviços da aplicação (vazio por ora)
├── database/
│   ├── migrations/            # schema, em Go
│   ├── seeders/               # dados de demonstração
│   ├── factories/             # fábricas para testes e seeds
│   └── schema/                # dumps SQL embutidos (schema:dump)
├── resources/
│   ├── views/                 # app.html (casca do Inertia) e template do e-mail
│   ├── js/                    # React: pages, layouts, components, lib, types
│   ├── css/app.css            # Tailwind v4 + tokens de design
│   └── resources.go           # //go:embed views
├── tests/
│   ├── tests.go               # tests.New(t): app de teste com fakes
│   └── feature/               # testes HTTP e de componentes
├── storage/                   # anexos (app/private), sessões, logs
└── public/                    # build do Vite (gerado)
```

## Camadas e responsabilidades

```mermaid
flowchart TD
    R[routes] --> H[handlers]
    H --> P[policies]
    H --> V["validação<br/>(structs com Rules)"]
    H --> A[actions]
    A --> M[models]
    A --> E[events]
    A --> W[workflows]
    A --> ML[mails]
    W --> M
    W --> E
    P --> M
```

| Camada | Faz | Não faz |
|---|---|---|
| **routes** | liga URL + verbo a um handler; aplica middleware (auth, throttle, limite de upload) | lógica |
| **handlers** | carrega o recurso da rota, autoriza, valida, chama a action, escolhe JSON ou redirect/Inertia | escrever no banco diretamente (exceto cadastro/token, que são triviais) |
| **policies** | decidem permissão a partir de `user` e `ticket` | acessar banco |
| **actions** | executam a regra de negócio numa transação: gravar, anexar, notificar, disparar evento, iniciar workflow | saber de HTTP além de `*web.Upload` |
| **models** | structs + funções puras de regra (`StatusAfterReply`, `ShouldEscalate`) | I/O |
| **events / workflows / mails** | efeitos colaterais assíncronos | — |

A separação handler/action existe porque a mesma regra é usada em dois lugares (web e API compartilham handlers, e o workflow reaproveita o evento). As regras puras ficam em `models/` para poderem ser testadas sem banco (`models/ticket_test.go`) e espelhadas no frontend (`resources/js/lib/triage.ts`).

## Ciclo de vida de uma requisição web

```mermaid
sequenceDiagram
    participant B as Navegador
    participant K as Kernel HTTP
    participant MW as Middleware (grupo web)
    participant H as Handler
    participant A as Action
    participant DB as Postgres

    B->>K: POST /tickets/42/comments
    K->>K: request ID, trusted proxies, health /up
    K->>MW: middleware globais (headers, CORS, trim)
    MW->>MW: cookies, sessão, CSRF
    MW->>MW: auth.Session[models.User] (carrega usuário)
    MW->>MW: inertia.Middleware (props compartilhadas)
    MW->>MW: auth.Authenticate + ThrottlePerMinute(20) + Limits(26 MiB)
    MW->>H: comments.Store(r)
    H->>DB: model.FromRoute[Ticket]
    H->>H: auth.Authorize(CommentOnTicket)
    H->>H: r.Validate[NewComment]
    H->>A: actions.Reply(r, ...)
    A->>DB: BEGIN → INSERT comment e attachments → UPDATE ticket → COMMIT
    A-->>A: após commit: e-mail na fila, evento de broadcast
    H-->>B: 303 → /tickets/42
```

### Middleware configurados

Em `bootstrap/app.go`, o grupo `web` ganha:

- `auth.Session[models.User]{}` — resolve o usuário logado a partir da sessão.
- `inertia.Middleware{Share: share, ErrorPage: "Error", EncryptHistory: true}`:
  - `share` envia em toda página `name` (nome do app), `status` (mensagem flash) e `auth.user`;
  - erros (403, 404, 500...) renderizam a página React `Error`;
  - `EncryptHistory` cifra o estado salvo no histórico do navegador; no logout, `inertia.ClearHistory(r)` descarta a chave, para que o botão "voltar" não mostre dados de outra sessão.

Nas rotas:

- `auth.RedirectIfAuthenticated{}` — quem já está logado não vê login/cadastro.
- `auth.Authenticate{}` — exige login (web: redireciona para `/login`; API: `401`).
- `middleware.ThrottlePerMinute(n)` — limites: cadastro 10/min, abrir chamado 10/min, responder 20/min, emitir token 5/min.
- `.Limits(uploadLimits)` — aumenta o limite de corpo para 26 MiB nas rotas com anexo (5 arquivos de 5 MB + texto); o padrão de 16 MiB recusaria um envio válido.

O login tem, além disso, um limitador próprio em `handlers/sessions`: 5 tentativas erradas por minuto por combinação e-mail + IP (`rate.Check` / `rate.Hit` / `rate.Clear`), devolvendo o erro no campo `email` em vez de um `429` cru.

## Rotas

`laravel route:list` mostra a tabela completa. Resumo:

| Método | Caminho | Handler | Nome |
|---|---|---|---|
| GET | `/` | redireciona para `dashboard` | |
| GET/POST | `/login` | `sessions.Create` / `Store` | `login` |
| GET/POST | `/register` | `registrations.Create` / `Store` | `register` |
| POST | `/logout` | `sessions.Destroy` | `logout` |
| GET | `/tickets` | `tickets.Index` | `dashboard` |
| GET | `/tickets/create` | `tickets.Create` | `tickets.create` |
| POST | `/tickets` | `tickets.Store` | |
| GET | `/tickets/{ticket}` | `tickets.Show` | `tickets.show` |
| POST | `/tickets/{ticket}/comments` | `comments.Store` | |
| POST | `/tickets/{ticket}/assignment` | `assignments.Store` | |
| POST | `/tickets/{ticket}/closure` | `closures.Store` | |
| GET | `/attachments/{attachment}` | `attachments.Show` | `attachments.show` |
| GET | `/agent` | `dashboard.Show` | `agent.dashboard` |
| GET | `/up` | health check (antes de qualquer middleware) | |
| * | qualquer outra | `404` | |

As rotas da API estão em [api.md](api.md). Os canais de WebSocket, em [tempo-real-e-background.md](tempo-real-e-background.md).

### Por que "assignment" e "closure"?

As convenções do projeto (`AGENTS.md`) pedem handlers com verbos CRUD padrão. "Assumir" e "fechar" não são CRUD do ticket, então viraram **sub-recursos**: criar uma *assignment* (`POST /tickets/{id}/assignment`) e criar uma *closure* (`POST .../closure`). Cada um é um pacote com um único `Store`, em vez de funções `Assign`/`Close` penduradas no pacote `tickets`.

## Fluxo completo: abrir um chamado

1. O funcionário envia o formulário de `Tickets/Create` (multipart com assunto, descrição e anexos).
2. `tickets.Store` verifica `policies.CreateTicket()` (atendentes não abrem chamados) e valida `NewTicket`: assunto obrigatório até 255, descrição até 10.000, até 5 anexos de tipos permitidos e até 5 MB.
3. `actions.OpenTicket`, numa transação:
   - cria o `Ticket` com status `open` e `last_customer_msg_at = agora`;
   - cria o primeiro `Comment` com a descrição;
   - grava os anexos no disco privado (`storage/app/private/attachments/`) com nome gerado pelo servidor e cria os registros `Attachment`;
   - inicia o workflow `TicketEscalation` (relógio de 24 h);
   - dispara `TicketUpdated` para os canais `agents` e `tickets.{id}`.
4. Após o commit, o broadcast sai pelo Reverb; o painel de todos os atendentes recarrega a prop `tickets`.
5. O handler redireciona para `/tickets/{id}` (ou devolve `201` com o ticket, na API).

Os fluxos de responder, assumir, fechar e escalar estão em [dominio.md](dominio.md).

## Decisões e atalhos conhecidos

O código marca limitações conscientes com comentários `shortcut:`. Os atuais:

| Onde | Limite | Quando mudar |
|---|---|---|
| `handlers/tickets` `Index` | lista até 100 chamados, sem paginação | quando um cliente passar disso |
| `handlers/dashboard` `queue` | fila até 200 chamados não fechados | quando o volume passar disso |
| `actions` `attach` | se a transação falhar após gravar o arquivo, ele fica órfão no disco | criar job de limpeza se virar problema |
| `actions` `startEscalationClock` | fechar o chamado não cancela o workflow; ele acorda, vê o chamado fechado e não faz nada | guardar o RunID se houver muitas execuções órfãs |
| `handlers/apitokens` | um token por usuário; emitir outro revoga o anterior | tabela de tokens para vários dispositivos |
| `mails/smtp.go` | SMTP sem TLS nem AUTH (feito para o Mailpit) | usar um provedor real ou `smtp.PlainAuth` |
