import type { Role, Ticket } from '@/types';

export type Tone = 'red' | 'orange' | 'yellow' | 'blue' | 'gray';

export interface Band {
    tone: Tone;
    label: string;
    /** Fração da janela de 24h já consumida, só para chamados abertos. */
    elapsed: number | null;
}

const WINDOW_MS = 24 * 60 * 60 * 1000;

// Espelha models.ShouldEscalate: aberto vira laranja na metade da janela e o workflow o torna vermelho ao fim dela.
export function bandFor(ticket: Ticket, viewer: Role, now: number): Band {
    switch (ticket.status) {
        case 'closed':
            return { tone: 'gray', label: 'Fechado', elapsed: null };
        case 'escalated':
            return { tone: 'red', label: 'Escalado', elapsed: null };
        case 'waiting_customer':
            return {
                tone: 'blue',
                label: viewer === 'agent' ? 'Aguardando funcionário' : 'Aguardando você',
                elapsed: null,
            };
        case 'open': {
            const elapsed = Math.min(1, Math.max(0, (now - Date.parse(ticket.last_customer_msg_at)) / WINDOW_MS));
            return {
                tone: elapsed < 0.5 ? 'yellow' : 'orange',
                label: viewer === 'agent' ? 'Aguardando TI' : 'Na fila da TI',
                elapsed,
            };
        }
    }
}

const relative = new Intl.RelativeTimeFormat('pt-BR', { numeric: 'auto' });
const absolute = new Intl.DateTimeFormat('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

export function waited(iso: string, now: number): string {
    const minutes = Math.max(0, Math.floor((now - Date.parse(iso)) / 60000));
    if (minutes < 60) return `${minutes} min`;
    const hours = Math.floor(minutes / 60);
    if (hours < 48) return `${hours} h`;
    return `${Math.floor(hours / 24)} d`;
}

export function ago(iso: string, now: number): string {
    const minutes = Math.round((Date.parse(iso) - now) / 60000);
    if (Math.abs(minutes) < 60) return relative.format(minutes, 'minute');
    const hours = Math.round(minutes / 60);
    if (Math.abs(hours) < 24) return relative.format(hours, 'hour');
    return relative.format(Math.round(hours / 24), 'day');
}

export function stamp(iso: string): string {
    return absolute.format(new Date(iso));
}

export function protocol(id: number): string {
    return `#${String(id).padStart(5, '0')}`;
}

export function fileSize(bytes: number): string {
    if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1).replace('.', ',')} MB`;
}
