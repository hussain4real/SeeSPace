import assert from 'node:assert/strict';
import {
    chmodSync,
    mkdirSync,
    mkdtempSync,
    realpathSync,
    rmSync,
    writeFileSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import {
    fixtureDirectory,
    markUnavailable,
    phpRunner,
    runFixture,
} from './fixture-runner.mjs';

void test('trusted cloud and Herd-style paths with spaces execute fixed arguments without a shell', () => {
    const directory = mkdtempSync(
        join(tmpdir(), 'seespace-m3-browser-portability-'),
    );
    try {
        for (const path of [
            'workspace/bin/php-browser',
            'Users/test/Library/Application Support/Herd/bin/php86',
        ]) {
            const executable = join(directory, path);
            mkdirSync(join(executable, '..'), { recursive: true });
            writeFileSync(executable, '#!/bin/sh\nprintf "%s\\n" "$@"\n');
            chmodSync(executable, 0o700);
            const literal = 'literal; $(not-a-command) with spaces';
            const result = runFixture(
                'mark-unavailable.php',
                [literal, 'withdrawn_at'],
                directory,
                executable,
            ).toString();
            assert.equal(
                result,
                `tests/Browser/mark-unavailable.php\n${literal}\nwithdrawn_at\n`,
            );
            assert.equal(phpRunner(executable), realpathSync(executable));
        }
        assert.throws(() => phpRunner('php'));
        assert.throws(() => phpRunner(directory));
        const nonExecutable = join(directory, 'not-executable');
        writeFileSync(nonExecutable, 'not executable', { mode: 0o600 });
        assert.throws(() => phpRunner(nonExecutable));
        assert.throws(() => fixtureDirectory(tmpdir()));
        assert.throws(() => fixtureDirectory(join(directory, 'workspace')));
        assert.throws(() => runFixture('../../artisan', [], directory));
        writeFileSync(
            join(directory, 'fixtures.json'),
            JSON.stringify({ matrix: [{ reference: 'known-fixture' }] }),
        );
        assert.throws(() =>
            markUnavailable(directory, 'unknown', 'withdrawn_at'),
        );
        assert.throws(() =>
            markUnavailable(directory, 'known-fixture', 'delete'),
        );
    } finally {
        rmSync(directory, { recursive: true });
    }
});
