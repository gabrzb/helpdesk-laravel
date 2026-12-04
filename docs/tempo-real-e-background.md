# Tempo real e segundo plano

Três mecanismos trabalham fora do ciclo request/response:

1. **Broadcast** — avisa os navegadores abertos que um chamado mudou.
2. **Fila** — entrega e-mails e broadcasts e avança workflows.
3. **Workflow durável** — o relógio de 24 h que escala chamados esquecidos.

Os três rodam sobre o Postgres (`QUEUE_CONNECTION=database`): não há Redis no projeto.

## Broadcast e live props

### O evento

`events/tickets.go` define um único evento:

```go
type TicketUpdated struct {
	TicketID int64               `json:"ticket_id"`
	Status   models.TicketStatus `json:"status"`
}

func (e TicketUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{AgentsChannel, TicketChannel(e.TicketID)}
}
```

Ele é publicado em dois canais privados:

| Canal | Quem pode assinar (`routes/channels.go`) | Quem escuta |
|---|---|---|
| `agents` | `policies.ViewAgentDashboard` | painel `/agent` |
| `tickets.{id}` | `policies.ViewTicket` | página do chamado |

O payload é mínimo de propósito (só ID e status). O navegador não monta a tela a partir do evento: ele **recarrega a prop pelo handler**, que reaplica as permissões. Assim, nunca vaza pelo WebSocket um dado que o usuário não poderia ver pela página.

### Quem dispara

Todas as mudanças de chamado passam por `actions/` e terminam em `broadcastUpdate(ctx, ticket)`:

- `OpenTicket`, `Reply`, `AssignTicket`, `CloseTicket`
- e o workflow de escalonamento (`EscalateIfStale`)

Como o `ctx` é o da transação, o evento só é publicado após o commit. Um navegador nunca recarrega antes de o dado existir.

### Live props do Inertia

Os handlers declaram quais props reagem a quais eventos:

```go
// handlers/dashboard
"tickets": inertia.Lazy(queue).LiveOn(events.AgentsChannel, events.TicketUpdated{}),

// handlers/tickets Show
"ticket": inertia.Always(ticket).LiveOn(events.TicketChannel(ticket.ID), events.TicketUpdated{}),
"can":    inertia.Always(abilities(r, &ticket)).LiveOn(events.TicketChannel(ticket.ID), events.TicketUpdated{}),
```

No navegador, `resources/js/app.tsx` liga o Inertia ao Laravel Echo (`live: echo()`, broadcaster `reverb`). Quando chega um `TicketUpdated` no canal, o Inertia faz um *partial reload* só daquela prop. O formulário que o usuário está digitando não é perdido (princípio 4 de `PRODUCT.md`).

O painel também usa `useConnectionStatus` para recarregar a fila ao reconectar, cobrindo eventos perdidos durante a queda.

### O servidor de WebSocket

`./app reverb:start` sobe um servidor compatível com o protocolo Pusher (porta 8080). A aplicação publica nele (`BROADCAST_CONNECTION=reverb`) e o navegador conecta usando as variáveis `VITE_REVERB_*`, que entram no bundle do Vite em tempo de build.

## Fila

`QUEUE_CONNECTION=database`: os jobs ficam na tabela `jobs`, os que falham em `failed_jobs`. O processo `./app queue:work` consome.

O que passa pela fila:

- E-mails enfileirados com `mail.To(...).Queue(ctx, ...)`.
- Cada avanço de um workflow.

`jobs.All` e `listeners.All` estão vazios: o projeto ainda não precisou de jobs ou listeners próprios.

Em dev, `laravel dev` (ou `npm run dev`) sobe servidor, worker e Vite juntos com recarga automática pelo `air`.

## E-mail

Quando o atendente responde, `actions.Reply` enfileira `mails.TicketReplied`:

```go
func (m TicketReplied) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("[#%d] Nova resposta: %s", m.TicketID, m.Subject),
		View:    "mails.ticket-replied",   // resources/views/mails/ticket-replied.html
		Data:    m,
	}
}
```

Respostas do próprio funcionário não geram e-mail (`TestCustomerReplySendsNoEmail`).

O mailer `smtp` é próprio do projeto (`mails/smtp.go`), registrado em `bootstrap/app.go` no `Register`:

