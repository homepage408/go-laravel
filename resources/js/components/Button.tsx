import type { ComponentProps } from 'react';

const variants = {
    primary: 'bg-carbon text-white hover:bg-carbon-deep',
    danger: 'bg-danger text-white hover:bg-danger-deep',
    outline: 'border border-control bg-white text-ink hover:border-muted hover:bg-canvas',
    quiet: 'text-muted hover:bg-line/50 hover:text-ink',
};

interface Props extends ComponentProps<'button'> {
    variant?: keyof typeof variants;
}

export default function Button({ variant = 'primary', type = 'button', className = '', ...props }: Props) {
    return (
        <button
            {...props}
            type={type}
            className={`inline-flex min-h-10 cursor-pointer items-center justify-center rounded px-4 text-sm font-semibold transition-colors duration-120 disabled:cursor-not-allowed disabled:opacity-55 pointer-coarse:min-h-11 ${variants[variant]} ${className}`}
        />
    );
}
