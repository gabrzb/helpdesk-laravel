# Operação

## Requisitos

- Go 1.27 (versão em `go.mod`)
- Node 22.18+ ou 24.11+
- Docker (para Postgres e Mailpit, ou a stack inteira)
- Opcional: CLI `laravel`; sem ela, use `go run . <comando>`

## Desenvolvimento

```sh
cp .env.example .env
laravel key:generate                       # preenche APP_KEY
docker compose -f compose.dev.yaml up -d   # só Postgres (5432) e Mailpit (1025/8025)
npm install
laravel migrate --seed
laravel dev                                # servidor Go + worker + Vite, com recarga
laravel reverb:start                       # WebSocket, em outro terminal
```

- App: <http://localhost:8000>
- Mailpit: <http://localhost:8025>

`laravel dev` equivale a `npm run dev`: usa `concurrently` para rodar o `air` (recompila o Go ao salvar, config em `.air.toml`), um segundo `air` para o `queue:work`, e o Vite.

## Stack completa com Docker

```sh
cp .env.example .env            # defina APP_KEY e REVERB_APP_SECRET
docker compose up -d --build
docker compose run --rm migrate db:seed --force   # opcional
```

### Imagem (`Dockerfile`)

Build em três estágios:

1. **assets** (`node:24-alpine`): `npm ci` e `npm run build`. As variáveis `VITE_REVERB_*` entram no JavaScript, por isso chegam como `ARG` de build.
2. **app** (`golang:1.27-alpine`): `CGO_ENABLED=0 go build` — o driver Postgres (pgx) é Go puro, então o binário é estático.
3. **runtime** (`alpine:3.22`): só o binário, `public/` e `storage/`, rodando como usuário sem privilégios (`uid 10001`). Healthcheck em `/up`.

### Serviços (`compose.yaml`)

| Serviço | Comando | Observação |
|---|---|---|
| `db` | Postgres 17.6 | volume `db-data` |
| `mailpit` | — | interface na porta `MAILPIT_UI_PORT` (8025) |
| `migrate` | `migrate --force` | roda uma vez; `app` só sobe se ele terminar bem |
| `app` | `serve` | porta 8000 |
| `worker` | `queue:work` | e-mails, broadcasts, workflows |
| `reverb` | `reverb:start --host=0.0.0.0 --port=8080` | porta 8080 |

Todos usam a mesma imagem (âncora `x-app`) e compartilham o volume `storage` (anexos).

## Variáveis de ambiente principais

| Variável | Uso |
|---|---|
| `APP_KEY` | chave de criptografia (sessão, cookies, histórico do Inertia). Obrigatória. |
| `APP_ENV`, `APP_DEBUG` | `production`/`false` em produção (detalhes de erro ocultos) |
| `DATABASE_URL` | conexão Postgres |
| `SESSION_DRIVER`, `CACHE_STORE`, `QUEUE_CONNECTION` | todos `database` |
| `BROADCAST_CONNECTION` | `reverb` |
| `REVERB_APP_ID/KEY/SECRET/HOST/PORT/SCHEME` | servidor WebSocket |
| `VITE_REVERB_*` | o mesmo, visto pelo navegador (em tempo de build) |
| `MAIL_MAILER`, `MAIL_HOST`, `MAIL_PORT` | mailer `smtp` próprio |
| `MAIL_FROM_ADDRESS`, `MAIL_FROM_NAME` | remetente |
| `MAILPIT_UI_PORT` | porta da interface do Mailpit |
| `BCRYPT_ROUNDS` | custo do hash de senha (12; 4 nos testes) |
| `FILESYSTEM_DISK` | `local` |

O `.env.example` traz também variáveis de Redis, SQS, AWS, SMS e Slack herdadas do esqueleto do framework; o projeto não as usa.

## Testes

```sh
npm run build    # obrigatório antes: as páginas Inertia precisam estar no manifest
go test ./...
go test ./tests/feature -run Escalation   # filtrar por nome
```

Os testes precisam de um Postgres acessível em `DATABASE_URL` (o `compose.dev.yaml` serve).

### Como funcionam

`tests.New(t)` (`tests/tests.go`) constrói a aplicação real a partir de `bootstrap.Options()` com um ambiente de teste:

- `RefreshDatabase` — banco limpo por teste;
- sessão e cache em memória, fila `sync`, broadcast `discard`, e-mail `log`, workflows em memória;
- `BCRYPT_ROUNDS=4` para acelerar.

Como não há estado global, cada teste tem sua própria aplicação e eles podem rodar em paralelo.

### O que é coberto

| Arquivo | Assunto |
|---|---|
| `models/ticket_test.go` | `StatusAfterReply` e `ShouldEscalate` (unitários, sem banco) |
| `policies/ticket_test.go` | regras de permissão |
| `tests/feature/auth_test.go` | login, logout, cadastro, quem vê qual chamado, token de API |
| `tests/feature/tickets_test.go` | abrir, responder, assumir, fechar, validação, web e API |
| `tests/feature/attachments_test.go` | tipos aceitos/recusados, tamanho, limite de 5×5 MB, download autorizado |
| `tests/feature/escalation_test.go` | relógio de 24 h, reinício pelo cliente, idempotência, chamado apagado |
| `tests/feature/broadcast_test.go` | eventos disparados e autorização dos canais |
| `tests/feature/mail_test.go` | e-mail só quando o atendente responde |
| `tests/feature/throttle_test.go` | bloqueio do login e `429` no endpoint de token |
| `tests/feature/models_test.go` | factories, cascata de exclusão, papel padrão |

## CI (`.github/workflows/ci.yml`)

Em push na `main` e em pull requests:

- **test**: Postgres como serviço → `npm ci` → `npm run check` → `npm run build` → `go vet ./...` → `go test ./...`
- **docker**: `docker build` da imagem, para garantir que o build não quebra.

## Comandos úteis

```sh
laravel list              # todos os comandos
laravel route:list        # rotas
laravel migrate           # aplica migrations
laravel db:seed           # dados de demonstração
laravel schema:dump       # gera database/schema/*.sql (embutido no binário)
laravel queue:work        # worker
laravel reverb:start      # WebSocket
gofmt -w . && go vet ./...
```
