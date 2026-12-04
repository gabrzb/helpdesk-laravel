# Helpdesk

Mini helpdesk de TI em tempo real: o funcionário abre chamados, a TI responde, e um chamado sem resposta em 24 h é escalado sozinho. Feito com Laravel for Go, Inertia + React + TypeScript, Tailwind, Postgres, Reverb e workflows duráveis. Esse projeto tem como objetivo testar o Laravel for Go, que permite rodar aplicações Laravel em Go, com suporte a workers e filas.

## Rodar tudo com Docker

```sh
cp .env.example .env            # defina APP_KEY e REVERB_APP_SECRET
docker compose up -d --build    # migrate roda antes do app
docker compose run --rm migrate db:seed --force   # dados de demonstração (opcional)
```

- App: <http://localhost:8000> (`agent@example.com` / `customer@example.com`, senha `password`)
- E-mails: <http://localhost:8025> (Mailpit). Para trocar as portas, mude `MAILPIT_UI_PORT` (interface) e `MAIL_PORT` (SMTP, só no dev) no `.env`

Serviços: `app` (`./app serve`), `worker` (`./app queue:work`), `reverb` (`./app reverb:start`), `migrate` (uma vez por subida), `db` e `mailpit`. Os anexos ficam no volume `storage`.

## Desenvolver

```sh
docker compose -f compose.dev.yaml up -d   # só Postgres e Mailpit
laravel migrate --seed
laravel dev                                # servidor, worker e Vite
laravel reverb:start                       # em outro terminal
```

## Testes

```sh
npm run build && go test ./...   # as páginas Inertia precisam estar no manifest
npm run check
```

## API

`POST /api/tokens` com e-mail e senha devolve um token Bearer. Com ele: `GET|POST /api/tickets`, `GET /api/tickets/{id}`, `POST /api/tickets/{id}/comments`, `/assignment`, `/closure` e `GET /api/attachments/{id}`.

## Documentação

Arquitetura, domínio, tempo real, API, operação e como o Laravel funciona com Go: veja [`docs/`](docs/README.md).
