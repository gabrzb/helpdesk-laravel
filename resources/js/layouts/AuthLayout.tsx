import { Head, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';
import type { SharedProps } from '@/types';

interface Props {
    title: string;
    intro: string;
    children: ReactNode;
}

export default function AuthLayout({ title, intro, children }: Props) {
    const { name } = usePage<SharedProps>().props;

    return (
        <>
            <Head title={`${title} · ${name}`} />
            <div className="grid min-h-dvh lg:grid-cols-[minmax(0,1fr)_minmax(0,1.1fr)]">
                <aside className="hidden flex-col justify-between bg-scrub p-10 text-white lg:flex">
                    <p className="flex items-center gap-2 font-bold tracking-tight">{name}</p>
                    <div className="grid max-w-md gap-6">
                        <p className="text-3xl leading-tight font-bold text-balance">
                            Chamado de TI com fila por ordem de espera.
                        </p>
                        <ul className="grid gap-2.5 text-sm text-scrub-ink">
                            <li className="flex items-center gap-3">
                                <span className="h-2.5 w-8 rounded-full bg-band-yellow-fill" /> Na fila da TI: a
                                contagem de 24 h começa
                            </li>
                            <li className="flex items-center gap-3">
                                <span className="h-2.5 w-8 rounded-full bg-band-orange-fill" /> Passou da metade sem
                                resposta
                            </li>
                            <li className="flex items-center gap-3">
                                <span className="h-2.5 w-8 rounded-full bg-band-red-fill" /> 24 h sem resposta: escalado
                            </li>
                            <li className="flex items-center gap-3">
                                <span className="h-2.5 w-8 rounded-full bg-band-blue-fill" /> A TI respondeu: aguardando
                                você
                            </li>
                        </ul>
                    </div>
                    <p className="text-xs text-scrub-ink/80">Suporte interno de TI</p>
                </aside>
                <main className="flex items-center justify-center px-6 py-12">
                    <div className="grid w-full max-w-sm gap-8">
                        <div className="grid gap-2">
                            <p className="font-bold tracking-tight text-scrub lg:hidden">{name}</p>
                            <h1 className="text-2xl font-bold tracking-tight">{title}</h1>
                            <p className="text-ink-soft">{intro}</p>
                        </div>
                        {children}
                    </div>
                </main>
            </div>
        </>
    );
}
