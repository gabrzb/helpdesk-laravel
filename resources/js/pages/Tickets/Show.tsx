import { Form, Link, usePage } from '@inertiajs/react';
import { AttachmentInput } from '@/components/AttachmentInput';
import { buttonClass, inputClass } from '@/components/Field';
import { Icon } from '@/components/Icon';
import { Wristband } from '@/components/Wristband';
import AppLayout from '@/layouts/AppLayout';
import { bandFor, fileSize, protocol, stamp, waited } from '@/lib/triage';
import { useNow } from '@/lib/useNow';
import type { Comment, SharedProps, Ticket } from '@/types';

interface Props {
    ticket: Ticket;
    can: { comment: boolean; assign: boolean; close: boolean };
}

export default function Show({ ticket, can }: Props) {
    const { auth } = usePage<SharedProps>().props;
    const now = useNow();
    const viewer = auth.user?.role === 'agent' ? 'agent' : 'customer';
    const band = bandFor(ticket, viewer, now);
    const assignedToMe = ticket.agent_id === auth.user?.id;

    return (
        <AppLayout title={`${protocol(ticket.id)} ${ticket.subject}`}>
            <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_17rem] lg:items-start">
                <div className="grid gap-6">
                    <Link
                        href={viewer === 'agent' ? '/agent' : '/tickets'}
                        className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-ink-soft hover:text-ink"
                    >
                        <Icon name="arrowLeft" /> {viewer === 'agent' ? 'Fila' : 'Meus chamados'}
                    </Link>
                    <header className="grid gap-3">
                        <div className="flex flex-wrap items-center gap-3">
                            <Wristband
                                band={band}
                                waited={
                                    ticket.status === 'open' || ticket.status === 'escalated'
                                        ? waited(ticket.last_customer_msg_at, now)
                                        : undefined
                                }
                            />
                            <span className="font-mono text-sm text-ink-soft">{protocol(ticket.id)}</span>
                        </div>
                        <h1 className="text-2xl font-bold tracking-tight text-balance">{ticket.subject}</h1>
                    </header>

                    <ol className="grid gap-3" aria-label="Mensagens">
                        {ticket.comments?.map((comment) => (
                            <Message key={comment.id} comment={comment} />
                        ))}
                    </ol>

                    {can.comment ? (
                        <Form
                            action={`/tickets/${ticket.id}/comments`}
                            method="post"
                            resetOnSuccess
                            options={{ preserveScroll: true }}
                            className="grid gap-3 rounded-lg border border-rule bg-panel p-4"
                        >
                            {({ errors, processing }) => (
                                <>
                                    <label htmlFor="body" className="text-sm font-bold">
                                        {viewer === 'agent' ? 'Responder ao funcionário' : 'Responder à TI'}
                                    </label>
                                    <textarea
                                        id="body"
                                        name="body"
                                        rows={4}
                                        required
                                        aria-invalid={!!errors.body}
                                        aria-describedby={errors.body ? 'body-error' : undefined}
                                        className={`${inputClass} resize-y leading-relaxed`}
                                    />
                                    {errors.body && (
                                        <p id="body-error" className="text-sm font-medium text-danger">
                                            {errors.body}
                                        </p>
                                    )}
                                    <div className="flex flex-wrap items-start justify-between gap-3">
                                        {/* Remonta após cada resposta para limpar a lista de arquivos escolhidos. */}
                                        <AttachmentInput
                                            key={ticket.comments?.length}
                                            id="attachments"
                                            errors={errors}
                                        />
                                        <button type="submit" disabled={processing} className={buttonClass.primary}>
                                            {processing ? 'Enviando…' : 'Enviar resposta'}
                                        </button>
                                    </div>
                                </>
                            )}
                        </Form>
                    ) : (
                        ticket.status === 'closed' && (
                            <p className="rounded-lg border border-rule bg-band-gray px-4 py-3 text-sm text-band-gray-ink">
                                Chamado fechado {ticket.closed_at && `em ${stamp(ticket.closed_at)}`}.{' '}
                                {viewer === 'customer' && 'Se o problema voltou, abra um chamado novo.'}
                            </p>
                        )
                    )}
                </div>

                <aside className="grid gap-4 rounded-lg border border-rule bg-panel p-4 text-sm lg:sticky lg:top-6">
                    <dl className="grid gap-3">
                        <Detail term="Funcionário">{ticket.customer?.name}</Detail>
                        <Detail term="Atendente">
                            {ticket.agent?.name ?? <span className="text-ink-soft">Ninguém ainda</span>}
                        </Detail>
                        <Detail term="Aberto em">{stamp(ticket.created_at)}</Detail>
                        <Detail term="Última mensagem do funcionário">{stamp(ticket.last_customer_msg_at)}</Detail>
                    </dl>
                    {(can.assign || can.close) && (
                        <div className="grid gap-2 border-t border-rule pt-4">
                            {can.assign && !assignedToMe && (
                                <Link
                                    href={`/tickets/${ticket.id}/assignment`}
                                    method="post"
                                    as="button"
                                    preserveScroll
                                    className={buttonClass.secondary}
                                >
                                    <Icon name="user" /> Assumir chamado
                                </Link>
                            )}
                            {can.close && (
                                <Link
                                    href={`/tickets/${ticket.id}/closure`}
                                    method="post"
                                    as="button"
                                    preserveScroll
                                    className={buttonClass.secondary}
                                >
                                    <Icon name="check" /> Fechar chamado
                                </Link>
                            )}
                        </div>
                    )}
                </aside>
            </div>
        </AppLayout>
    );
}

function Detail({ term, children }: { term: string; children: React.ReactNode }) {
    return (
        <div className="grid gap-0.5">
            <dt className="text-xs font-bold tracking-wide text-ink-soft uppercase">{term}</dt>
            <dd>{children}</dd>
        </div>
    );
}

function Message({ comment }: { comment: Comment }) {
    const staff = comment.user?.role === 'agent';

    return (
        <li
            className={`grid gap-2 rounded-lg border p-4 ${staff ? 'border-scrub/25 bg-scrub-tint' : 'border-rule bg-panel'}`}
        >
            <div className="flex flex-wrap items-baseline gap-x-2 text-sm">
                <span className="font-bold">{comment.user?.name}</span>
                {staff && <span className="rounded bg-scrub px-1.5 py-0.5 text-xs font-bold text-white">TI</span>}
                <time dateTime={comment.created_at} className="ml-auto font-mono text-xs text-ink-soft">
                    {stamp(comment.created_at)}
                </time>
            </div>
            <p className="max-w-[70ch] leading-relaxed whitespace-pre-line">{comment.body}</p>
            {comment.attachments && comment.attachments.length > 0 && (
                <ul className="flex flex-wrap gap-2 pt-1">
                    {comment.attachments.map((file) => (
                        <li key={file.id}>
                            <a
                                href={`/attachments/${file.id}`}
                                className="inline-flex items-center gap-1.5 rounded-md border border-rule-strong bg-panel px-2.5 py-1 text-sm font-medium hover:border-scrub hover:text-scrub"
                            >
                                <Icon name="paperclip" className="size-3.5" />
                                {file.original_name}
                                <span className="font-mono text-xs text-ink-soft">{fileSize(file.size)}</span>
                            </a>
                        </li>
                    ))}
                </ul>
            )}
        </li>
    );
}
