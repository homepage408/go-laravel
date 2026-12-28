import { router } from '@inertiajs/react';
import { type FormEvent, useEffect, useRef, useState } from 'react';
import Button from '../../components/Button';
import { TextField } from '../../components/Field';
import AppLayout from '../../layouts/AppLayout';

interface Grant {
    role: string;
    branch_id: number | null;
}

interface Member {
    id: number;
    name: string;
    email: string;
    is_active: boolean;
    two_factor: boolean;
    grants: Grant[];
}

interface Role {
    slug: string;
    name: string;
    description: string;
}

interface Props {
    users: Member[];
    roles: Role[];
    branches: { id: number; name: string }[] | null;
    self: number;
}

export default function UsersIndex({ users, roles, branches, self }: Props) {
    const [editing, setEditing] = useState<Member | 'new'>();
    const [error, setError] = useState<string>();
    const places = branches ?? [];
    const describe = (grant: Grant) => {
        const role = roles.find((one) => one.slug === grant.role)?.name ?? grant.role;
        const branch = places.find((one) => one.id === grant.branch_id)?.name;

        return branch ? `${role} (${branch})` : role;
    };
    const setActive = (user: Member) =>
        router.put(
            `/users/${user.id}/status`,
            { active: !user.is_active },
            {
                preserveScroll: true,
                onStart: () => setError(undefined),
                onError: (errors) => setError(Object.values(errors)[0]),
            },
        );

    return (
        <AppLayout title="Pengguna" action={<Button onClick={() => setEditing('new')}>Tambah pengguna</Button>}>
            {error && (
                <p role="alert" className="mb-4 rounded bg-ply-pink px-4 py-3 font-medium">
                    {error}
                </p>
            )}
            <ul className="divide-y divide-line rounded border border-line bg-white">
                {users.map((user) => (
                    <li key={user.id} className="flex flex-wrap items-center gap-x-6 gap-y-2 px-4 py-3 sm:px-5">
                        <div className={`min-w-0 flex-1 basis-64 ${user.is_active ? '' : 'text-muted'}`}>
                            <p className="font-semibold">
                                {user.name}
                                {!user.is_active && <span className="ml-2 text-sm font-normal">(nonaktif)</span>}
                            </p>
                            <p className="text-sm break-all text-muted">{user.email}</p>
                        </div>
                        <div className="flex-1 basis-64">
                            <p>{user.grants.map(describe).join(', ')}</p>
                            <p className="text-sm text-muted">
                                Verifikasi dua langkah {user.two_factor ? 'aktif' : 'belum aktif'}
                            </p>
                        </div>
                        <div className="flex sm:w-56 sm:justify-end">
                            <Button
                                variant="quiet"
                                aria-label={`Ubah peran ${user.name}`}
                                onClick={() => setEditing(user)}
                            >
                                Ubah peran
                            </Button>
                            {user.id !== self && (
                                <Button variant="quiet" onClick={() => setActive(user)}>
                                    {user.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                                </Button>
                            )}
                        </div>
                    </li>
                ))}
            </ul>
            {editing && (
                <Editor
                    user={editing === 'new' ? null : editing}
                    roles={roles}
                    branches={places}
                    onClose={() => setEditing(undefined)}
                />
            )}
        </AppLayout>
    );
}

interface EditorProps {
    user: Member | null;
    roles: Role[];
    branches: { id: number; name: string }[];
    onClose: () => void;
}

function Editor({ user, roles, branches, onClose }: EditorProps) {
    const dialog = useRef<HTMLDialogElement>(null);
    const [grants, setGrants] = useState<Grant[]>(user?.grants ?? []);
    const [account, setAccount] = useState({ name: '', email: '', password: '' });
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [busy, setBusy] = useState(false);

    useEffect(() => dialog.current?.showModal(), []);

    const change = (next: Grant[]) => {
        setGrants(next);
        // A new combination needs a new check.
        setErrors({});
    };
    const toggle = (role: string) =>
        change(
            grants.some((grant) => grant.role === role)
                ? grants.filter((grant) => grant.role !== role)
                : [...grants, { role, branch_id: null }],
        );

    const save = (confirmed: boolean) => {
        const options = {
            preserveScroll: true,
            preserveState: true,
            onStart: () => setBusy(true),
            onFinish: () => setBusy(false),
            onSuccess: () => dialog.current?.close(),
            onError: setErrors,
        };
        const chosen = grants.map((grant) => ({ ...grant }));
        if (user) router.put(`/users/${user.id}`, { grants: chosen, confirmed }, options);
        else router.post('/users', { ...account, grants: chosen, confirmed }, options);
    };
    const submit = (event: FormEvent) => {
        event.preventDefault();
        save(false);
    };
    const input = (name: 'name' | 'email' | 'password') => ({
        value: account[name],
        error: errors[name],
        onChange: (event: { target: { value: string } }) => setAccount({ ...account, [name]: event.target.value }),
    });
    const title = user ? `Peran ${user.name}` : 'Tambah pengguna';
    const other = Object.entries(errors).filter(([name]) => !['name', 'email', 'password', 'conflicts'].includes(name));

    return (
        <dialog ref={dialog} aria-label={title} className="sheet" onClose={() => setTimeout(onClose, 320)}>
            <div aria-hidden="true" className="ply ply-yellow" />
            <div aria-hidden="true" className="ply ply-pink" />
            <div className="ply ply-top">
                <form onSubmit={submit} className="flex h-full flex-col">
                    <h2 className="heading border-b border-line px-6 py-5 text-xl sm:px-8">{title}</h2>
                    <div className="flex-1 space-y-5 overflow-y-auto px-6 py-6 sm:px-8">
                        {!user && (
                            <>
                                <TextField label="Email" type="email" autoComplete="off" required {...input('email')} />
                                <TextField
                                    label="Nama"
                                    autoComplete="off"
                                    hint="Kosongkan nama dan kata sandi jika orang ini sudah punya akun."
                                    {...input('name')}
                                />
                                <TextField
                                    label="Kata sandi awal"
                                    type="password"
                                    autoComplete="new-password"
                                    hint="Sedikitnya 12 karakter. Minta orangnya menggantinya setelah masuk."
                                    {...input('password')}
                                />
                            </>
                        )}
                        <fieldset>
                            <legend className="mb-2 text-sm font-medium">Peran</legend>
                            <ul className="divide-y divide-line border-y border-line">
                                {roles.map((role) => {
                                    const grant = grants.find((one) => one.role === role.slug);

                                    return (
                                        <li key={role.slug} className="py-2.5">
                                            <label className="flex cursor-pointer gap-3">
                                                <input
                                                    type="checkbox"
                                                    checked={grant !== undefined}
                                                    onChange={() => toggle(role.slug)}
                                                    className="mt-0.5 size-5 shrink-0 accent-carbon"
                                                />
                                                <span>
                                                    <span className="font-medium">{role.name}</span>
                                                    <span className="block text-sm text-muted">{role.description}</span>
                                                </span>
                                            </label>
                                            {grant && branches.length > 0 && (
                                                <select
                                                    aria-label={`Cabang untuk ${role.name}`}
                                                    value={grant.branch_id ?? ''}
                                                    onChange={(event) =>
                                                        change(
                                                            grants.map((one) =>
                                                                one === grant
                                                                    ? {
                                                                          ...one,
                                                                          branch_id: Number(event.target.value) || null,
                                                                      }
                                                                    : one,
                                                            ),
                                                        )
                                                    }
                                                    className="control mt-2 ml-8 w-auto"
                                                >
                                                    <option value="">Semua cabang</option>
                                                    {branches.map((branch) => (
                                                        <option key={branch.id} value={branch.id}>
                                                            {branch.name}
                                                        </option>
                                                    ))}
                                                </select>
                                            )}
                                        </li>
                                    );
                                })}
                            </ul>
                        </fieldset>
                        {other.map(([name, message]) => (
                            <p key={name} role="alert" className="text-sm text-danger">
                                {message}
                            </p>
                        ))}
                        {errors.conflicts && (
                            <div
                                role="alert"
                                ref={(box) => box?.scrollIntoView({ block: 'end' })}
                                className="rounded bg-ply-pink px-4 py-3"
                            >
                                <p className="font-medium">{errors.conflicts}</p>
                                <p className="mt-1 text-sm">
                                    Di tim kecil ini kadang tidak terhindarkan. Jika Anda lanjut, keputusan ini dicatat
                                    di jejak audit.
                                </p>
                            </div>
                        )}
                    </div>
                    <div className="flex flex-wrap gap-2 border-t border-line px-6 py-4 sm:px-8">
                        {errors.conflicts ? (
                            <Button variant="danger" disabled={busy} onClick={() => save(true)}>
                                Simpan walau berisiko
                            </Button>
                        ) : (
                            <Button type="submit" disabled={busy}>
                                {busy ? 'Menyimpan…' : 'Simpan'}
                            </Button>
                        )}
                        <Button variant="quiet" onClick={() => dialog.current?.close()}>
                            Batal
                        </Button>
                    </div>
                </form>
            </div>
        </dialog>
    );
}
