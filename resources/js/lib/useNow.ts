import { useEffect, useState } from 'react';

/** Relógio que avança a cada minuto, para as pulseiras envelhecerem sem recarregar. */
export function useNow(intervalMs = 60_000): number {
    const [now, setNow] = useState(() => Date.now());

    useEffect(() => {
        const id = window.setInterval(() => setNow(Date.now()), intervalMs);
        return () => window.clearInterval(id);
    }, [intervalMs]);

    return now;
}
