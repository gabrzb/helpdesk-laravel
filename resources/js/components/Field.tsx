import type { ReactNode } from 'react';

interface Props {
    id: string;
    label: string;
    error?: string;
    hint?: string;
    children: ReactNode;
}

export function Field({ id, label, error, hint, children }: Props) {
    return (
        <div className="grid gap-1.5">
            <label htmlFor={id} className="text-sm font-bold text-ink">
                {label}
            </label>
            {children}
            {error ? (
                <p id={`${id}-error`} className="text-sm font-medium text-danger">
                    {error}
                </p>
            ) : (
                hint && <p className="text-sm text-ink-soft">{hint}</p>
            )}
        </div>
    );
}

export const inputClass =
    'w-full rounded-md border border-rule-strong bg-panel px-3 py-2 text-[0.9375rem] text-ink placeholder:text-ink-soft/80 transition-colors hover:border-ink-soft focus:border-scrub focus:outline-2 focus:outline-offset-0 focus:outline-scrub/30 aria-invalid:border-danger';

export const buttonClass = {
    primary:
        'inline-flex h-10 items-center justify-center gap-2 rounded-md bg-scrub px-4 text-sm font-bold text-white transition-colors hover:bg-scrub-deep active:translate-y-px disabled:cursor-not-allowed disabled:opacity-60',
    secondary:
        'inline-flex h-10 items-center justify-center gap-2 rounded-md border border-rule-strong bg-panel px-4 text-sm font-bold text-ink transition-colors hover:border-ink-soft hover:bg-ground active:translate-y-px disabled:cursor-not-allowed disabled:opacity-60',
    danger: 'inline-flex h-10 items-center justify-center gap-2 rounded-md border border-danger/40 bg-panel px-4 text-sm font-bold text-danger transition-colors hover:bg-band-red/50 active:translate-y-px disabled:cursor-not-allowed disabled:opacity-60',
};
