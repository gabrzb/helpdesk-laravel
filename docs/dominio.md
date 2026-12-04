# Domínio

## Papéis

| Papel | Valor | Pode |
|---|---|---|
| Funcionário | `customer` | cadastrar-se, abrir chamados, ver e responder **os próprios** chamados |
| Atendente | `agent` | ver todos os chamados, responder, assumir, fechar, usar o painel `/agent` |

O cadastro público só cria `customer`. Atendentes são criados pelo seeder ou direto no banco (coluna `users.role`).

## Modelo de dados

```mermaid
erDiagram
    users ||--o{ tickets : "abre (customer_id)"
    users ||--o{ tickets : "atende (agent_id)"
    tickets ||--o{ comments : tem
    users ||--o{ comments : escreve
    comments ||--o{ attachments : tem

    users {
        bigint id
        string name
        string email
        enum role "customer | agent"
        string password
        string api_token "sha256, único, nulo"
    }
    tickets {
        bigint id
        bigint customer_id FK
        bigint agent_id FK "nulo"
        string subject
        enum status "open | waiting_customer | escalated | closed"
        timestamp last_customer_msg_at
        timestamp closed_at "nulo"
    }
    comments {
        bigint id
        bigint ticket_id FK
        bigint user_id FK
        text body
    }
    attachments {
        bigint id
        bigint comment_id FK
        string path
        string original_name
        string mime
        bigint size
    }
```

Detalhes das migrations (`database/migrations/`):

- Apagar um usuário apaga seus chamados e comentários (`CascadeOnDelete`); se for o atendente responsável, `agent_id` vira nulo (`NullOnDelete`).
- Apagar um chamado apaga comentários e, por cascata, anexos (testado em `TestDeletingATicketCascadesToCommentsAndAttachments`).
- Índice `(status, last_customer_msg_at)` atende a fila do atendente, que filtra por status e ordena pela espera.
- As migrations `0001_01_01_*` são as do framework (usuários, sessões, cache, jobs); `create_workflow_tables` cria as tabelas do motor de workflows.
- Migrations são **só para frente**: não existe `down`. Para mudar o schema, cria-se uma nova migration.

Os modelos Go (`models/`) espelham as tabelas. Relações por tag:

```go
type Ticket struct {
	...
	Customer *User     `json:"customer,omitzero" model:"belongs_to"`
	Agent    *User     `json:"agent,omitzero" model:"belongs_to"`
	Comments []Comment `json:"comments,omitzero" model:"has_many"`
}
```

`omitzero` faz a relação só aparecer no JSON quando foi carregada. Campos sensíveis (`Password`, `RememberToken`, `APIToken`, `Attachment.Path`) têm `json:"-"` e nunca chegam ao navegador nem à API.

## Ciclo de vida do chamado

```mermaid
stateDiagram-v2
    [*] --> open: funcionário abre
    open --> waiting_customer: atendente responde
    waiting_customer --> open: funcionário responde
    open --> escalated: 24 h sem resposta do atendente (workflow)
    escalated --> waiting_customer: atendente responde
    escalated --> escalated: funcionário responde
    open --> closed: atendente fecha
    waiting_customer --> closed: atendente fecha
    escalated --> closed: atendente fecha
    closed --> [*]
```

A regra de transição em resposta a uma mensagem é uma função pura em `models/ticket.go`:

```go
func StatusAfterReply(current TicketStatus, byAgent bool) TicketStatus {
	switch {
	case current == StatusClosed:   return StatusClosed           // fechado não muda
	case byAgent:                   return StatusWaitingCustomer  // atendente respondeu
	case current == StatusEscalated: return StatusEscalated       // só o atendente tira do escalado
	default:                        return StatusOpen             // cliente respondeu
	}
}
```

Ela é testada caso a caso em `models/ticket_test.go`.

### Responder (`actions.Reply`)

Numa transação:

