# API

Rotas em `routes/api.go`, todas com prefixo `/api`. O grupo `api` não tem sessão nem cookies. As rotas protegidas reaproveitam **os mesmos handlers** da web: `r.ExpectsJSON()` faz eles responderem em JSON.

Envie `Accept: application/json` em toda requisição.

## Autenticação

```http
POST /api/tokens
Content-Type: application/json

{"email": "customer@example.com", "password": "password"}
```

Resposta `201`:

```json
{"token": "9f2c...64 caracteres hex"}
```

- O token é aleatório (32 bytes de `crypto/rand`). No banco fica só o **SHA-256** dele (`users.api_token`), então um vazamento do banco não expõe tokens utilizáveis.
- Um token por usuário: emitir outro revoga o anterior.
- Limite: 5 requisições por minuto nesta rota.
- Credenciais erradas: `422` com erro no campo `email`.

Nas demais rotas:

```http
Authorization: Bearer 9f2c...
```

O guard é `apitokens.User` (ligado com `auth.Via(apitokens.User)`): lê o Bearer, faz o hash e procura o dono. Sem token ou token inválido: `401`.

## Endpoints

| Método | Caminho | Corpo | Resposta |
|---|---|---|---|
| GET | `/api/version` | — | `{"laravel": "<versão>"}` (público) |
| POST | `/api/tokens` | `email`, `password` | `201 {"token"}` |
| GET | `/api/tickets` | — | lista (até 100); funcionário vê só os seus |
| POST | `/api/tickets` | `subject`, `body`, `attachments[]` | `201` ticket |
| GET | `/api/tickets/{id}` | — | ticket com `customer`, `agent`, `comments.user`, `comments.attachments` |
| POST | `/api/tickets/{id}/comments` | `body`, `attachments[]` | `201` comentário |
| POST | `/api/tickets/{id}/assignment` | — | ticket (só atendente) |
| POST | `/api/tickets/{id}/closure` | — | ticket (só atendente) |
| GET | `/api/attachments/{id}` | — | download do arquivo |

Com anexos, use `multipart/form-data`. Sem anexos, JSON serve.

## Erros

| Código | Quando |
|---|---|
| `401` | sem token / token inválido |
| `403` | ação não permitida (ex.: funcionário tentando fechar, atendente abrindo chamado, comentar em chamado fechado) |
| `404` | recurso não existe **ou** você não pode vê-lo |
| `413` | corpo acima de 26 MiB |
| `422` | validação; corpo traz as mensagens por campo |
| `429` | limite de requisições (abrir: 10/min, comentar: 20/min, token: 5/min) |

## Exemplo com curl

```sh
TOKEN=$(curl -s -X POST localhost:8000/api/tokens \
  -H 'Accept: application/json' -H 'Content-Type: application/json' \
  -d '{"email":"customer@example.com","password":"password"}' | jq -r .token)

curl -s -X POST localhost:8000/api/tickets \
  -H 'Accept: application/json' -H "Authorization: Bearer $TOKEN" \
  -F subject='Impressora travada' -F body='Não imprime desde cedo' -F attachments=@print.png
```
