import { Form, Link } from '@inertiajs/react';
import { buttonClass, Field, inputClass } from '@/components/Field';
import AuthLayout from '@/layouts/AuthLayout';

export default function Login() {
    return (
        <AuthLayout title="Entrar" intro="Use o e-mail da empresa para abrir e acompanhar chamados.">
            <Form action="/login" method="post" resetOnError={['password']} className="grid gap-5">
                {({ errors, processing }) => (
                    <>
                        <Field id="email" label="E-mail" error={errors.email}>
                            <input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                required
                                autoFocus
                                aria-invalid={!!errors.email}
                                aria-describedby={errors.email ? 'email-error' : undefined}
                                className={inputClass}
                            />
                        </Field>
                        <Field id="password" label="Senha" error={errors.password}>
                            <input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="current-password"
                                required
                                aria-invalid={!!errors.password}
                                aria-describedby={errors.password ? 'password-error' : undefined}
                                className={inputClass}
                            />
                        </Field>
                        <label className="flex items-center gap-2 text-sm text-ink-soft">
                            <input type="checkbox" name="remember" value="true" className="size-4 accent-scrub" />
                            Manter conectado neste computador
                        </label>
                        <button type="submit" disabled={processing} className={buttonClass.primary}>
                            {processing ? 'Entrando…' : 'Entrar'}
                        </button>
                        <p className="text-sm text-ink-soft">
                            Primeiro acesso?{' '}
                            <Link href="/register" className="font-bold text-scrub underline">
                                Criar conta
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
