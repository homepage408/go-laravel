#!/usr/bin/env node
/**
 * PostToolUse guardrail for Edit/Write.
 * Reads the hook payload from stdin and, when the new text contains a risky
 * pattern, returns a warning to Claude through additionalContext.
 *
 * Never blocks (always exits 0) and never prints the matched secret.
 * .cjs so that it also runs in projects with "type": "module".
 */
const fs = require('fs');
const path = require('path');
const { spawnSync } = require('child_process');

const WORD =
    '(?:passw(?:or)?d|passphrase|secret|token|api[_-]?key|access[_-]?key|private[_-]?key|server[_-]?key|signing[_-]?key|encryption[_-]?key|app[_-]?key)';
const PLACEHOLDER =
    /^(?:your|change|replace|example|placeholder|dummy|insert|todo|redacted|null|none|true|false|undefined)|^(?:password|secret|pass)$|^[<$%{[(]|^(.)\1+$|x{4,}|\*{3,}|\.\.\.|\$\{|process\.env|import\.meta|os\.environ|getenv|env\(/i;
const CONFIG_FILE =
    /(^|[\\/])(\.env[^\\/]*|[^\\/]*\.(env|ya?ml|properties|ini|conf|cfg|toml|sh)|(Dockerfile|Containerfile)[^\\/]*|\.npmrc)$/i;
const DOC_FILE = /\.(md|mdx|txt|rst)$/i;

const KNOWN_SECRETS = [
    ['private key', /-----BEGIN (?:[A-Z]+ )*PRIVATE KEY(?: BLOCK)?-----/],
    [
        'provider API key',
        /\b(?:sk-[\w-]{20,}|(?:AKIA|ASIA)[0-9A-Z]{16}\b|gh[pousr]_[A-Za-z0-9]{36,}|github_pat_\w{50,}|glpat-[\w-]{20,}|AIza[\w-]{35}|[sr]k_live_[A-Za-z0-9]{20,}|Mid-server-[\w-]{16,}|xnd_production_[A-Za-z0-9]{20,}|xox[abeoprs]-[A-Za-z0-9-]{10,})/,
    ],
];
// Group 1 is the value, which is compared with common placeholders.
const LIKELY_SECRETS = [
    ['credentials in a URL', /\b[a-z][a-z0-9+.-]*:\/\/[^\s:/@"'`]*:([^\s@/"'`]{3,})@/gi],
    [
        'hardcoded secret',
        new RegExp(`${WORD}[\\w.-]{0,40}["'\`]?\\]?\\s*(?::=|=>|[:=])\\s*["'\`]([^"'\`\\s]{8,})["'\`]`, 'gi'),
    ],
];
const UNQUOTED_SECRET = [
    'secret in a config file',
    new RegExp(
        `^\\s*(?:-\\s*)?(?:(?:export|ENV|ARG)\\s+)?[\\w.-]*${WORD}[\\w.-]{0,40}\\s*[:=]\\s*([^\\s"'\`#]{6,})`,
        'gi',
    ),
];

const SQL = '(?:SELECT\\b[^;]{1,200}?\\bFROM|INSERT\\s+INTO|UPDATE\\s+[\\w."`]+\\s+SET|DELETE\\s+FROM)\\b';
const CODE_RISKS = [
    ['dynamic code execution (eval)', /(?<![\w.$])eval\s*\(/],
    ['possible XSS sink (raw HTML)', /\bdangerouslySetInnerHTML\b|\.(?:inner|outer)HTML\s*\+?=(?!=)|\bv-html\s*=/],
    // Tagged templates such as sql`...${id}` bind their values, so they are skipped.
    [
        'SQL built from a string',
        new RegExp(
            `(?<!\\bsql|\\bSql|Raw|\\bSQL)["'\`]\\s*${SQL}[^;]{0,200}?(?:\\$\\{|["'\`]\\s*(?:\\+|\\.)\\s*[$\\w])`,
            'i',
        ),
    ],
];

function isGitIgnored(filePath) {
    const result = spawnSync('git', ['check-ignore', '-q', '--', path.basename(filePath)], {
        cwd: path.dirname(filePath),
    });
    return result.status === 0;
}

function scan(text, filePath) {
    // A git-ignored .env is the right place for a secret.
    const checkSecrets = !(CONFIG_FILE.test(filePath) && isGitIgnored(filePath));
    const likely = CONFIG_FILE.test(filePath) ? [...LIKELY_SECRETS, UNQUOTED_SECRET] : LIKELY_SECRETS;
    const found = [];
    text.split(/\r?\n/).forEach((line, index) => {
        if (line.length > 20000) return;
        const labels = [];
        if (checkSecrets) {
            for (const [label, regex] of KNOWN_SECRETS) if (regex.test(line)) labels.push(label);
            if (!labels.length) {
                for (const [label, regex] of likely) {
                    if ([...line.matchAll(regex)].some((match) => !PLACEHOLDER.test(match[1]))) {
                        labels.push(label);
                        break;
                    }
                }
            }
        }
        if (!DOC_FILE.test(filePath)) {
            for (const [label, regex] of CODE_RISKS) if (regex.test(line)) labels.push(label);
        }
        for (const label of labels) found.push({ label, index });
    });
    return found;
}

function firstLine(filePath, text) {
    // An Edit payload holds only the replaced text, so find where it is in the file.
    try {
        const content = fs.readFileSync(filePath, 'utf8');
        const at = content.indexOf(text);
        return at < 0 ? null : content.slice(0, at).split('\n').length;
    } catch {
        return null;
    }
}

function main() {
    const { tool_input: input = {} } = JSON.parse(fs.readFileSync(0, 'utf8'));
    const filePath = input.file_path || '';
    const text = input.content ?? input.new_string;
    if (typeof text !== 'string' || !text) return;

    const found = scan(text, filePath);
    if (!found.length) return;

    const start = input.content !== undefined ? 1 : firstLine(filePath, text);
    const shown = found
        .slice(0, 10)
        .map(({ label, index }) => `- ${label} at ${filePath}${start ? `:${start + index}` : ''}`);
    if (found.length > shown.length) shown.push(`- and ${found.length - shown.length} more`);
    const additionalContext = [
        '[security-hook] The text just written matches risky patterns:',
        ...shown,
        'Check each one. Move real secrets to an environment variable or secret manager, and fix unsafe code. Ignore false positives. Do not repeat secret values in chat.',
    ].join('\n');
    console.log(JSON.stringify({ hookSpecificOutput: { hookEventName: 'PostToolUse', additionalContext } }));
}

try {
    main();
} catch (error) {
    // A broken guardrail must not interrupt the user's work.
    console.error(`[security-hook] skipped: ${error.message}`);
}
