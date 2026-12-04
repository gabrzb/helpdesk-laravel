# Laravel com Go

O **Laravel for Go** (módulo `go.laravel.com`) traz as ideias e a ergonomia do Laravel em PHP para Go: rotas, middleware, Eloquent-like models, migrations, filas, broadcast, Inertia, validação, policies, seeders e factories. A aplicação continua sendo um programa Go comum, compilado num único binário estático.

Este projeto usa a versão `v0.1.1` (veja `go.mod`). A documentação oficial dessa versão vem junto com o módulo e é a fonte de verdade:

```sh
go list -m -f '{{.Dir}}/docs' go.laravel.com
```

Não presuma que uma API do Laravel PHP existe igual aqui: os nomes são parecidos, mas a forma segue o jeito Go.

## O que muda em relação ao Laravel PHP

| Laravel (PHP) | Laravel for Go | Onde ver neste projeto |
|---|---|---|
| `artisan` | o próprio binário: `laravel <comando>` ou `go run . <comando>` | `main.go` |
| `bootstrap/app.php`, service providers | uma função `bootstrap.Options()` que devolve `laravel.Options` | `bootstrap/app.go` |
| Container de serviços / facades | nada global: tudo chega pelo `context.Context` | `services/services.go` |
| Controllers com métodos | funções `func(r *web.Request) *web.Response` em pacotes por recurso | `handlers/` |
| Eloquent (`Ticket::find`) | funções genéricas: `model.Find[models.Ticket](ctx, id)`, `model.Query[T]()` | `actions/tickets.go` |
| Migrations em arquivos que o framework descobre | funções Go registradas numa lista ordenada | `database/migrations/migrations.go` |
| Form Requests | struct com método `Rules()` + `r.Validate[T]()` | `handlers/tickets/tickets.go` |
| Gates / Policies | funções que devolvem `auth.Ability[models.User]` | `policies/` |
| Exceções | erros como valor: `return web.Fail(err)` | todos os handlers |
| Blade | `html/template` com helpers (`vite`, `viteReactRefresh`) | `resources/views/` |
| `php artisan serve` + `queue:work` + `reverb:start` | os mesmos comandos, no mesmo binário | `compose.yaml` |

## Os conceitos que aparecem em todo lugar

### 1. A aplicação é descrita, não montada à mão

`main.go` só faz isto:

```go
func main() {
	laravel.Run(bootstrap.Options())
}
```

`bootstrap.Options()` é uma descrição declarativa: quais rotas, quais middleware, qual driver de banco, quais migrations, seeders, comandos, jobs, workflows e serviços existem. Nada roda ao montar as opções. `laravel.Run` então:

1. Lê a configuração do ambiente e do `.env`.
2. Chama `Register` (aqui, registra o mailer `smtp` próprio).
3. Monta o middleware padrão e chama a função `Middleware` (aqui, acrescenta sessão de autenticação e Inertia ao grupo `web`).
4. Valida tudo de uma vez — uma variável inválida ou duas rotas conflitantes impedem a subida, listando todos os problemas.
5. Constrói os serviços (`services.New`) uma única vez.
6. Executa o comando da linha de comando. Sem comando, roda `serve`.

Os testes constroem a aplicação a partir das **mesmas** opções (`tests/tests.go` chama `laraveltest.New(t, bootstrap.Options(), ...)`), então o que é testado é o que roda em produção.

### 2. Sem estado global: tudo viaja no `context.Context`

O Laravel PHP usa um container global e facades. Em Go isso viraria variáveis globais, o que impediria testes paralelos. O Laravel for Go coloca a aplicação dentro do `context` de cada requisição, job e comando.

Consequência prática: qualquer função que precise de banco, fila, cache ou configuração recebe um `ctx context.Context`. E `*web.Request` **implementa** `context.Context`, por isso os handlers passam `r` direto:

```go
// handler
ticket, err := actions.OpenTicket(r, models.CurrentUser(r), form.Subject, form.Body, form.Attachments)

// action
func OpenTicket(ctx context.Context, customer *models.User, ...) (models.Ticket, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		return model.Create(ctx, &ticket)
	})
}
```

Isso tem um efeito importante e usado no projeto: dentro de `db.Transaction`, o `ctx` carrega a transação. Um e-mail enfileirado (`mail.To(...).Queue(ctx, ...)`) ou um evento disparado (`event.Dispatch(ctx, ...)`) com esse `ctx` **só sai depois do commit**. Se a transação falhar, nada é enviado.

