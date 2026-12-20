import { Form, Head, usePage } from "@inertiajs/react";
import AuthLayout from "../../layouts/AuthLayout";
import type { SharedProps } from "../../types";

export default function Login() {
	const { status } = usePage<SharedProps>().props;

	return (
		<AuthLayout
			title="Sign in"
			description="Enter your email and password to access your account."
		>
			<Head title="Sign in" />

			{typeof status === "string" && status.length > 0 && (
				<div className="mb-5 rounded-lg border border-emerald-200 bg-emerald-50 px-3.5 py-2.5 text-sm text-emerald-800">
					{status}
				</div>
			)}

			<Form action="/login" method="post" className="space-y-4">
				{({ errors, processing }) => (
					<>
						<div>
							<label
								htmlFor="email"
								className="block text-sm font-medium text-stone-700"
							>
								Email
							</label>
							<input
								id="email"
								name="email"
								type="email"
								autoComplete="email"
								autoFocus
								required
								placeholder="you@example.com"
								className="mt-1.5 block w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:border-stone-900 focus:outline-none focus:ring-1 focus:ring-stone-900 transition-colors"
							/>
							{errors.email && (
								<p className="mt-1.5 text-xs text-red-600">{errors.email}</p>
							)}
						</div>

						<div>
							<label
								htmlFor="password"
								className="block text-sm font-medium text-stone-700"
							>
								Password
							</label>
							<input
								id="password"
								name="password"
								type="password"
								autoComplete="current-password"
								required
								placeholder="••••••••"
								className="mt-1.5 block w-full rounded-lg border border-stone-300 bg-white px-3 py-2 text-sm text-stone-900 placeholder:text-stone-400 focus:border-stone-900 focus:outline-none focus:ring-1 focus:ring-stone-900 transition-colors"
							/>
							{errors.password && (
								<p className="mt-1.5 text-xs text-red-600">{errors.password}</p>
							)}
						</div>

						<div className="flex items-center gap-2 pt-0.5">
							<input
								id="remember"
								name="remember"
								type="checkbox"
								value="true"
								className="h-4 w-4 rounded border-stone-300 text-stone-900 focus:ring-stone-900"
							/>
							<label htmlFor="remember" className="text-sm text-stone-600 select-none">
								Remember me
							</label>
						</div>

						<button
							type="submit"
							disabled={processing}
							className="mt-2 flex w-full items-center justify-center rounded-lg bg-stone-900 px-4 py-2.5 text-sm font-medium text-white hover:bg-stone-800 focus:outline-none focus:ring-2 focus:ring-stone-900 focus:ring-offset-2 disabled:cursor-not-allowed disabled:opacity-60 transition-all duration-150 active:scale-[0.99]"
						>
							{processing ? "Signing in..." : "Sign in"}
						</button>
					</>
				)}
			</Form>
		</AuthLayout>
	);
}
