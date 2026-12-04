# Frontend

Stack: **Inertia v3 + React 19 + TypeScript + Tailwind v4**, compilado com **Vite+** (`vite-plus`). Interface em português do Brasil, meta de acessibilidade WCAG 2.2 AA. Decisões visuais em `DESIGN.md`; produto e princípios em `PRODUCT.md`.

## Como o Inertia liga Go e React

Não existe API separada para as telas. O handler Go escolhe uma página e passa props:

```go
return inertia.Render("Tickets/Show", inertia.Props{"ticket": ..., "can": ...})
```

- Na **primeira visita**, o servidor renderiza `resources/views/app.html` (um `html/template`), que inclui os assets do Vite e a página inicial com as props serializadas.
- Nas **navegações seguintes**, o cliente Inertia faz requisições XHR; o servidor devolve só JSON (`componente + props`) e o React troca a página sem recarregar.
- Formulários usam `<Form action=... method="post">` do Inertia. Erros de validação voltam como props `errors` por campo; um redirect após sucesso navega para a próxima página.

O nome da página corresponde a um arquivo: `"Tickets/Show"` → `resources/js/pages/Tickets/Show.tsx`. Por isso os testes Go precisam do `npm run build` antes: o manifest do Vite precisa listar as páginas.

### Props compartilhadas

Toda página recebe (`share` em `bootstrap/app.go`): `name`, `status` (flash) e `auth.user`. Tipadas como `SharedProps` em `resources/js/types/index.ts`.

## Organização

```
resources/js/
├── app.tsx                 # createInertiaApp + Echo/Reverb (live props)
├── pages/
│   ├── Auth/Login.tsx, Register.tsx
│   ├── Tickets/Index.tsx   # "Meus chamados" (funcionário) / lista geral
│   ├── Tickets/Create.tsx  # abrir chamado
│   ├── Tickets/Show.tsx    # conversa, responder, assumir, fechar
│   ├── Agent/Dashboard.tsx # fila do atendente, ao vivo, com filtros por cor
│   └── Error.tsx           # páginas de erro (403, 404, 500)
├── layouts/AppLayout.tsx, AuthLayout.tsx
├── components/
│   ├── TicketTable.tsx     # tabela de chamados
│   ├── Wristband.tsx       # "pulseira" colorida de status
│   ├── AttachmentInput.tsx # seleção de anexos
│   ├── Field.tsx           # label + input + erro; inputClass/buttonClass
│   └── Icon.tsx
├── lib/
│   ├── triage.ts           # cor/rótulo por status, formatação de tempo
│   └── useNow.ts           # relógio que re-renderiza periodicamente
└── types/index.ts          # Role, TicketStatus, User, Ticket, Comment, SharedProps
```

## Triagem por cor

O painel classifica chamados como uma pulseira de triagem hospitalar. `lib/triage.ts` espelha a regra de `models.ShouldEscalate`:

| Cor | Situação |
|---|---|
| vermelho | `escalated` |
| laranja | `open` há mais de 12 h (metade da janela) |
| amarelo | `open` há menos de 12 h |
| azul | `waiting_customer` |
| cinza | `closed` |

A ordenação do painel é: vermelho → laranja → amarelo → azul, e dentro de cada cor quem espera há mais tempo primeiro. O rótulo muda conforme quem vê ("Aguardando você" para o funcionário, "Aguardando funcionário" para o atendente). Status nunca é comunicado só pela cor: sempre há rótulo em texto.

A cor laranja é só visual; quem muda o status para `escalated` é o workflow no servidor. Se a regra de 24 h mudar, ajuste os dois lugares (`models/ticket.go` e `lib/triage.ts`).

## Tempo real

`app.tsx` configura `@laravel/echo-react` com broadcaster `reverb` e passa `live: echo()` ao Inertia. As props declaradas com `.LiveOn(...)` no Go são recarregadas automaticamente quando chega `TicketUpdated`. Detalhes em [tempo-real-e-background.md](tempo-real-e-background.md).

## Comandos

```sh
npm run dev          # servidor Go + worker + Vite (com air)
npm run build        # build de produção em public/build
npm run types:check  # tsc --noEmit
npm run check        # lint + formatação (vite-plus), com type-check
npm run check:fix    # corrige o que der
```
