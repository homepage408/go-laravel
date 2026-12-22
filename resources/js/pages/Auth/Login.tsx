import { Form, Head, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AuthLayout from '../../layouts/AuthLayout';
import type { SharedProps } from '../../types';

function EyeIcon({ open }: { open: boolean }) {
    if (open) {
        return (
            <svg
                className="h-4 w-4"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.75"
                strokeLinecap="round"
                strokeLinejoin="round"
            >
                <path d="M17.94 17.94A10.94 10.94 0 0 1 12 20c-7 0-11-8-11-8a21.77 21.77 0 0 1 5.06-5.94" />
                <path d="M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a21.8 21.8 0 0 1-2.16 3.19" />
                <path d="M14.12 14.12a3 3 0 1 1-4.24-4.24" />
                <line x1="1" y1="1" x2="23" y2="23" />
            </svg>
        );
    }

    return (
        <svg
            className="h-4 w-4"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.75"
            strokeLinecap="round"
            strokeLinejoin="round"
        >
            <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" />
            <circle cx="12" cy="12" r="3" />
        </svg>
    );
}

const inputWrapClass =
    'relative after:absolute after:bottom-0 after:left-0 after:h-[1.5px] after:w-full after:origin-left after:scale-x-0 after:bg-stone-900 after:transition-transform after:duration-300 after:ease-out focus-within:after:scale-x-100';

const inputClass =
    'peer block w-full border-0 border-b border-stone-300 bg-transparent px-0 py-2.5 text-sm text-stone-900 placeholder:text-stone-400 focus:border-stone-300 focus:outline-none focus:ring-0 transition-colors';

const labelClass = 'block text-xs font-medium tracking-wide text-stone-500 uppercase';

export default function Login() {
    const { status } = usePage<SharedProps>().props;
    const [showPassword, setShowPassword] = useState(false);

    return (
        <AuthLayout>
            <Head title="Sign in" />

            <div className="mb-8">
                <h1 className="font-serif text-4xl font-normal tracking-tight text-stone-900">Welcome back</h1>
                <p className="mt-2 text-sm text-stone-500">Sign in to continue to your workspace.</p>
            </div>

            {typeof status === 'string' && status.length > 0 && (
                <div className="mb-6 border-l-2 border-emerald-500 pl-3.5 py-1 text-sm text-emerald-800">{status}</div>
            )}

            <Form action="/login" method="post" className="space-y-6">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="login-email" className={labelClass}>
                                Email
                            </label>
                            <div className={inputWrapClass}>
                                <input
                                    id="login-email"
                                    name="email"
                                    type="email"
                                    autoComplete="email"
                                    required
                                    placeholder="you@example.com"
                                    className={inputClass}
                                />
                            </div>
                            {errors.email && <p className="mt-1.5 text-xs text-red-600">{errors.email}</p>}
                        </div>

                        <div>
                            <label htmlFor="login-password" className={labelClass}>
                                Password
                            </label>
                            <div className={inputWrapClass}>
                                <input
                                    id="login-password"
                                    name="password"
                                    type={showPassword ? 'text' : 'password'}
                                    autoComplete="current-password"
                                    required
                                    placeholder="Enter your password"
                                    className={`${inputClass} pr-9`}
                                />
                                <button
                                    type="button"
                                    onClick={() => setShowPassword((v) => !v)}
                                    aria-label={showPassword ? 'Hide password' : 'Show password'}
                                    className="absolute right-0 bottom-2.5 cursor-pointer text-stone-400 transition-colors hover:text-stone-900"
                                >
                                    <EyeIcon open={showPassword} />
                                </button>
                            </div>
                            {errors.password && <p className="mt-1.5 text-xs text-red-600">{errors.password}</p>}
                        </div>

                        <div className="flex items-center justify-between pt-1">
                            <label
                                htmlFor="remember"
                                className="inline-flex cursor-pointer items-center gap-2 text-sm text-stone-600 select-none"
                            >
                                <input
                                    id="remember"
                                    name="remember"
                                    type="checkbox"
                                    value="true"
                                    className="h-4 w-4 rounded border-stone-300 text-stone-900 accent-stone-900 focus:ring-stone-900"
                                />
                                Remember me
                            </label>
                        </div>

                        <button
                            type="submit"
                            disabled={processing}
                            className="group relative flex w-full cursor-pointer items-center justify-center gap-2 rounded-full bg-stone-900 px-6 py-3 text-sm font-medium text-white transition-all duration-300 ease-out hover:-translate-y-0.5 hover:bg-stone-800 hover:shadow-lg hover:shadow-stone-900/15 focus:outline-none focus:ring-2 focus:ring-stone-900 focus:ring-offset-2 active:translate-y-0 active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-60"
                        >
                            <span>{processing ? 'Signing in...' : 'Sign in'}</span>
                            {!processing && (
                                <span className="transition-transform duration-300 group-hover:translate-x-1">
                                    &rarr;
                                </span>
                            )}
                        </button>
                    </>
                )}
            </Form>

            <p className="mt-7 text-center text-sm text-stone-500">
                Need an account? Ask your administrator to create one.
            </p>
        </AuthLayout>
    );
}