Serviços próprios da aplicação ficam em `services.Services` e são lidos com `services.From(ctx)`. Hoje a struct está vazia — o projeto não precisou de nenhum cliente externo.

### 3. Handlers devolvem respostas; erros são valores

Todo handler tem a forma `func(r *web.Request) *web.Response`. Não há exceções: quando algo dá errado, devolve-se `web.Fail(err)` e o framework escolhe a resposta certa a partir do tipo do erro:

- erro de validação → `422` com mensagens por campo (ou redirect com erros, no Inertia);
- `auth.Authorize` negado → `403`, ou `404` se a policy usou `auth.DenyAsNotFound()`;
- `model.FromRoute` sem registro → `404`;
- limite de requisições → `429`;
- qualquer outro → `500` (com detalhes só se `APP_DEBUG=true`).

O padrão de quase todo handler deste projeto é:

```go
func Store(r *web.Request) *web.Response {
	ticket, err := model.FromRoute[models.Ticket](r, "ticket")   // 1. carrega o recurso
	if err != nil { return web.Fail(err) }

	if err := auth.Authorize(r, policies.CommentOnTicket(&ticket)); err != nil { // 2. autoriza
		return web.Fail(err)
	}

	form, err := r.Validate[NewComment]()                         // 3. valida a entrada
	if err != nil { return web.Fail(err) }

	comment, err := actions.Reply(r, &ticket, models.CurrentUser(r), form.Body, form.Attachments) // 4. regra de negócio
	if err != nil { return web.Fail(err) }

	if r.ExpectsJSON() { return web.Created(comment) }            // 5. responde em JSON (API)...
	return web.RedirectRoute("tickets.show", "ticket", ticket.ID) //    ...ou redireciona (web)
}
```

Como `r.ExpectsJSON()` decide o formato, **o mesmo handler serve a web e a API**.

### 4. Generics no lugar de mágica

Onde o Eloquent usa métodos estáticos e reflexão em tempo de execução, aqui o tipo é passado explicitamente:

```go
model.FromRoute[models.Ticket](r, "ticket")
model.Query[models.Ticket]().With("customer", "agent").WhereNe("status", models.StatusClosed).Get(ctx)
auth.Validate[models.User](r, email, password)
r.Validate[NewTicket]()
auth.User[models.User](ctx)
```

Os modelos são structs simples. Relações são declaradas por tags (`model:"belongs_to"`, `model:"has_many"`) e carregadas sob demanda com `With(...)` ou `model.Load(...)`. Colunas com default do banco usam `db:",default"`; campos que nunca devem sair no JSON usam `json:"-"` (senha, token, caminho do arquivo).

### 5. Registro explícito

O Laravel PHP descobre migrations, comandos e listeners por convenção de pastas. Em Go, tudo é registrado em listas:

- `database/migrations/migrations.go` → `migrations.All`
- `database/seeders/seeders.go` → `seeders.All`
- `commands/commands.go` → `commands.All` e `commands.Schedule`
- `workflows/workflows.go` → `workflows.All`
- `jobs/jobs.go`, `listeners/listeners.go` → vazios por enquanto

Esquecer de registrar algo é um erro visível na hora, não um bug silencioso.

### 6. Um binário, vários papéis

O build gera um executável só. O que ele faz depende do comando:

| Comando | Papel |
|---|---|
| `./app` ou `./app serve` | servidor HTTP (porta 8000) |
| `./app queue:work` | worker de fila — processa e-mails, broadcasts e o avanço dos workflows |
| `./app reverb:start` | servidor WebSocket compatível com Pusher |
| `./app migrate`, `db:seed`, `route:list`, `inspire`... | comandos de console |

Views (`resources/views`) e dumps de schema (`database/schema`) são embutidos no binário com `//go:embed`. Em produção só é preciso o executável, a pasta `public/` (assets do Vite) e `storage/`.

## Onde aprender mais

- Ciclo de vida completo: `docs/lifecycle.md` do módulo.
- Estrutura de pastas recomendada: `docs/structure.md`.
- As skills em `.agents/skills/` resumem os padrões por área (banco, validação, auth, filas, testes, Inertia).
