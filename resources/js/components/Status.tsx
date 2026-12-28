import { statusLabel, statusTone } from '../lib/status';

export default function Status({ value }: { value: string }) {
    return (
        <span
            className={`inline-block rounded-[3px] px-2 py-0.5 text-sm font-medium whitespace-nowrap ${statusTone(value)}`}
        >
            {statusLabel(value)}
        </span>
    );
}
