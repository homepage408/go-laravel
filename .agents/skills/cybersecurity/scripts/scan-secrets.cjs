#!/usr/bin/env node
/**
 * Finds likely secrets in a project without ever printing their values.
 *
 *   node scan-secrets.cjs [path]            scan current files
 *   node scan-secrets.cjs [path] --history  scan lines added in every commit
 *
 * No dependencies. In a git repository, ignored files are skipped.
 * .cjs so that it also runs in projects with "type": "module".
 * Exit codes: 0 scan finished (with or without findings), 2 scan failed.
 */
const fs = require('fs');
const path = require('path');
const readline = require('readline');
const { spawn, spawnSync } = require('child_process');

const MAX_BYTES = 2 * 1024 * 1024;
const MAX_LINE = 20000;
const SKIP_DIRS = new Set([
    '.git',
    'node_modules',
    'vendor',
    '.venv',
    'venv',
    'dist',
    'build',
    '.next',
    'target',
    '__pycache__',
]);
const SKIP_FILES =
    /(^|\/)(package-lock\.json|pnpm-lock\.yaml|yarn\.lock|composer\.lock|Cargo\.lock|poetry\.lock|go\.sum)$/;
const CONFIG_FILE =
    /(^|\/)(\.env[^/]*|[^/]*\.(env|ya?ml|properties|ini|conf|cfg|toml|sh)|(Dockerfile|Containerfile)[^/]*|\.npmrc|\.netrc)$/i;
const SENSITIVE_FILE =
    /(^|\/)(\.env(\.(?!example$|sample$|template$|dist$)[^/]*)?|id_(rsa|dsa|ecdsa|ed25519)|[^/]*\.(pem|key|p12|pfx|jks|keystore|sql|dump|sqlite3?|bak)|[^/]*service[-_]?account[^/]*\.json|credentials\.json|\.netrc)$/i;

const STRONG = [
    ['private-key', /-----BEGIN (?:[A-Z]+ )*PRIVATE KEY(?: BLOCK)?-----/g],
    ['aws-access-key', /\b(?:AKIA|ASIA)[0-9A-Z]{16}\b/g],
    ['anthropic-key', /\bsk-ant-[\w-]{20,}/g],
    ['openai-style-key', /\bsk-(?!ant-)(?:proj-|svcacct-)?[A-Za-z0-9_-]{32,}/g],
    ['github-token', /\b(?:gh[pousr]_[A-Za-z0-9]{36,}|github_pat_[A-Za-z0-9_]{50,})/g],
    ['gitlab-token', /\bglpat-[\w-]{20,}/g],
    ['google-api-key', /\bAIza[\w-]{35}/g],
    ['stripe-secret-key', /\b[sr]k_live_[A-Za-z0-9]{20,}/g],
    ['midtrans-server-key', /\bMid-server-[\w-]{16,}/g],
    ['xendit-secret-key', /\bxnd_production_[A-Za-z0-9]{20,}/g],
    ['slack-token', /\bxox[abeoprs]-[A-Za-z0-9-]{10,}/g],
    ['slack-webhook', /hooks\.slack\.com\/services\/T\w+\/B\w+\/\w+/g],
    ['telegram-bot-token', /\b\d{8,10}:AA[\w-]{33}(?![\w-])/g],
    ['sendgrid-key', /\bSG\.[\w-]{20,}\.[\w-]{40,}/g],
    ['npm-token', /\bnpm_[A-Za-z0-9]{36}\b/g],
];
const WORD =
    '(?:passw(?:or)?d|passphrase|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|server[_-]?key|signing[_-]?key|encryption[_-]?key|app[_-]?key)';
