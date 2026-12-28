import { type KeyboardEvent, useId, useRef, useState } from 'react';
import { asText } from '../lib/format';
import type { Option } from '../types';

interface Props {
    id: string;
    options: Option[];
    value: unknown;
    onChange: (option: Option | null) => void;
    required?: boolean;
    invalid?: boolean;
    describedBy?: string;
    placeholder?: string;
}

const shown = 60;

/** A select that you can type in. It also finds a product by its scanned barcode. */
export default function Combobox({ id, options, value, onChange, required, invalid, describedBy, placeholder }: Props) {
    const listId = useId();
    const list = useRef<HTMLUListElement>(null);
    const input = useRef<HTMLInputElement>(null);
    const [typed, setTyped] = useState<string | null>(null);
    const [active, setActive] = useState(0);

    const selected = options.find((option) => String(option.value) === asText(value)) ?? null;
    const words = (typed ?? '').toLowerCase().split(/\s+/).filter(Boolean);
    const matches = options.filter(
        (option) =>
            words.every((word) => option.label.toLowerCase().includes(word)) ||
            (typed !== null && typed !== '' && option.barcode === typed.trim()),
    );
    const visible = matches.slice(0, shown);
    const open = typed !== null;

    const show = (text: string) => {
        setTyped(text);
        setActive(0);
        const box = input.current?.getBoundingClientRect();
        if (!box || !list.current) return;

        // The popover sits in the top layer, so no scrolling table can cut it off.
        const below = window.innerHeight - box.bottom > 260;
        Object.assign(list.current.style, {
            left: `${box.left}px`,
            width: `${Math.max(box.width, Math.min(320, window.innerWidth - box.left - 12))}px`,
            top: below ? `${box.bottom + 4}px` : 'auto',
            bottom: below ? 'auto' : `${window.innerHeight - box.top + 4}px`,
        });
        if (!list.current.matches(':popover-open')) list.current.showPopover();
    };

    const close = () => {
        setTyped(null);
        if (list.current?.matches(':popover-open')) list.current.hidePopover();
    };

    const choose = (option: Option | null) => {
        onChange(option);
        close();
    };

    const move = (step: number) => {
        const next = Math.min(Math.max(active + step, 0), visible.length - 1);
        setActive(next);
        list.current?.children[next]?.scrollIntoView({ block: 'nearest' });
    };

    const onKeyDown = (event: KeyboardEvent) => {
        if (event.key === 'ArrowDown' || event.key === 'ArrowUp') {
            event.preventDefault();
            if (!open) show('');
            else move(event.key === 'ArrowDown' ? 1 : -1);
        } else if (event.key === 'Enter' && open) {
            event.preventDefault();
            if (visible[active]) choose(visible[active]);
        } else if (event.key === 'Escape' && open) {
            event.preventDefault();
            event.stopPropagation();
            close();
        }
    };

    return (
        <div className="relative">
            <input
                ref={input}
                id={id}
                type="text"
                role="combobox"
                autoComplete="off"
                aria-expanded={open}
                aria-controls={listId}
                aria-autocomplete="list"
                aria-activedescendant={open && visible[active] ? `${listId}-${active}` : undefined}
                aria-invalid={invalid || undefined}
                aria-describedby={describedBy}
                required={required}
                placeholder={placeholder ?? 'Ketik untuk mencari'}
                value={typed ?? selected?.label ?? ''}
                onChange={(event) => {
                    show(event.target.value);
                    if (event.target.value === '' && selected) onChange(null);
                }}
                onClick={() => !open && show('')}
                onKeyDown={onKeyDown}
                onBlur={close}
                className="control truncate"
            />
            <ul
                ref={list}
                id={listId}
                popover="manual"
                role="listbox"
                className="fixed m-0 max-h-60 overflow-y-auto rounded border border-control bg-white py-1 text-ink shadow-lg shadow-ink/10"
            >
                {visible.map((option, index) => (
                    <li
                        key={option.value}
                        id={`${listId}-${index}`}
                        role="option"
                        aria-selected={option === selected}
                        // Keeps the input focused, so blur doesn't close the list before the click.
                        onMouseDown={(event) => event.preventDefault()}
                        onClick={() => choose(option)}
                        onMouseMove={() => setActive(index)}
                        className={`cursor-pointer px-3 py-2 text-sm ${index === active ? 'bg-carbon text-white' : ''}`}
                    >
                        {option.label}
                    </li>
                ))}
                {matches.length === 0 && <li className="px-3 py-2 text-sm text-muted">Tidak ada yang cocok.</li>}
                {matches.length > shown && (
                    <li className="px-3 py-2 text-sm text-muted">Ketik lebih banyak untuk mempersempit.</li>
                )}
            </ul>
        </div>
    );
}
