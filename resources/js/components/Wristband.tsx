import type { CSSProperties } from 'react';
import type { Band, Tone } from '@/lib/triage';

const tones: Record<Tone, string> = {
    red: 'bg-band-red text-band-red-ink [--band-fill:var(--color-band-red-fill)] ring-band-red-ink/25',
    orange: 'bg-band-orange text-band-orange-ink [--band-fill:var(--color-band-orange-fill)] ring-band-orange-ink/25',
    yellow: 'bg-band-yellow text-band-yellow-ink [--band-fill:var(--color-band-yellow-fill)] ring-band-yellow-ink/25',
    blue: 'bg-band-blue text-band-blue-ink [--band-fill:var(--color-band-blue-fill)] ring-band-blue-ink/25',
    gray: 'bg-band-gray text-band-gray-ink [--band-fill:var(--color-band-gray-fill)] ring-band-gray-ink/20',
};

interface Props {
    band: Band;
    /** Tempo de espera já formatado, mostrado à direita da etiqueta. */
    waited?: string;
}

// A pulseira: o furo do fecho, a etiqueta e, nos abertos, o preenchimento que mostra quanto das 24h já passou.
export function Wristband({ band, waited }: Props) {
    const fill = band.elapsed === null ? 0 : Math.round(band.elapsed * 100);
    const style = { '--fill': `${fill}%` } as CSSProperties;
    if (band.elapsed !== null) {
        const mix = (from: string, to: string) => `color-mix(in oklab, var(${from}), var(${to}) ${fill}%)`;
        Object.assign(style, {
            backgroundColor: mix('--color-band-yellow', '--color-band-orange'),
            '--band-fill': mix('--color-band-yellow-fill', '--color-band-orange-fill'),
            color: mix('--color-band-yellow-ink', '--color-band-orange-ink'),
        });
    }

    return (
        <span
            className={`relative inline-flex h-6 min-w-[9.5rem] items-center gap-2 overflow-hidden rounded-full pr-2.5 pl-2 text-xs font-bold ring-1 ring-inset ${tones[band.tone]}`}
            style={style}
            title={band.elapsed === null ? band.label : `${band.label}: ${fill}% das 24 h antes de escalar`}
        >
            {band.elapsed !== null && (
                <span
                    aria-hidden
                    className="absolute inset-y-0 left-0 w-(--fill) bg-(--band-fill) transition-[width] duration-700 ease-out"
                />
            )}
            <span
                aria-hidden
                className="relative size-2 shrink-0 rounded-full bg-current opacity-80 ring-2 ring-white/70"
            />
            <span className="relative whitespace-nowrap">{band.label}</span>
            {waited && <span className="relative ml-auto pl-1 font-mono font-medium whitespace-nowrap">{waited}</span>}
        </span>
    );
}
