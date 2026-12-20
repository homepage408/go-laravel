import { Link, usePage } from "@inertiajs/react";
import type { PropsWithChildren } from "react";
import type { SharedProps } from "../types";

interface AuthLayoutProps extends PropsWithChildren {
	title: string;
	description?: string;
}

export default function AuthLayout({ title, description, children }: AuthLayoutProps) {
	const { name } = usePage<SharedProps>().props;

	return (
		<div className="min-h-screen bg-stone-50 text-stone-900 flex flex-col justify-center px-4 py-12 sm:px-6 lg:px-8">
			<div className="mx-auto w-full max-w-sm">
				<div className="mb-8 text-center">
					<Link
						href="/"
						className="inline-block text-sm font-semibold tracking-tight text-stone-900 hover:text-stone-600 transition-colors"
					>
						{name || "Laravel"}
					</Link>
				</div>

				<div className="rounded-xl border border-stone-200/80 bg-white p-6 shadow-xs sm:p-8 transition-all duration-200">
					<div className="mb-6">
						<h1 className="text-xl font-semibold tracking-tight text-stone-900">{title}</h1>
						{description && (
							<p className="mt-1.5 text-sm text-stone-500">{description}</p>
						)}
					</div>

					{children}
				</div>
			</div>
		</div>
	);
}