```go
app.Mailer("smtp", mails.SMTP{Addr: MAIL_HOST + ":" + MAIL_PORT})
```

Ele monta o MIME com `email.MIME(ctx)` e envia com `net/smtp` da biblioteca padrão, sem TLS nem autenticação — suficiente para o Mailpit em dev (interface em <http://localhost:8025>). Para produção real, troque por um mailer do framework (Resend, SES) ou acrescente `smtp.PlainAuth`.

Nos testes, `MAIL_MAILER=log` e o `mailtest` do framework verificam o que foi enfileirado.

## Escalonamento (workflow durável)

### O problema

Um chamado aberto sem resposta do atendente por 24 h deve virar `escalated`. A solução ingênua seria um cron varrendo a tabela a cada minuto. Aqui foi usado um **workflow durável** do Laravel for Go: cada chamado tem seu próprio "relógio" que dorme 24 h e acorda para verificar.

### Como funciona um workflow

- Um workflow é uma struct Go com o método `Handle(run *workflow.Run)`.
- Cada avanço é um job da fila. O worker chama `Handle` desde o início; os passos que já rodaram devolvem o resultado gravado, e o primeiro passo que ainda não rodou é executado.
- `run.Sleep(d)` suspende a execução: o job termina, nenhum worker fica preso, e o framework agenda o próximo avanço para daqui a `d`. Sobrevive a deploys e reinícios.
- `run.Step(nome, fn)` executa `fn` uma vez e grava o retorno.
- O estado fica nas tabelas criadas por `workflow.CreateTables` (migration `create_workflow_tables`).

### O workflow do projeto

```go
// workflows/ticket_escalation.go
func (w TicketEscalation) Handle(run *workflow.Run) (bool, error) {
	if err := run.Sleep(models.EscalationWindow, workflow.Named("janela sem resposta")); err != nil {
		return false, err
	}
	return run.Step("escalar", w.escalate)
}
```

`EscalateIfStale` faz o trabalho de verdade, de forma idempotente:

1. Abre uma transação e lê o chamado com `LockForUpdate()` (trava a linha contra uma resposta simultânea).
2. Aplica `models.ShouldEscalate(ticket, agora)`. Se não vale mais (atendente respondeu, chamado fechado, ou o cliente mandou nova mensagem e o relógio "andou"), não faz nada.
3. Se vale, grava `status = escalated` e dispara `TicketUpdated`.

Rodar duas vezes não muda nada (`TestEscalationStepIsIdempotent`). Se o chamado foi apagado, o passo devolve `workflow.Fatal(err)`, que encerra a execução sem tentar de novo (`TestDeletedTicketFailsTheRunWithoutRetrying`).

### Quando um relógio começa

`actions.startEscalationClock` é chamado quando o chamado é aberto e sempre que uma resposta deixa o chamado `open` (isto é, o funcionário respondeu):

```go
key := fmt.Sprintf("ticket-escalation:%d:%d", ticket.ID, ticket.LastCustomerMsgAt.UnixMicro())
workflow.StartOnce(ctx, key, workflows.TicketEscalation{TicketID: ticket.ID})
```

A chave inclui o horário da última mensagem do funcionário: uma execução por mensagem, e `StartOnce` impede duplicatas. Execuções antigas não são canceladas; quando acordam, `ShouldEscalate` olha o `last_customer_msg_at` atual e vê que a janela ainda não venceu.

```mermaid
sequenceDiagram
    participant C as Funcionário
    participant App
    participant Q as Fila (Postgres)
    participant W as Worker

    C->>App: abre chamado (t=0)
    App->>Q: StartOnce(ticket:1:t0)
    W->>Q: avança → Sleep(24h)
    Note over Q: nada roda por 24 h
    C->>App: responde de novo (t=10h)
    App->>Q: StartOnce(ticket:1:t10)
    W->>Q: (t=24h) acorda execução t0
    W->>W: ShouldEscalate? last_msg=t10 → não
    W->>Q: (t=34h) acorda execução t10
    W->>W: ShouldEscalate? sim → escalated + broadcast
```

### Agenda (`commands/schedule.go`)

O agendador só roda o comando de exemplo `inspire` de hora em hora. O escalonamento não depende dele.
