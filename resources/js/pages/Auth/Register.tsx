import { Form, Link } from '@inertiajs/react';
import { buttonClass, Field, inputClass } from '@/components/Field';
import AuthLayout from '@/layouts/AuthLayout';

export default function Register() {
    return (
        <AuthLayout
            title="Criar conta"
            intro="A conta serve para abrir chamados e receber as respostas da TI por e-mail."
        >
            <Form
                action="/register"
                method="post"
                resetOnError={['password', 'password_confirmation']}
                className="grid gap-5"
            >
                {({ errors, processing }) => (
                    <>
                        <Field id="name" label="Nome" error={errors.name}>
                            <input
                                id="name"
                                name="name"
                                autoComplete="name"
                                required
                                autoFocus
                                aria-invalid={!!errors.name}
                                aria-describedby={errors.name ? 'name-error' : undefined}
                                className={inputClass}
                            />
                        </Field>
                        <Field id="email" label="E-mail" error={errors.email}>
                            <input
                                id="email"
                                name="email"
                                type="email"
                                autoComplete="email"
                                required
                                aria-invalid={!!errors.email}
                                aria-describedby={errors.email ? 'email-error' : undefined}
                                className={inputClass}
                            />
                        </Field>
                        <Field id="password" label="Senha" error={errors.password} hint="Pelo menos 8 caracteres.">
                            <input
                                id="password"
                                name="password"
                                type="password"
                                autoComplete="new-password"
                                required
                                aria-invalid={!!errors.password}
                                aria-describedby={errors.password ? 'password-error' : undefined}
                                className={inputClass}
                            />
                        </Field>
                        <Field id="password_confirmation" label="Confirme a senha" error={errors.password_confirmation}>
                            <input
                                id="password_confirmation"
                                name="password_confirmation"
                                type="password"
                                autoComplete="new-password"
                                required
                                className={inputClass}
                            />
                        </Field>
                        <button type="submit" disabled={processing} className={buttonClass.primary}>
                            {processing ? 'Criando conta…' : 'Criar conta'}
                        </button>
                        <p className="text-sm text-ink-soft">
                            Já tem conta?{' '}
                            <Link href="/login" className="font-bold text-scrub underline">
                                Entrar
                            </Link>
                        </p>
                    </>
                )}
            </Form>
        </AuthLayout>
    );
}
