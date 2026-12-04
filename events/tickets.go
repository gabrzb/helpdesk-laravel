package events

import (
	"fmt"

	"go.laravel.com/broadcast"

	"app/models"
)

// TicketUpdated avisa o painel e quem está com o ticket aberto. O payload é mínimo:
// as live props recarregam o resto pelo handler, que aplica as permissões.
type TicketUpdated struct {
	TicketID int64               `json:"ticket_id"`
	Status   models.TicketStatus `json:"status"`
}

func (e TicketUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{AgentsChannel, TicketChannel(e.TicketID)}
}

var AgentsChannel = broadcast.Private("agents")

func TicketChannel(id int64) broadcast.Channel {
	return broadcast.Private(fmt.Sprintf("tickets.%d", id))
}
