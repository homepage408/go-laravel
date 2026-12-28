const labels: Record<string, string> = {
    draft: 'Draf',
    submitted: 'Menunggu persetujuan',
    held: 'Tertahan',
    rejected: 'Ditolak',
    cancelled: 'Dibatalkan',
    approved: 'Disetujui',
    partial: 'Sebagian',
    ordered: 'Sudah dipesan',
    received: 'Diterima',
    closed: 'Ditutup',
    posted: 'Diposting',
    paid: 'Lunas',
    reversed: 'Dibalik',
    sent: 'Terkirim',
    accepted: 'Diterima pelanggan',
    declined: 'Ditolak pelanggan',
    confirmed: 'Dikonfirmasi',
    delivered: 'Terkirim penuh',
    shipped: 'Dalam perjalanan',
    open: 'Terbuka',
    closing: 'Sedang ditutup',
    locked: 'Dikunci',
    pending: 'Menunggu',
    active: 'Aktif',
    void: 'Batal',
    queued: 'Disiapkan',
    ready: 'Siap diunduh',
    failed: 'Gagal',
};

export const statusLabel = (status: string) => labels[status] ?? status;

/** Pink needs someone to act, grey is out of play, and the rest is on its way. */
export function statusTone(status: string): string {
    if (['submitted', 'held', 'rejected', 'pending', 'failed', 'closing'].includes(status))
        return 'bg-ply-pink text-ink';
    if (['cancelled', 'reversed', 'declined', 'void'].includes(status)) return 'text-muted line-through decoration-1';
    if (['draft', 'open', 'queued'].includes(status)) return 'border border-dashed border-control text-muted';

    return 'bg-carbon/8 text-carbon-deep';
}
