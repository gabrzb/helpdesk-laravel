import { Head, Link, usePage } from '@inertiajs/react';
import { useConnectionStatus } from '@laravel/echo-react';
import type { ReactNode } from 'react';
import type { SharedProps } from '@/types';

interface Props {
    title: string;
    children: ReactNode;
}

export default function AppLayout({ title, children }: Props) {
    const { auth, name } = usePage<SharedProps>().props;
    const user = auth.user;
    const url = usePage().url;
    const isAgent = user?.role === 'agent';

    const nav = isAgent
        ? [
              { href: '/agent', label: 'Fila', match: /^\/(agent|tickets\/\d+)/ },
              { href: '/tickets', label: 'Todos os chamados', match: /^\/tickets\/?(\?|$)/ },
          ]
        : [{ href: '/tickets', label: 'Meus chamados', match: /^\/tickets/ }];

    return (
        <>
            <Head title={`${title} · ${name}`} />
            <a
                href="#conteudo"
                className="sr-only focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-50 focus:rounded-md focus:bg-panel focus:px-3 focus:py-2"
            >
                Pular para o conteúdo
            </a>
            <header className="bg-scrub text-white">
                <div className="mx-auto flex max-w-6xl flex-wrap items-center gap-x-6 gap-y-1 px-4 py-2 sm:h-14 sm:flex-nowrap sm:py-0 sm:px-6">
                    <Link
                        href={isAgent ? '/agent' : '/tickets'}
                        className="flex items-center gap-2 font-bold tracking-tight"
                    >
                        <span aria-hidden className="flex gap-0.5">
                            <span className="h-4 w-1.5 rounded-full bg-band-red-fill" />
                            <span className="h-4 w-1.5 rounded-full bg-band-orange-fill" />
                            <span className="h-4 w-1.5 rounded-full bg-band-yellow-fill" />
                            <span className="h-4 w-1.5 rounded-full bg-band-blue-fill" />
                        </span>
                        {name}
                    </Link>
                    <nav
                        aria-label="Principal"
                        className="order-last -mx-3 flex w-full items-center gap-1 overflow-x-auto sm:order-none sm:mx-0 sm:w-auto"
                    >
                        {nav.map((item) => {
                            const active = item.match.test(url);
                            return (
                                <Link
                                    key={item.href}
                                    href={item.href}
                                    aria-current={active ? 'page' : undefined}
                                    className="rounded-md px-3 py-1.5 text-sm font-medium whitespace-nowrap text-scrub-ink transition-colors hover:bg-white/10 hover:text-white aria-[current=page]:bg-white/15 aria-[current=page]:text-white"
                                >
                                    {item.label}
                                </Link>
                            );
                        })}
                    </nav>
                    <div className="ml-auto flex items-center gap-4 text-sm">
                        <ConnectionStatus />
                        {user && <span className="hidden text-scrub-ink md:inline">{user.name}</span>}
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="rounded-md px-2 py-1 font-medium text-scrub-ink hover:bg-white/10 hover:text-white"
                        >
                            Sair
                        </Link>
                    </div>
                </div>
            </header>
            <main id="conteudo" className="mx-auto max-w-6xl px-4 py-8 sm:px-6">
                {children}
            </main>
        </>
    );
}

const statusLabel: Record<string, string> = {
    connected: 'Ao vivo',
    connecting: 'Conectando…',
    reconnecting: 'Reconectando…',
    disconnected: 'Sem conexão',
    failed: 'Sem conexão',
};

function ConnectionStatus() {
    const status = useConnectionStatus();
    const live = status === 'connected';

    return (
        <span className="flex items-center gap-1.5 whitespace-nowrap text-scrub-ink" role="status">
            <span
                aria-hidden
                className={`size-2 rounded-full ${live ? 'bg-[#7fe0b0]' : 'bg-band-orange-fill motion-safe:animate-pulse'}`}
            />
            {statusLabel[status] ?? status}
        </span>
    );
}
