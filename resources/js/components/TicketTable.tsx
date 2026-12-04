import { Link, router } from '@inertiajs/react';
import type { ReactNode } from 'react';
import { Wristband } from '@/components/Wristband';
import { ago, bandFor, protocol, waited } from '@/lib/triage';
import type { Role, Ticket } from '@/types';

interface Props {
    tickets: Ticket[];
    viewer: Role;
    now: number;
    empty: ReactNode;
    caption: string;
}

export function TicketTable({ tickets, viewer, now, empty, caption }: Props) {
    if (tickets.length === 0) {
        return (
            <div className="rounded-lg border border-dashed border-rule-strong bg-panel/60 px-6 py-14 text-center">
                {empty}
            </div>
        );
    }

    const isAgent = viewer === 'agent';

    return (
        <>
            <ul className="grid gap-2 sm:hidden" aria-label={caption}>
                {tickets.map((ticket) => (
                    <li key={ticket.id}>
                        <Link
                            href={`/tickets/${ticket.id}`}
                            className="grid gap-2 rounded-lg border border-rule bg-panel p-3 active:bg-scrub-tint/60"
                        >
                            <div className="flex items-center justify-between gap-2">
                                <Wristband
                                    band={bandFor(ticket, viewer, now)}
                                    waited={showWait(ticket) ? waited(ticket.last_customer_msg_at, now) : undefined}
                                />
                                <span className="font-mono text-xs text-ink-soft">{protocol(ticket.id)}</span>
                            </div>
                            <span className={ticket.status === 'closed' ? 'text-ink-soft' : 'font-bold'}>
                                {ticket.subject}
                            </span>
                            <span className="text-xs text-ink-soft">
                                {isAgent && `${ticket.customer?.name} · `}
                                {ticket.agent?.name ?? 'Ninguém atendendo ainda'} · {ago(ticket.updated_at, now)}
                            </span>
                        </Link>
                    </li>
                ))}
            </ul>
            <div className="hidden overflow-x-auto rounded-lg border border-rule bg-panel sm:block">
                <table className="w-full min-w-[44rem] border-collapse text-left text-sm">
                    <caption className="sr-only">{caption}</caption>
                    <thead>
                        <tr className="border-b border-rule text-xs font-bold tracking-wide text-ink-soft uppercase">
                            <th scope="col" className="w-44 py-2.5 pr-3 pl-4 font-bold">
                                Situação
                            </th>
                            <th scope="col" className="w-20 px-3 py-2.5 font-bold">
                                Nº
                            </th>
                            <th scope="col" className="px-3 py-2.5 font-bold">
                                Assunto
                            </th>
                            {isAgent && (
                                <th scope="col" className="px-3 py-2.5 font-bold">
                                    Funcionário
                                </th>
                            )}
                            <th scope="col" className="px-3 py-2.5 font-bold">
                                Atendente
                            </th>
                            <th scope="col" className="py-2.5 pr-4 pl-3 text-right font-bold">
                                Atualizado
                            </th>
                        </tr>
                    </thead>
                    <tbody>
                        {tickets.map((ticket) => {
                            const band = bandFor(ticket, viewer, now);
                            const href = `/tickets/${ticket.id}`;
                            return (
                                <tr
                                    key={ticket.id}
                                    onClick={(e) => {
                                        if (!(e.target as HTMLElement).closest('a')) router.visit(href);
                                    }}
                                    className="cursor-pointer border-b border-rule transition-colors last:border-b-0 hover:bg-scrub-tint/60"
                                >
                                    <td className="py-2.5 pr-3 pl-4">
                                        <Wristband
                                            band={band}
                                            waited={
                                                showWait(ticket) ? waited(ticket.last_customer_msg_at, now) : undefined
                                            }
                                        />
                                    </td>
                                    <td className="px-3 py-2.5 font-mono text-ink-soft">{protocol(ticket.id)}</td>
                                    <td className="w-full max-w-0 px-3 py-2.5">
                                        <Link
                                            href={href}
                                            className={`block truncate hover:underline ${ticket.status === 'closed' ? 'text-ink-soft' : 'font-bold'}`}
                                        >
                                            {ticket.subject}
                                        </Link>
                                    </td>
                                    {isAgent && (
                                        <td className="px-3 py-2.5 whitespace-nowrap">{ticket.customer?.name}</td>
                                    )}
                                    <td className="px-3 py-2.5 whitespace-nowrap">
                                        {ticket.agent?.name ?? <Unassigned ticket={ticket} />}
                                    </td>
                                    <td className="py-2.5 pr-4 pl-3 text-right whitespace-nowrap text-ink-soft">
                                        {ago(ticket.updated_at, now)}
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            </div>
        </>
    );
}

function showWait(ticket: Ticket): boolean {
    return ticket.status === 'open' || ticket.status === 'escalated';
}

function Unassigned({ ticket }: { ticket: Ticket }) {
    return ticket.status === 'escalated' ? (
        <span className="font-bold text-band-red-ink">Sem atendente</span>
    ) : (
        <span className="text-ink-soft">Ninguém ainda</span>
    );
}
