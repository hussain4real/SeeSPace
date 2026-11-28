import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import {
    accessSync,
    constants,
    readFileSync,
    realpathSync,
    statSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { basename, dirname, isAbsolute } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = fileURLToPath(new URL('../../', import.meta.url));

export function fixtureDirectory(directory) {
    assert.ok(
        typeof directory === 'string' && isAbsolute(directory),
        'Supply an absolute disposable fixture directory.',
    );
    const resolved = realpathSync(directory);
    assert.equal(
        dirname(resolved),
        realpathSync(tmpdir()),
        'Fixture directory must be directly inside the system temporary directory.',
    );
    assert.ok(
        basename(resolved).startsWith('seespace-m3-browser-'),
        'Use a dedicated seespace-m3-browser-* directory.',
    );
    assert.ok(statSync(resolved).isDirectory());
    return resolved;
}

/** The local test operator explicitly chooses this trusted PHP binary or isolation wrapper. */
export function phpRunner(executable = process.env.SEESPACE_BROWSER_PHP) {
    assert.ok(
        typeof executable === 'string' &&
            isAbsolute(executable) &&
            !executable.includes('\0'),
        'Supply an absolute local PHP executable or isolation wrapper.',
    );
    const resolved = realpathSync(executable);
    assert.ok(
        statSync(resolved).isFile(),
        'PHP runner must be a regular executable file.',
    );
    accessSync(resolved, constants.X_OK);
    return resolved;
}

export function runFixture(
    script,
    args,
    directory,
    executable = process.env.SEESPACE_BROWSER_PHP,
) {
    assert.ok(
        [
            'mark-unavailable.php',
            'name-review-fixture.php',
            'ssr-responses.php',
        ].includes(script),
        'Only fixed fixture helpers may run.',
    );
    return execFileSync(
        phpRunner(executable),
        [`tests/Browser/${script}`, ...args],
        {
            cwd: root,
            env: {
                ...process.env,
                SEESPACE_BROWSER_DIRECTORY: fixtureDirectory(directory),
            },
            shell: false,
            timeout: 30000,
            maxBuffer: 5 * 1024 * 1024,
            stdio: ['ignore', 'pipe', 'pipe'],
        },
    );
}

export function markUnavailable(directory, reference, state) {
    const resolved = fixtureDirectory(directory);
    const fixtures = JSON.parse(
        readFileSync(`${resolved}/fixtures.json`, 'utf8'),
    );
    assert.ok(
        fixtures.matrix.some((fixture) => fixture.reference === reference) ||
            fixtures.year === reference,
        'Use only a known disposable fixture reference.',
    );
    assert.ok(
        ['withdrawn_at', 'suspended_at'].includes(state),
        'Unsupported fixture transition.',
    );
    runFixture('mark-unavailable.php', [reference, state], resolved);
}
