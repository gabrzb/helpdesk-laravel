import { router } from '@inertiajs/react';
import { useConnectionStatus } from '@laravel/echo-react';
import { useEffect, useRef, useState } from 'react';
import { Icon } from '@/components/Icon';
import { TicketTable } from '@/components/TicketTable';
import AppLayout from '@/layouts/AppLayout';
import { bandFor, type Tone } from '@/lib/triage';
import { useNow } from '@/lib/useNow';
import type { Ticket } from '@/types';

type Filter = 'all' | Tone;

const filters: { id: Filter; label: string; dot?: string }[] = [
    { id: 'all', label: 'Todos' },
    { id: 'red', label: 'Escalados', dot: 'bg-band-red-fill' },
    { id: 'orange', label: 'Mais de 12 h', dot: 'bg-band-orange-fill' },
    { id: 'yellow', label: 'Recentes', dot: 'bg-band-yellow-fill' },
    { id: 'blue', label: 'Aguardando funcionário', dot: 'bg-band-blue-fill' },
];

// Escalados primeiro; dentro de cada cor, quem espera há mais tempo.
const priority: Record<Tone, number> = { red: 0, orange: 1, yellow: 2, blue: 3, gray: 4 };

export default function Dashboard({ tickets }: { tickets: Ticket[] }) {
    const now = useNow();
    const [filter, setFilter] = useState<Filter>('all');
    useReloadOnReconnect();

    const triaged = tickets
        .map((ticket) => ({ ticket, tone: bandFor(ticket, 'agent', now).tone }))
        .sort(
            (a, b) =>
                priority[a.tone] - priority[b.tone] ||
                Date.parse(a.ticket.last_customer_msg_at) - Date.parse(b.ticket.last_customer_msg_at),
        );

    const count = (id: Filter) => (id === 'all' ? triaged.length : triaged.filter((t) => t.tone === id).length);
    const visible = triaged.filter((t) => filter === 'all' || t.tone === filter).map((t) => t.ticket);

    return (
        <AppLayout title="Fila">
            <div className="grid gap-5">
                <div className="grid gap-1">
                    <h1 className="text-2xl font-bold tracking-tight">Fila</h1>
                    <p className="text-ink-soft">
                        Chamados em aberto, do mais urgente ao mais tranquilo. Atualiza sozinha.
                    </p>
                </div>
                <div role="group" aria-label="Filtrar por situação" className="flex flex-wrap gap-2">
                    {filters.map((f) => (
                        <button
                            key={f.id}
                            type="button"
                            aria-pressed={filter === f.id}
                            onClick={() => setFilter(f.id)}
                            className="inline-flex h-9 items-center gap-2 rounded-md border border-rule-strong bg-panel px-3 text-sm font-medium text-ink transition-colors hover:border-ink-soft aria-pressed:border-scrub aria-pressed:bg-scrub aria-pressed:text-white"
                        >
                            {f.dot && (
                                <span aria-hidden className={`size-2.5 rounded-full ${f.dot} ring-1 ring-black/10`} />
                            )}
                            {f.label}
                            <span className="font-mono text-xs opacity-80">{count(f.id)}</span>
                        </button>
                    ))}
                </div>
                <TicketTable
                    tickets={visible}
                    viewer="agent"
                    now={now}
                    caption="Fila de chamados em aberto"
                    empty={
                        <div className="mx-auto grid max-w-sm justify-items-center gap-3">
                            <Icon name="check" className="size-8 text-scrub" />
                            <p className="font-bold">
                                {filter === 'all' ? 'Fila vazia.' : 'Nenhum chamado nesta cor.'}
                            </p>
                            <p className="text-sm text-ink-soft">
                                {filter === 'all'
                                    ? 'Chamados novos aparecem aqui na hora, sem recarregar.'
                                    : 'Troque o filtro para ver o resto da fila.'}
                            </p>
                        </div>
                    }
                />
            </div>
        </AppLayout>
    );
}

// Eventos perdidos durante a queda não chegam; ao reconectar, busca a fila de novo.
function useReloadOnReconnect() {
    const status = useConnectionStatus();
    const wasDown = useRef(false);

    useEffect(() => {
        if (status === 'connected' && wasDown.current) router.reload({ only: ['tickets'] });
        wasDown.current = status !== 'connected' && status !== 'connecting';
    }, [status]);
}