1. Cria o comentário e os anexos.
2. Atualiza o status com `StatusAfterReply`.
3. Se for o **primeiro atendente** a responder e o chamado não tiver dono, ele assume (`agent_id`).
4. Se for o **funcionário**, atualiza `last_customer_msg_at` — isso reinicia o relógio de escalonamento.
5. Se for o atendente, enfileira o e-mail `TicketReplied` para o funcionário.
6. Se o chamado ficou `open`, inicia um novo workflow de escalonamento.
7. Dispara `TicketUpdated`.

E-mail e evento usam o `ctx` da transação: só saem se houver commit.

### Assumir e fechar

- `actions.AssignTicket` grava `agent_id` com o atendente logado.
- `actions.CloseTicket` grava `status = closed` e `closed_at = agora`.

Ambos atualizam e disparam `TicketUpdated` na mesma transação (`updateAndBroadcast`).

### Escalonar

```go
const EscalationWindow = 24 * time.Hour

func ShouldEscalate(t Ticket, now time.Time) bool {
	return t.Status == StatusOpen && !now.Before(t.LastCustomerMsgAt.Add(EscalationWindow))
}
```

Só chamados `open` escalam. `waiting_customer` está esperando o funcionário, não a TI; por isso não escala. O mecanismo que aplica a regra (workflow durável) está em [tempo-real-e-background.md](tempo-real-e-background.md#escalonamento-workflow-durável).

## Permissões (`policies/`)

Cada policy é uma função que recebe o recurso e devolve uma `auth.Ability[models.User]`. O handler chama `auth.Authorize(r, policy)` (falha vira resposta) ou `auth.Can(r, policy)` (devolve `bool`).

| Policy | Regra |
|---|---|
| `ViewTicket(t)` | atendente, ou dono do chamado |
| `CommentOnTicket(t)` | quem pode ver **e** chamado não fechado |
| `CreateTicket()` | só funcionários |
| `AssignTicket(t)` | atendente **e** chamado não fechado |
| `CloseTicket(t)` | atendente **e** chamado não fechado |
| `ViewAgentDashboard()` | só atendentes |

**Quem não pode ver o chamado recebe `404`, não `403`** (`auth.DenyAsNotFound()`). Assim um funcionário não descobre, testando IDs, quais chamados existem.

A página `Tickets/Show` recebe um objeto `can` (`comment`, `assign`, `close`) calculado com as mesmas policies. O frontend usa isso só para esconder botões; a proteção real é a verificação no handler.

As mesmas policies autorizam os canais de WebSocket (`routes/channels.go`): `agents` usa `ViewAgentDashboard`, `tickets.{id}` usa `ViewTicket`.

## Anexos

Definidos em `models/attachment.go`:

- Tipos: `pdf`, `png`, `jpg`, `gif`, `webp`, `txt` — checados pelo **conteúdo** do arquivo (`rule.Mimes`), não pela extensão do nome. Um `.exe` renomeado para `.pdf` é recusado (`TestExecutableAttachmentIsRejected`).
- Até 5 arquivos por mensagem, cada um até 5 MB (`AttachmentMaxKB = 5120`).
- Limite do corpo da requisição nessas rotas: 26 MiB (`AttachmentUploadLimit`).
- Gravados no disco `local` (`storage/app/private/attachments/`), **fora** de `public/`, com nome gerado pelo servidor. O nome original fica só no banco.
- Download por `GET /attachments/{id}`: o handler carrega `comment.ticket`, aplica `ViewTicket` e serve com `web.DiskDownload`, usando o nome original.

## Autenticação

- **Web**: sessão em banco (`SESSION_DRIVER=database`). Login com e-mail + senha (bcrypt), opção "lembrar de mim". Após o login, atendentes vão para `/agent` e funcionários para `/tickets` (ou para a URL que tentavam acessar — `RedirectIntendedRoute`).
- **API**: token Bearer. Ver [api.md](api.md).
- E-mails são normalizados para minúsculas na entrada (`transform:"lowercase"`).
