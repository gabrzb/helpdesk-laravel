import { Link, usePage } from '@inertiajs/react';
import { buttonClass } from '@/components/Field';
import { Icon } from '@/components/Icon';
import { TicketTable } from '@/components/TicketTable';
import AppLayout from '@/layouts/AppLayout';
import { useNow } from '@/lib/useNow';
import { bandFor, type Tone } from '@/lib/triage';
import type { SharedProps, Ticket } from '@/types';

// Para o funcionário: primeiro o que espera por ele, depois o que está com a TI, fechados por último.
const customerOrder: Record<Tone, number> = { blue: 0, red: 1, orange: 2, yellow: 3, gray: 4 };

const legend: { tone: string; label: string }[] = [
    { tone: 'bg-band-blue-fill', label: 'A TI respondeu: sua vez' },
    { tone: 'bg-band-yellow-fill', label: 'Na fila da TI' },
    { tone: 'bg-band-orange-fill', label: 'Mais de 12 h esperando' },
    { tone: 'bg-band-red-fill', label: 'Escalado: 24 h sem resposta' },
];

export default function Index({ tickets }: { tickets: Ticket[] }) {
    const { auth } = usePage<SharedProps>().props;
    const now = useNow();
    const isAgent = auth.user?.role === 'agent';
    const title = isAgent ? 'Todos os chamados' : 'Meus chamados';
    const ordered = isAgent
        ? tickets
        : [...tickets].sort(
              (a, b) =>
                  customerOrder[bandFor(a, 'customer', now).tone] - customerOrder[bandFor(b, 'customer', now).tone] ||
                  Date.parse(a.last_customer_msg_at) - Date.parse(b.last_customer_msg_at),
          );

    return (
        <AppLayout title={title}>
            <div className="grid gap-6">
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div className="grid gap-1">
                        <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
                        <p className="text-ink-soft">
                            {isAgent
                                ? 'Inclui os fechados, do mais recente ao mais antigo.'
                                : 'A cor de cada chamado mostra de quem é a vez.'}
                        </p>
                    </div>
                    {!isAgent && (
                        <Link href="/tickets/create" className={buttonClass.primary}>
                            <Icon name="plus" /> Abrir chamado
                        </Link>
                    )}
                </div>
                {!isAgent && tickets.length > 0 && (
                    <ul aria-label="Legenda das cores" className="flex flex-wrap gap-x-5 gap-y-2 text-sm text-ink-soft">
                        {legend.map((item) => (
                            <li key={item.label} className="flex items-center gap-2">
                                <span aria-hidden className={`h-2.5 w-6 rounded-full ${item.tone}`} />
                                {item.label}
                            </li>
                        ))}
                    </ul>
                )}
                <TicketTable
                    tickets={ordered}
                    viewer={isAgent ? 'agent' : 'customer'}
                    now={now}
                    caption={title}
                    empty={
                        <div className="mx-auto grid max-w-sm justify-items-center gap-3">
                            <Icon name="inbox" className="size-8 text-ink-soft" />
                            <p className="font-bold">Nenhum chamado por aqui.</p>
                            <p className="text-sm text-ink-soft">
                                {isAgent
                                    ? 'Quando alguém abrir um chamado, ele aparece aqui e na fila.'
                                    : 'Travou em algo de TI? Abra um chamado e acompanhe a resposta por aqui e por e-mail.'}
                            </p>
                            {!isAgent && (
                                <Link href="/tickets/create" className={`${buttonClass.primary} mt-2`}>
                                    Abrir chamado
                                </Link>
                            )}
                        </div>
                    }
                />
            </div>
        </AppLayout>
    );
}
