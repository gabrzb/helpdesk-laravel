import { Head, Link } from '@inertiajs/react';

interface Props {
    error: { status: number; message: string };
}

const messages: Record<number, string> = {
    403: 'Você não tem permissão para isso.',
    404: 'Não encontramos esta página ou chamado.',
    419: 'A página expirou. Volte e tente de novo.',
    429: 'Muitas tentativas seguidas. Espere um minuto.',
    500: 'Algo deu errado do nosso lado.',
};

export default function Error({ error }: Props) {
    return (
        <>
            <Head title={String(error.status)} />
            <main className="flex min-h-dvh items-center justify-center px-6">
                <div className="grid max-w-sm gap-3 text-center">
                    <p className="font-mono text-sm text-ink-soft">Erro {error.status}</p>
                    <h1 className="text-xl font-bold">{messages[error.status] ?? error.message}</h1>
                    <Link href="/" className="font-bold text-scrub underline">
                        Voltar ao início
                    </Link>
                </div>
            </main>
        </>
    );
}
