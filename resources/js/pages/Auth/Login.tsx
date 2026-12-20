import { Form, Head, usePage } from '@inertiajs/react';
import { useState } from 'react';
import AuthLayout from '../../layouts/AuthLayout';
import type { SharedProps } from '../../types';

type AuthMode = 'login' | 'register';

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
    const [mode, setMode] = useState<AuthMode>('login');
    const [showLoginPassword, setShowLoginPassword] = useState(false);
    const [showRegisterPassword, setShowRegisterPassword] = useState(false);

    const isRegister = mode === 'register';

    return (
        <AuthLayout>
            <Head title={isRegister ? 'Create account' : 'Sign in'} />

            {/* Animated Heading */}
            <div className="relative mb-8 h-20 overflow-hidden">
                <div
                    className={`absolute inset-0 transition-all duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none ${
                        isRegister
                            ? 'pointer-events-none -translate-y-4 opacity-0 blur-[2px]'
                            : 'translate-y-0 opacity-100 blur-0'
                    }`}
                    aria-hidden={isRegister}
                >
                    <h1 className="font-serif text-4xl font-normal tracking-tight text-stone-900">Welcome back</h1>
                    <p className="mt-2 text-sm text-stone-500">Sign in to continue to your workspace.</p>
                </div>

                <div
                    className={`absolute inset-0 transition-all duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none ${
                        isRegister
                            ? 'translate-y-0 opacity-100 blur-0'
                            : 'pointer-events-none translate-y-4 opacity-0 blur-[2px]'
                    }`}
                    aria-hidden={!isRegister}
                >
                    <h1 className="font-serif text-4xl font-normal tracking-tight text-stone-900">Create account</h1>
                    <p className="mt-2 text-sm text-stone-500">Start fresh in just a few seconds.</p>
                </div>
            </div>

            {/* Smooth Sliding Pill Switcher */}
            <div
                role="tablist"
                aria-label="Authentication mode"
                className="relative mb-9 grid grid-cols-2 rounded-full bg-stone-200/70 p-1 backdrop-blur-xs"
            >
                <span
                    aria-hidden="true"
                    className={`pointer-events-none absolute top-1 bottom-1 left-1 w-[calc(50%-0.25rem)] rounded-full bg-stone-900 shadow-sm transition-transform duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none ${
                        isRegister ? 'translate-x-full' : 'translate-x-0'
                    }`}
                />
                <button
                    type="button"
                    role="tab"
                    aria-selected={!isRegister}
                    onClick={() => setMode('login')}
                    className={`relative z-10 cursor-pointer rounded-full py-2 text-xs font-medium tracking-wide transition-colors duration-300 ${
                        !isRegister ? 'text-white' : 'text-stone-600 hover:text-stone-900'
                    }`}
                >
                    Sign in
                </button>
                <button
                    type="button"
                    role="tab"
                    aria-selected={isRegister}
                    onClick={() => setMode('register')}
                    className={`relative z-10 cursor-pointer rounded-full py-2 text-xs font-medium tracking-wide transition-colors duration-300 ${
                        isRegister ? 'text-white' : 'text-stone-600 hover:text-stone-900'
                    }`}
                >
                    Register
                </button>
            </div>

            {typeof status === 'string' && status.length > 0 && (
                <div className="mb-6 border-l-2 border-emerald-500 pl-3.5 py-1 text-sm text-emerald-800">{status}</div>
            )}

            {/* Sliding Dual Form Track (pure CSS motion) */}
            <div className="relative overflow-hidden">
                <div
                    className={`grid w-[200%] grid-cols-2 transition-transform duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none ${
                        isRegister ? '-translate-x-1/2' : 'translate-x-0'
                    }`}
                >
                    {/* Login Panel */}
                    <div
                        aria-hidden={isRegister}
                        className={`pr-1 transition-all duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none ${
                            isRegister ? 'pointer-events-none scale-[0.98] opacity-0' : 'scale-100 opacity-100'
                        }`}
                    >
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
                                                tabIndex={isRegister ? -1 : 0}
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
                                                type={showLoginPassword ? 'text' : 'password'}
                                                autoComplete="current-password"
                                                tabIndex={isRegister ? -1 : 0}
                                                required
                                                placeholder="Enter your password"
                                                className={`${inputClass} pr-9`}
                                            />
                                            <button
                                                type="button"
                                                tabIndex={isRegister ? -1 : 0}
                                                onClick={() => setShowLoginPassword((v) => !v)}
                                                aria-label={showLoginPassword ? 'Hide password' : 'Show password'}
                                                className="absolute right-0 bottom-2.5 cursor-pointer text-stone-400 transition-colors hover:text-stone-900"
                                            >
                                                <EyeIcon open={showLoginPassword} />
                                            </button>
                                        </div>
                                        {errors.password && (
                                            <p className="mt-1.5 text-xs text-red-600">{errors.password}</p>
                                        )}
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
                                                tabIndex={isRegister ? -1 : 0}
                                                className="h-4 w-4 rounded border-stone-300 text-stone-900 accent-stone-900 focus:ring-stone-900"
                                            />
                                            Remember me
                                        </label>
                                    </div>

                                    <button
                                        type="submit"
                                        tabIndex={isRegister ? -1 : 0}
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
                            New here?{' '}
                            <button
                                type="button"
                                tabIndex={isRegister ? -1 : 0}
                                onClick={() => setMode('register')}
                                className="cursor-pointer font-medium text-stone-900 underline decoration-stone-300 underline-offset-4 transition-colors hover:decoration-stone-900"
                            >
                                Create an account
                            </button>
                        </p>
                    </div>

                    {/* Register Panel */}
                    <div
                        aria-hidden={!isRegister}
                        className={`pl-1 transition-all duration-500 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none ${
                            isRegister ? 'scale-100 opacity-100' : 'pointer-events-none scale-[0.98] opacity-0'
                        }`}
                    >
                        <Form action="/register" method="post" className="space-y-5">
                            {({ errors, processing }) => (
                                <>
                                    <div>
                                        <label htmlFor="register-name" className={labelClass}>
                                            Full name
                                        </label>
                                        <div className={inputWrapClass}>
                                            <input
                                                id="register-name"
                                                name="name"
                                                type="text"
                                                autoComplete="name"
                                                tabIndex={isRegister ? 0 : -1}
                                                required
                                                placeholder="Jane Doe"
                                                className={inputClass}
                                            />
                                        </div>
                                        {errors.name && <p className="mt-1.5 text-xs text-red-600">{errors.name}</p>}
                                    </div>

                                    <div>
                                        <label htmlFor="register-email" className={labelClass}>
                                            Email
                                        </label>
                                        <div className={inputWrapClass}>
                                            <input
                                                id="register-email"
                                                name="email"
                                                type="email"
                                                autoComplete="email"
                                                tabIndex={isRegister ? 0 : -1}
                                                required
                                                placeholder="you@example.com"
                                                className={inputClass}
                                            />
                                        </div>
                                        {errors.email && <p className="mt-1.5 text-xs text-red-600">{errors.email}</p>}
                                    </div>

                                    <div>
                                        <label htmlFor="register-password" className={labelClass}>
                                            Password
                                        </label>
                                        <div className={inputWrapClass}>
                                            <input
                                                id="register-password"
                                                name="password"
                                                type={showRegisterPassword ? 'text' : 'password'}
                                                autoComplete="new-password"
                                                tabIndex={isRegister ? 0 : -1}
                                                required
                                                placeholder="Create a password"
                                                className={`${inputClass} pr-9`}
                                            />
                                            <button
                                                type="button"
                                                tabIndex={isRegister ? 0 : -1}
                                                onClick={() => setShowRegisterPassword((v) => !v)}
                                                aria-label={showRegisterPassword ? 'Hide password' : 'Show password'}
                                                className="absolute right-0 bottom-2.5 cursor-pointer text-stone-400 transition-colors hover:text-stone-900"
                                            >
                                                <EyeIcon open={showRegisterPassword} />
                                            </button>
                                        </div>
                                        {errors.password && (
                                            <p className="mt-1.5 text-xs text-red-600">{errors.password}</p>
                                        )}
                                    </div>

                                    <div>
                                        <label htmlFor="register-password-confirmation" className={labelClass}>
                                            Confirm password
                                        </label>
                                        <div className={inputWrapClass}>
                                            <input
                                                id="register-password-confirmation"
                                                name="password_confirmation"
                                                type={showRegisterPassword ? 'text' : 'password'}
                                                autoComplete="new-password"
                                                tabIndex={isRegister ? 0 : -1}
                                                required
                                                placeholder="Repeat your password"
                                                className={inputClass}
                                            />
                                        </div>
                                        {errors.password_confirmation && (
                                            <p className="mt-1.5 text-xs text-red-600">
                                                {errors.password_confirmation}
                                            </p>
                                        )}
                                    </div>

                                    <button
                                        type="submit"
                                        tabIndex={isRegister ? 0 : -1}
                                        disabled={processing}
                                        className="group relative flex w-full cursor-pointer items-center justify-center gap-2 rounded-full bg-stone-900 px-6 py-3 text-sm font-medium text-white transition-all duration-300 ease-out hover:-translate-y-0.5 hover:bg-stone-800 hover:shadow-lg hover:shadow-stone-900/15 focus:outline-none focus:ring-2 focus:ring-stone-900 focus:ring-offset-2 active:translate-y-0 active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-60"
                                    >
                                        <span>{processing ? 'Creating account...' : 'Create account'}</span>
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
                            Already have an account?{' '}
                            <button
                                type="button"
                                tabIndex={isRegister ? 0 : -1}
                                onClick={() => setMode('login')}
                                className="cursor-pointer font-medium text-stone-900 underline decoration-stone-300 underline-offset-4 transition-colors hover:decoration-stone-900"
                            >
                                Sign in
                            </button>
                        </p>
                    </div>
                </div>
            </div>
        </AuthLayout>
    );
}
