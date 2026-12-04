import { Form, Link } from '@inertiajs/react';
import { AttachmentInput } from '@/components/AttachmentInput';
import { buttonClass, Field, inputClass } from '@/components/Field';
import { Icon } from '@/components/Icon';
import AppLayout from '@/layouts/AppLayout';

export default function Create() {
    return (
        <AppLayout title="Abrir chamado">
            <div className="mx-auto grid max-w-2xl gap-6">
                <Link
                    href="/tickets"
                    className="inline-flex w-fit items-center gap-1.5 text-sm font-medium text-ink-soft hover:text-ink"
                >
                    <Icon name="arrowLeft" /> Meus chamados
                </Link>
                <div className="grid gap-1">
                    <h1 className="text-2xl font-bold tracking-tight">Abrir chamado</h1>
                    <p className="text-ink-soft">
                        A TI tem 24 h para responder antes de o chamado subir de prioridade.
                    </p>
                </div>
                <Form action="/tickets" method="post" className="grid gap-5 rounded-lg border border-rule bg-panel p-6">
                    {({ errors, processing }) => (
                        <>
                            <Field
                                id="subject"
                                label="Assunto"
                                error={errors.subject}
                                hint="Ex.: Impressora do 3º andar não imprime"
                            >
                                <input
                                    id="subject"
                                    name="subject"
                                    maxLength={255}
                                    required
                                    autoFocus
                                    aria-invalid={!!errors.subject}
                                    aria-describedby={errors.subject ? 'subject-error' : undefined}
                                    className={inputClass}
                                />
                            </Field>
                            <Field
                                id="body"
                                label="O que aconteceu?"
                                error={errors.body}
                                hint="Conte o que você tentou fazer, a mensagem de erro e desde quando acontece."
                            >
                                <textarea
                                    id="body"
                                    name="body"
                                    rows={7}
                                    required
                                    aria-invalid={!!errors.body}
                                    aria-describedby={errors.body ? 'body-error' : undefined}
                                    className={`${inputClass} resize-y leading-relaxed`}
                                />
                            </Field>
                            <AttachmentInput id="attachments" errors={errors} />
                            <div className="flex items-center justify-end gap-3 border-t border-rule pt-5">
                                <Link href="/tickets" className={buttonClass.secondary}>
                                    Cancelar
                                </Link>
                                <button type="submit" disabled={processing} className={buttonClass.primary}>
                                    {processing ? 'Enviando…' : 'Abrir chamado'}
                                </button>
                            </div>
                        </>
                    )}
                </Form>
            </div>
        </AppLayout>
    );
}
