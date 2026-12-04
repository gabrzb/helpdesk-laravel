# Documentação do Helpdesk

Mini helpdesk de TI em tempo real: o funcionário abre chamados, a TI responde, e um chamado sem resposta em 24 h é escalado sozinho. O projeto existe para testar o **Laravel for Go** (`go.laravel.com` v0.1.1) numa aplicação completa: web com Inertia + React, API JSON, filas, workflows duráveis, WebSockets e e-mail.

## Por onde começar

| Documento | O que explica |
|---|---|
| [Laravel com Go](laravel-com-go.md) | O que é o Laravel for Go, como ele se compara ao Laravel em PHP e os conceitos que aparecem em todo o código (`context`, `*web.Request`, `web.Fail`, generics). |
| [Arquitetura](arquitetura.md) | Estrutura de pastas, camadas, ciclo de vida de uma requisição e o caminho de um chamado do formulário até o banco. |
| [Domínio](dominio.md) | Modelos, banco de dados, máquina de status do ticket, permissões e anexos. |
| [Tempo real e segundo plano](tempo-real-e-background.md) | Broadcast via Reverb, live props do Inertia, fila, e-mail e o workflow de escalonamento. |
| [Frontend](frontend.md) | Inertia v3 + React + TypeScript + Tailwind: páginas, componentes e a lógica de triagem por cor. |
| [API](api.md) | Autenticação por token e os endpoints JSON. |
| [Operação](operacao.md) | Rodar em dev e com Docker, variáveis de ambiente, testes e CI. |

## Visão em uma figura

```mermaid
flowchart LR
    Browser["Navegador<br/>React + Inertia"] -- HTTP --> App["app serve<br/>(binário Go)"]
    Cliente["Integração<br/>(Bearer token)"] -- HTTP /api --> App
    Browser -- WebSocket --> Reverb["reverb:start"]
    App -- broadcast --> Reverb
    App -- SQL --> DB[(Postgres)]
    App -- enfileira jobs --> DB
    Worker["queue:work"] -- lê jobs --> DB
    Worker -- SMTP --> Mailpit["Mailpit / SMTP"]
    Worker -- broadcast --> Reverb
```

O mesmo binário Go faz os três papéis (`serve`, `queue:work`, `reverb:start`); o que muda é o comando passado na linha de comando.

## Contas de demonstração

Depois de `laravel db:seed` (ou `docker compose run --rm migrate db:seed --force`):

- Atendente: `agent@example.com` / `password`
- Funcionário: `customer@example.com` / `password`
