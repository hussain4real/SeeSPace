import assert from 'node:assert/strict';
import { fork } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';
import { fixtureDirectory, runFixture } from './fixture-runner.mjs';

void test(
    'generated SSR entry starts and actually renders initial public auth and account pages',
    { timeout: 45000 },
    async () => {
        const root = fileURLToPath(new URL('../../', import.meta.url));
        const directory = fixtureDirectory(
            process.env.SEESPACE_BROWSER_DIRECTORY,
        );
        const child = fork(`${root}/bootstrap/ssr/app.js`, [], {
            cwd: root,
            execArgv: [
                '--import',
                fileURLToPath(new URL('./ssr-loopback.mjs', import.meta.url)),
            ],
            stdio: ['ignore', 'pipe', 'pipe', 'ipc'],
        });
        let output = '';
        child.stdout.on('data', (chunk) => {
            output += chunk;
        });
        child.stderr.on('data', (chunk) => {
            output += chunk;
        });
        try {
            const port = await new Promise((resolve, reject) => {
                const timeout = setTimeout(
                    () => reject(new Error(`SSR startup timed out: ${output}`)),
                    10000,
                );
                child.once('message', (message) => {
                    clearTimeout(timeout);
                    resolve(message.ssrPort);
                });
                child.once('exit', (code) => {
                    clearTimeout(timeout);
                    reject(new Error(`SSR exited ${code}: ${output}`));
                });
            });
            const health = await fetch(`http://127.0.0.1:${port}/health`);
            assert.equal((await health.json()).status, 'OK');
            const pages = JSON.parse(
                runFixture(
                    'ssr-responses.php',
                    [String(port)],
                    directory,
                ).toString(),
            );
            assert.deepEqual(
                pages.map((page) => page.surface),
                [
                    'home',
                    'results',
                    'detail',
                    'unavailable',
                    'login',
                    'profile',
                    'teams',
                    'appearance',
                ],
            );
            const fixtures = JSON.parse(
                readFileSync(`${directory}/fixtures.json`, 'utf8'),
            );
            for (const page of pages) {
                assert.equal(
                    page.status,
                    page.surface === 'unavailable' ? 404 : 200,
                    page.surface,
                );
                assert.match(
                    page.body,
                    /<div(?=[^>]*id="app")(?=[^>]*data-server-rendered="true")[^>]*>/,
                    page.surface,
                );
                assert.match(page.body, /<(h1|h2)[ >]/, page.surface);
                if (page.surface === 'detail') {
                    assert.ok(page.body.includes(fixtures.matrix[0].title));
                    assert.match(
                        page.body,
                        /Listed by Fixture &lt;Courtyard&gt; &amp; Co/,
                    );
                }
                if (page.surface === 'unavailable') {
                    assert.match(
                        page.body,
                        /<h1[^>]*>Listing unavailable<\/h1>/,
                    );
                    assert.equal(
                        page.body.includes('Fixture &lt;Courtyard&gt;'),
                        false,
                    );
                    assert.equal(page.body.includes('rel="canonical"'), false);
                    assert.match(page.body, /name="robots" content="noindex"/);
                }
            }
            assert.doesNotMatch(output, /ReferenceError|TypeError|SSR Error/);
        } finally {
            child.kill('SIGTERM');
            if (child.exitCode === null && child.signalCode === null) {
                await new Promise((resolve) => child.once('exit', resolve));
            }
        }
    },
);
