import { Link, usePage } from '@inertiajs/react';
import { buttonClass } from '@/components/Field';
import { Icon } from '@/components/Icon';
import { TicketTable } from '@/components/TicketTable';
import AppLayout from '@/layouts/AppLayout';
import { useNow } from '@/lib/useNow';
import type { SharedProps, Ticket } from '@/types';

export default function Index({ tickets }: { tickets: Ticket[] }) {
    const { auth } = usePage<SharedProps>().props;
    const now = useNow();
    const isAgent = auth.user?.role === 'agent';
    const title = isAgent ? 'Todos os chamados' : 'Meus chamados';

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
                <TicketTable
                    tickets={tickets}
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