// Group 1 is the value in every heuristic rule.
const REVIEW = [
    ['credentials-in-url', /\b[a-z][a-z0-9+.-]*:\/\/[^\s:/@"'`]*:([^\s@/"'`]{3,})@/gi],
    ['jwt', /\b(eyJ[\w-]{10,}\.eyJ[\w-]{10,}\.[\w-]{10,})/g],
    [
        'quoted-secret',
        new RegExp(`${WORD}[\\w.-]{0,40}["'\`]?\\]?\\s*(?::=|=>|[:=])\\s*["'\`]([^"'\`\\s]{8,})["'\`]`, 'gi'),
    ],
];
const UNQUOTED = [
    'config-secret',
    new RegExp(
        `^\\s*(?:-\\s*)?(?:(?:export|ENV|ARG)\\s+)?[\\w.-]*${WORD}[\\w.-]{0,40}\\s*[:=]\\s*([^\\s"'\`#]{6,})`,
        'gi',
    ),
];
const PLACEHOLDER =
    /^(?:your|change|replace|example|placeholder|dummy|insert|todo|redacted|null|none|true|false|undefined)|^(?:password|secret|pass)$|^[<$%{[(]|^(.)\1+$|x{4,}|\*{3,}|\.\.\.|\$\{|process\.env|import\.meta|os\.environ|getenv|env\(/i;

function scanLine(line, file) {
    if (line.length > MAX_LINE) line = line.slice(0, MAX_LINE);
    const hits = [];
    for (const [rule, regex] of STRONG) {
        for (const match of line.matchAll(regex)) hits.push({ level: 'strong', rule, value: match[0] });
    }
    const heuristics = CONFIG_FILE.test(file) ? [...REVIEW, UNQUOTED] : REVIEW;
    for (const [rule, regex] of heuristics) {
        for (const match of line.matchAll(regex)) {
            const value = match[1];
            if (PLACEHOLDER.test(value)) continue;
            if (hits.some((hit) => hit.value.includes(value) || value.includes(hit.value))) continue;
            hits.push({ level: 'review', rule, value });
        }
    }
    return hits;
}

function git(cwd, args) {
    return spawnSync('git', ['-c', 'core.quotepath=false', ...args], {
        cwd,
        encoding: 'utf8',
        maxBuffer: 256 * 1024 * 1024,
    });
}

function walk(dir, base, out, skipped) {
    let entries;
    try {
        entries = fs.readdirSync(dir, { withFileTypes: true });
    } catch {
        skipped.push(`${path.relative(base, dir)} (unreadable)`);
        return out;
    }
    for (const entry of entries) {
        const full = path.join(dir, entry.name);
        if (entry.isDirectory()) {
            if (!SKIP_DIRS.has(entry.name)) walk(full, base, out, skipped);
        } else if (entry.isFile()) {
            out.push(path.relative(base, full).split(path.sep).join('/'));
        }
    }
    return out;
}

function printHits(findings) {
    findings.sort((a, b) => (a.level === b.level ? 0 : a.level === 'strong' ? -1 : 1));
    for (const f of findings) console.log(`[${f.level}] ${f.rule}  ${f.where}  <redacted, ${f.value.length} chars>`);
}

function scanFiles(cwd, only, inGit) {
    const skipped = [];
    let files;
    if (only) {
        files = [only];
    } else if (inGit) {
        const listed = git(cwd, ['ls-files', '-z', '-co', '--exclude-standard']);
        if (listed.status !== 0) throw new Error(listed.stderr || 'git ls-files failed');
        files = [...new Set(listed.stdout.split('\0').filter(Boolean))];
    } else {
        files = walk(cwd, cwd, [], skipped);
    }

    const findings = [];
    const sensitive = files.filter((file) => SENSITIVE_FILE.test(file));
    let scanned = 0;
    for (const file of files) {
        if (SKIP_FILES.test(file)) continue;
        let buffer;
        try {
            const stat = fs.lstatSync(path.join(cwd, file));
            if (!stat.isFile()) continue;
            if (stat.size > MAX_BYTES) {
                skipped.push(`${file} (larger than 2 MB)`);
                continue;
            }
            buffer = fs.readFileSync(path.join(cwd, file));
        } catch {
            skipped.push(`${file} (unreadable)`);
            continue;
        }
        if (buffer.includes(0)) continue; // binary
        scanned += 1;
        buffer
            .toString('utf8')
            .split(/\r?\n/)
            .forEach((line, i) => {
                for (const hit of scanLine(line, file)) findings.push({ ...hit, where: `${file}:${i + 1}` });
            });
    }

    printHits(findings);
    for (const file of sensitive)
        console.log(`[file] ${inGit ? 'sensitive file not ignored by git' : 'sensitive file'}  ${file}`);
    for (const item of skipped) console.log(`[skipped] ${item}`);
    console.log(
        `\nScanned ${scanned} files: ${findings.length} matches, ${sensitive.length} sensitive files, ${skipped.length} skipped.`,
    );
}

async function scanHistory(cwd, only) {
    const args = [
        '-c',
        'core.quotepath=false',
        'log',
        '--all',
        '-p',
        '-U0',
        '--no-color',
        '--no-ext-diff',
        '--no-textconv',
        '--no-renames',
        '--src-prefix=a/',
        '--dst-prefix=b/',
        '--format=%x01%h',
        '--',
        only || '.',
    ];
    const child = spawn('git', args, { cwd, stdio: ['ignore', 'pipe', 'pipe'] });
    let stderr = '';
    child.stderr.on('data', (chunk) => (stderr += chunk));
    const closed = new Promise((resolve, reject) => {
        child.on('error', reject);
        child.on('close', resolve);
    });

    const seen = new Map();
    const sensitive = new Set();
    let commit = '';
    let file = '';
    let commits = 0;
    let header = false;
    for await (const line of readline.createInterface({ input: child.stdout, crlfDelay: Infinity })) {
        if (line.startsWith('\x01')) {
            commit = line.slice(1);
            commits += 1;
        } else if (line.startsWith('diff --git ')) {
            header = true;
            file = '';
        } else if (header && line.startsWith('+++ ')) {
            file = line.startsWith('+++ b/') ? line.slice(6).replace(/\t$/, '') : '';
            if (file && SENSITIVE_FILE.test(file)) sensitive.add(file);
        } else if (line.startsWith('@@')) {
            header = false;
        } else if (!header && file && line.startsWith('+') && !SKIP_FILES.test(file)) {
            for (const hit of scanLine(line.slice(1), file)) {
                // Log runs newest to oldest, so the last write is the oldest commit seen.
                seen.set(`${hit.rule}\0${file}\0${hit.value}`, { ...hit, where: `${file} (first seen in ${commit})` });
            }
        }
    }
    const code = await closed;
    if (code !== 0) throw new Error(stderr.trim() || `git log exited with ${code}`);

    printHits([...seen.values()]);
    for (const item of sensitive) console.log(`[file] sensitive file in history  ${item}`);
    console.log(
        `\nScanned ${commits} commits: ${seen.size} distinct matches, ${sensitive.size} sensitive files. Merge-only changes are not covered.`,
    );
}

async function main() {
    const args = process.argv.slice(2);
    const unknown = args.filter((arg) => arg.startsWith('--') && arg !== '--history');
    const targets = args.filter((arg) => !arg.startsWith('--'));
    if (unknown.length || targets.length > 1) throw new Error('Usage: scan-secrets.cjs [path] [--history]');

    const target = path.resolve(targets[0] || '.');
    const isFile = fs.statSync(target).isFile();
    const cwd = isFile ? path.dirname(target) : target;
    const only = isFile ? path.basename(target) : null;
    const inGit = git(cwd, ['rev-parse', '--is-inside-work-tree']).stdout?.trim() === 'true';

    if (args.includes('--history')) {
        if (!inGit) throw new Error('--history needs a git repository');
        if (git(cwd, ['rev-parse', '--is-shallow-repository']).stdout.trim() === 'true') {
            console.log('[note] Shallow clone: older commits are missing from this scan.');
        }
        await scanHistory(cwd, only);
    } else {
        scanFiles(cwd, only, inGit);
    }
}

main().catch((error) => {
    console.error(`scan-secrets: ${error.message}`);
    process.exit(2);
});
