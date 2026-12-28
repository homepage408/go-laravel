import { Head, Link, router, usePage } from '@inertiajs/react';
import { type PropsWithChildren, type ReactNode, useState } from 'react';
import type { MenuSection, SharedProps, Workplace } from '../types';

interface Props extends PropsWithChildren {
    title: string;
    /** The list that this page belongs to. */
    parent?: { label: string; href: string };
    action?: ReactNode;
}

export default function AppLayout({ title, parent, action, children }: Props) {
    const { props, url } = usePage<SharedProps>();
    const { auth, name, status, problem, navigation = [], workplace } = props;
    const [menuOpen, setMenuOpen] = useState(false);

    return (
        <div className="min-h-screen bg-canvas text-ink lg:grid lg:grid-cols-[15.5rem_1fr]">
            <Head title={title} />
            <a
                href="#isi"
                className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-10 focus:rounded focus:bg-white focus:px-4 focus:py-2"
            >
                Langsung ke isi
            </a>

            <div className="flex flex-col border-line max-lg:border-b lg:sticky lg:top-0 lg:h-screen lg:border-r">
                <div className="flex items-center justify-between gap-4 px-4 py-3 sm:px-6 lg:pt-7 lg:pb-4">
                    <span className="heading text-lg">{name}</span>
                    <button
                        type="button"
                        aria-expanded={menuOpen}
                        aria-controls="menu"
                        onClick={() => setMenuOpen(!menuOpen)}
                        className="min-h-11 cursor-pointer rounded border border-control bg-white px-4 text-sm font-semibold lg:hidden"
                    >
                        {menuOpen ? 'Tutup menu' : 'Menu'}
                    </button>
                </div>

                <div id="menu" className={`min-h-0 flex-1 flex-col lg:flex ${menuOpen ? 'flex' : 'hidden'}`}>
                    {workplace && <Workplaces workplace={workplace} />}
                    <nav aria-label="Menu utama" className="flex-1 px-3 pb-4 lg:overflow-y-auto">
                        {navigation.map((section) => (
                            <Section key={section.label} section={section} path={url.split('?')[0]} />
                        ))}
                    </nav>
                    <div className="border-t border-line px-6 py-3 text-sm">
                        <p className="truncate font-medium">{auth.user?.name}</p>
                        <p className="truncate text-muted">{auth.user?.email}</p>
                        <div className="mt-1 -ml-2 flex flex-wrap">
                            <AccountLink href="/settings/password">Kata sandi</AccountLink>
                            <AccountLink href="/settings/two-factor">Dua langkah</AccountLink>
                            <Link href="/logout" method="post" as="button" className={accountLink}>
                                Keluar
                            </Link>
                        </div>
                    </div>
                </div>
            </div>

            <main id="isi" className="min-w-0 px-4 py-6 sm:px-6 lg:px-10 lg:py-7">
                <header className="flex min-h-10 flex-wrap items-end justify-between gap-x-6 gap-y-4">
                    <div className="min-w-0">
                        {parent && (
                            <Link
                                href={parent.href}
                                viewTransition
                                className="mb-1 inline-block font-medium text-carbon underline-offset-4 hover:underline"
                            >
                                {parent.label}
                            </Link>
                        )}
                        <h1 tabIndex={-1} className="heading text-[clamp(1.5rem,7vw,1.875rem)] break-words">
                            {title}
                        </h1>
                    </div>
                    {action && <div className="flex flex-wrap gap-2">{action}</div>}
                </header>
                <p role="status" className="mt-2 min-h-6 text-sm font-medium text-carbon">
                    {status}
                </p>
                {problem && (
                    <p role="alert" className="mb-4 rounded bg-ply-pink px-4 py-3 font-medium">
                        {problem}
                    </p>
                )}
                <div className="mt-3">{children}</div>
            </main>
        </div>
    );
}

const accountLink =
    'inline-flex min-h-9 cursor-pointer items-center rounded px-2 font-medium text-muted transition-colors duration-120 hover:text-ink pointer-coarse:min-h-11';

function AccountLink({ href, children }: { href: string; children: string }) {
    return (
        <Link href={href} viewTransition className={accountLink}>
            {children}
        </Link>
    );
}

function Section({ section, path }: { section: MenuSection; path: string }) {
    const current = section.items.some((item) => path === item.href || path.startsWith(`${item.href}/`));
    const items = (
        <ul>
            {section.items.map((item) => (
                <MenuLink key={item.href} {...item} active={path === item.href || path.startsWith(`${item.href}/`)} />
            ))}
        </ul>
    );
    if (!section.label) return items;

    return (
        <details open={current} className="group mt-1">
            <summary className="flex min-h-10 cursor-pointer list-none items-center justify-between rounded px-3 font-semibold transition-colors duration-120 hover:bg-line/50 pointer-coarse:min-h-11">
                {section.label}
                <svg
                    aria-hidden="true"
                    viewBox="0 0 12 12"
                    className="size-3 fill-none stroke-muted stroke-2 transition-transform duration-120 group-open:rotate-90"
                >
                    <path d="M4 2l4 4-4 4" />
                </svg>
            </summary>
            {items}
        </details>
    );
}

function MenuLink({ label, href, active }: { label: string; href: string; active: boolean }) {
    return (
        <li>
            <Link
                href={href}
                viewTransition
                aria-current={active ? 'page' : undefined}
                className={`relative flex min-h-9 items-center px-3 py-1.5 leading-tight -outline-offset-2 transition-colors duration-120 pointer-coarse:min-h-11 ${
                    active ? 'font-semibold text-carbon' : 'text-muted hover:text-ink'
                }`}
            >
                {active && (
                    <span
                        aria-hidden="true"
                        className="absolute inset-y-2 left-0 w-0.75 bg-carbon [view-transition-name:nav-marker]"
                    />
                )}
                {label}
            </Link>
        </li>
    );
}

/** Switches between companies and branches. People with only one see its name. */
function Workplaces({ workplace }: { workplace: Workplace }) {
    const { companies, branches, allBranches } = workplace;
    const change = (company: number, branch: number) =>
        router.put('/workplace', { company_id: company, branch_id: branch });
    const select =
        'min-h-9 w-full cursor-pointer truncate rounded border border-line bg-white px-2 text-sm pointer-coarse:min-h-11';

    return (
        <div className="space-y-1.5 px-6 pb-3">
            {companies.length > 1 ? (
                <select
                    aria-label="Perusahaan"
                    value={workplace.company}
                    onChange={(event) => change(Number(event.target.value), 0)}
                    className={`${select} font-semibold`}
                >
                    {companies.map((company) => (
                        <option key={company.id} value={company.id}>
                            {company.name}
                        </option>
                    ))}
                </select>
            ) : (
                <p className="truncate text-sm font-medium text-muted">{workplace.companyName}</p>
            )}
            {branches.length > 1 && (
                <select
                    aria-label="Cabang"
                    value={workplace.branch ?? 0}
                    onChange={(event) => change(workplace.company, Number(event.target.value))}
                    className={select}
                >
                    {allBranches && <option value={0}>Semua cabang</option>}
                    {branches.map((branch) => (
                        <option key={branch.id} value={branch.id}>
                            {branch.name}
                        </option>
                    ))}
                </select>
            )}
        </div>
    );
}
