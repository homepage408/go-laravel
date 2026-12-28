import WaitingList, { type Waiting } from '../components/WaitingList';
import AppLayout from '../layouts/AppLayout';

export default function Approvals({ rows }: { rows: Waiting[] }) {
    return (
        <AppLayout title="Persetujuan">
            <WaitingList rows={rows} />
        </AppLayout>
    );
}
