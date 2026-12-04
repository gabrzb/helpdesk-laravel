package seeders

import (
	"context"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
}

type sample struct {
	subject string
	body    string
	status  models.TicketStatus
	age     time.Duration
}

// Dados de demonstração para dev. Senha de todos: "password".
var samples = []sample{
	{"VPN desconecta a cada 10 minutos", "Desde a atualização de ontem a VPN cai sozinha e preciso logar de novo.", models.StatusEscalated, 27 * time.Hour},
	{"Impressora do 3º andar não imprime", "Os documentos ficam na fila e somem. Já desliguei e liguei de novo.", models.StatusOpen, 15 * time.Hour},
	{"Sem acesso à pasta Financeiro no servidor", "Aparece 'acesso negado' desde que mudei de setor.", models.StatusOpen, 3 * time.Hour},
	{"Monitor piscando na estação 14", "A tela pisca quando o notebook está na dock.", models.StatusOpen, 40 * time.Minute},
	{"Pedido de licença do Office para estagiária", "A Júlia começa segunda e precisa do pacote Office.", models.StatusWaitingCustomer, 6 * time.Hour},
	{"E-mail não sincroniza no celular", "O Outlook do celular parou de receber e-mails.", models.StatusClosed, 50 * time.Hour},
}

func database(ctx context.Context) error {
	if _, err := factories.User.State(factories.Agent).Create(ctx, func(u *models.User) {
		u.Name = "Ana Atendente"
		u.Email = "agent@example.com"
	}); err != nil {
		return err
	}

	customer, err := factories.User.Create(ctx, func(u *models.User) {
		u.Name = "Carlos Cliente"
		u.Email = "customer@example.com"
	})
	if err != nil {
		return err
	}

	now := date.Now(ctx)
	for _, s := range samples {
		msgAt := now.Add(-s.age)
		_, err := factories.Ticket.For("customer", customer).
			Has("comments", 1, factories.Comment.For("user", customer).State(func(_ *factory.Faker, c *models.Comment) {
				c.Body = s.body
				c.CreatedAt, c.UpdatedAt = msgAt, msgAt
			})).
			Create(ctx, func(t *models.Ticket) {
				t.Subject = s.subject
				t.Status = s.status
				t.LastCustomerMsgAt = msgAt
				t.CreatedAt, t.UpdatedAt = msgAt, msgAt
			})
		if err != nil {
			return err
		}
	}

	return nil
}
