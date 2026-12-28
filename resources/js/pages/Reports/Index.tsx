import { Link, usePoll } from '@inertiajs/react';
import Status from '../../components/Status';
import AppLayout from '../../layouts/AppLayout';
import { asText, formatDateTime } from '../../lib/format';
import type { Row } from '../../types';

interface Props {
    reports: { slug: string; name: string; section: string; description: string }[];
    exports: Row[] | null;
}

export default function ReportsIndex({ reports, exports }: Props) {
    const sections = [...new Set(reports.map((report) => report.section))];
    const files = exports ?? [];

    return (
        <AppLayout title="Laporan">
            {files.some((file) => file.status === 'queued') && <Refresh />}
            <div className="space-y-9">
                {sections.map((section) => (
                    <section key={section} aria-labelledby={section}>
                        <h2 id={section} className="heading mb-2 text-xl">
                            {section}
                        </h2>
                        <ul className="divide-y divide-line border-y border-line">
                            {reports
                                .filter((report) => report.section === section)
                                .map((report) => (
                                    <li key={report.slug}>
                                        <Link
                                            href={`/reports/${report.slug}`}
                                            viewTransition
                                            className="group grid gap-x-6 py-3 sm:grid-cols-[15rem_1fr]"
                                        >
                                            <span className="font-semibold text-carbon underline-offset-4 group-hover:underline">
                                                {report.name}
                                            </span>
                                            <span className="text-muted">{report.description}</span>
                                        </Link>
                                    </li>
                                ))}
                        </ul>
                    </section>
                ))}
                {files.length > 0 && (
                    <section aria-labelledby="unduhan">
                        <h2 id="unduhan" className="heading mb-2 text-xl">
                            Unduhan
                        </h2>
                        <ul className="divide-y divide-line rounded border border-line bg-white">
                            {files.map((file) => (
                                <li
                                    key={asText(file.id)}
                                    className="flex flex-wrap items-center gap-x-5 gap-y-1 px-4 py-3"
                                >
                                    <span className="font-medium">{asText(file.report)}</span>
                                    <span className="text-sm text-muted uppercase">{asText(file.format)}</span>
                                    <Status value={asText(file.status)} />
                                    {file.status === 'ready' && (
                                        <a
                                            href={`/exports/${asText(file.id)}`}
                                            className="font-semibold text-carbon underline-offset-4 hover:underline"
                                        >
                                            Unduh
                                        </a>
                                    )}
                                    <span className="ml-auto text-sm text-muted">
                                        Dihapus {formatDateTime(asText(file.expires_at))}
                                    </span>
                                </li>
                            ))}
                        </ul>
                    </section>
                )}
            </div>
        </AppLayout>
    );
}

/** Looks again while a file is being made. */
function Refresh() {
    usePoll(3000, { only: ['exports'] });

    return null;
}
