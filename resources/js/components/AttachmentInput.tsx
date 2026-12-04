import { useState } from 'react';
import { Icon } from '@/components/Icon';
import { fileSize } from '@/lib/triage';

interface Props {
    id: string;
    errors: Record<string, string>;
}

// Coleta erros por arquivo (attachments.0, attachments.1...) além do erro da lista.
export function AttachmentInput({ id, errors }: Props) {
    const [files, setFiles] = useState<File[]>([]);
    const fileErrors = Object.entries(errors).filter(
        ([key]) => key === 'attachments' || key.startsWith('attachments.'),
    );

    return (
        <div className="grid gap-2">
            <label
                htmlFor={id}
                className="inline-flex w-fit cursor-pointer items-center gap-2 rounded-md border border-dashed border-rule-strong px-3 py-1.5 text-sm font-bold text-ink-soft transition-colors hover:border-scrub hover:text-scrub has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-scrub"
            >
                <Icon name="paperclip" />
                Anexar arquivos
                <input
                    id={id}
                    name="attachments[]"
                    type="file"
                    multiple
                    accept=".pdf,.png,.jpg,.jpeg,.gif,.webp,.txt"
                    className="sr-only"
                    onChange={(e) => setFiles(Array.from(e.currentTarget.files ?? []))}
                />
            </label>
            {files.length > 0 ? (
                <ul className="flex flex-wrap gap-2 text-sm">
                    {files.map((file, i) => (
                        <li key={i} className="rounded-md bg-scrub-tint px-2 py-1 text-ink">
                            {file.name} <span className="font-mono text-ink-soft">{fileSize(file.size)}</span>
                        </li>
                    ))}
                </ul>
            ) : (
                <p className="text-sm text-ink-soft">PDF, imagem ou TXT. Até 5 arquivos de 5 MB.</p>
            )}
            {fileErrors.map(([key, message]) => (
                <p key={key} className="text-sm font-medium text-danger">
                    {message}
                </p>
            ))}
        </div>
    );
}
