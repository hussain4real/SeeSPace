import assert from 'node:assert/strict';
import { readFile, mkdir, writeFile } from 'node:fs/promises';
import { after, before, test } from 'node:test';
import {
    fixtureDirectory,
    markUnavailable,
    runFixture,
} from './fixture-runner.mjs';

// Uses existing Chromium/CDP and Node built-ins; no browser dependency is installed.
const origin = process.env.SEESPACE_BROWSER_URL ?? 'http://127.0.0.1:8098';
const cdp = process.env.SEESPACE_BROWSER_CDP ?? 'http://127.0.0.1:8099';
for (const url of [origin, cdp]) {
    assert.ok(
        ['127.0.0.1', 'localhost', '[::1]'].includes(new URL(url).hostname),
        'Browser regression targets must be loopback URLs.',
    );
}
const directory = fixtureDirectory(process.env.SEESPACE_BROWSER_DIRECTORY);
const fixtures = JSON.parse(
    await readFile(`${directory}/fixtures.json`, 'utf8'),
);
const evidence =
    process.env.SEESPACE_BROWSER_EVIDENCE ?? `${directory}/evidence`;
const pending = new Map();
const observations = [];
const exceptions = [];
let socket;
let sequence = 0;
function call(method, params = {}) {
    return new Promise((resolve, reject) => {
        const id = ++sequence;
        const timeout = setTimeout(() => {
            pending.delete(id);
            reject(new Error(`CDP timeout: ${method}`));
        }, 10000);
        pending.set(id, { resolve, reject, timeout });
        socket.send(JSON.stringify({ id, method, params }));
    });
}
async function evaluate(expression) {
    const result = await call('Runtime.evaluate', {
        expression,
        returnByValue: true,
        awaitPromise: true,
    });
    assert.equal(
        result.exceptionDetails,
        undefined,
        JSON.stringify(result.exceptionDetails),
    );
    return result.result.value;
}
async function waitFor(expression) {
    for (let attempt = 0; attempt < 100; attempt++) {
        if (await evaluate(expression)) return;
        await new Promise((resolve) => setTimeout(resolve, 50));
    }
    const page = await evaluate(
        '({ url: location.pathname + location.search, heading: document.querySelector("h1")?.textContent, navigation: performance.getEntriesByType("navigation")[0]?.type, invalidFields: [...document.querySelectorAll("form :invalid")].map(field => field.name) })',
    );
    throw new Error(
        `Browser condition not reached: ${expression}\n${JSON.stringify(page)}`,
    );
}
async function load(path) {
    await evaluate('window.__previousTestDocument = true');
    await call('Page.navigate', { url: origin + path });
    await waitFor(
        '!window.__previousTestDocument && document.readyState === "complete" && !!document.querySelector("h1")',
    );
}
async function setField(name, value) {
    await evaluate(
        `(() => { const field = document.querySelector('[name="${name}"]'); field.value = ${JSON.stringify(value)}; field.dispatchEvent(new Event(field.tagName === 'SELECT' ? 'change' : 'input', {bubbles:true})); })()`,
    );
}
async function formValues() {
    return evaluate(
        `Object.fromEntries(['purpose','category','city','area','currency','rental_period','min_price','max_price','bedrooms','bathrooms','sort'].map(name => [name,document.querySelector('[name="'+name+'"]')?.value ?? '']))`,
    );
}
async function head() {
    return evaluate(
        `({canonical:[...document.querySelectorAll('link[rel="canonical"]')].map(e=>e.href),description:[...document.querySelectorAll('meta[name="description"]')].map(e=>e.content),ogTitle:[...document.querySelectorAll('meta[property="og:title"]')].map(e=>e.content),ogDescription:[...document.querySelectorAll('meta[property="og:description"]')].map(e=>e.content),ogUrl:[...document.querySelectorAll('meta[property="og:url"]')].map(e=>e.content),robots:[...document.querySelectorAll('meta[name="robots"]')].map(e=>e.content)})`,
    );
}
async function assertHead(path, title, description) {
    await waitFor(
        `document.querySelector('h1') && [...document.querySelectorAll('meta[property="og:title"]')].some(e=>e.content===${JSON.stringify(title)})`,
    );
    const actual = await head();
    observations.push({ path, head: actual });
    assert.deepEqual(actual, {
        canonical: [origin + path],
        description: [description],
        ogTitle: [title],
        ogDescription: [description],
        ogUrl: [origin + path],
        robots: [],
    });
}
async function screenshot(name) {
    const result = await call('Page.captureScreenshot', { format: 'png' });
    await writeFile(
        `${evidence}/${name}.png`,
        Buffer.from(result.data, 'base64'),
    );
    assert.ok(
        await evaluate('document.documentElement.scrollWidth <= innerWidth'),
        'No horizontal overflow',
    );
}
before(async () => {
    await mkdir(evidence, { recursive: true });
    const pages = await (await fetch(`${cdp}/json`)).json();
    socket = new WebSocket(
        pages.find((page) => page.type === 'page').webSocketDebuggerUrl,
    );
    await new Promise((resolve) =>
        socket.addEventListener('open', resolve, { once: true }),
    );
    socket.addEventListener('message', (event) => {
        const message = JSON.parse(event.data);
        if (pending.has(message.id)) {
            const request = pending.get(message.id);
            pending.delete(message.id);
            clearTimeout(request.timeout);
            if (message.error) request.reject(message.error);
            else request.resolve(message.result);
        }
        if (message.method === 'Runtime.exceptionThrown')
            exceptions.push(message.params);
    });
    await call('Page.enable');
    await call('Page.bringToFront');
    await call('Emulation.setFocusEmulationEnabled', { enabled: true });
    await call('Runtime.enable');
});
after(async () => {
    await writeFile(
        `${evidence}/browser-regressions.json`,
        JSON.stringify({ observations, exceptions }, null, 2),
    );
    socket?.close();
    assert.deepEqual(exceptions, []);
});

void test('R1 retains all edited filters through rerenders, submission, pagination, refresh and return', async () => {
    await call('Emulation.setDeviceMetricsOverride', {
        width: 1440,
        height: 1100,
        deviceScaleFactor: 1,
        mobile: false,
    });
    await load('/listings');
    await evaluate('document.querySelector("details").open=true');
    for (const [name, value] of Object.entries({
        purpose: 'rent',
        category: 'house',
        city: 'Test City',
        area: 'Test Area',
        currency: 'NGN',
        rental_period: 'month',
        bedrooms: '2',
        bathrooms: '1',
        min_price: '100',
        max_price: '115',
        sort: 'price_asc',
    })) {
        await setField(name, value);
    }
    const expected = {
        purpose: 'rent',
        category: 'house',
        city: 'Test City',
        area: 'Test Area',
        currency: 'NGN',
        rental_period: 'month',
        min_price: '100',
        max_price: '115',
        bedrooms: '2',
        bathrooms: '1',
        sort: 'price_asc',
    };
    const beforeSubmit = await formValues();
    observations.push({ beforeSubmit });
    assert.deepEqual(beforeSubmit, expected);
    assert.equal(
        await evaluate('document.querySelector("form").checkValidity()'),
        true,
    );
    await evaluate('document.querySelector("form").requestSubmit()');
    await waitFor(
        'location.search.includes("sort=price_asc") && document.querySelectorAll(".space-card").length===12',
    );
    assert.deepEqual(await formValues(), expected);
    const first = await evaluate(
        '[...document.querySelectorAll(".space-card h2")].map(e=>e.textContent)',
    );
    assert.deepEqual(
        first,
        Array.from({ length: 12 }, (_, i) => `Browser House ${i + 1}`),
    );
    await screenshot('filtered-desktop');
    await evaluate(
        `document.querySelector('nav[aria-label="Results pages"] a[href*=cursor]').click()`,
    );
    await waitFor(
        'location.search.includes("cursor=") && document.querySelectorAll(".space-card").length===4',
    );
    assert.deepEqual(await formValues(), expected);
    assert.deepEqual(
        await evaluate(
            '[...document.querySelectorAll(".space-card h2")].map(e=>e.textContent)',
        ),
        [
            'Browser House 13',
            'Browser House 14',
            'Browser House 15',
            'Browser House 16',
        ],
    );
    const secondUrl = await evaluate('location.pathname+location.search');
    await load(secondUrl);
    assert.deepEqual(await formValues(), expected);
    await evaluate(
        `document.querySelector('nav[aria-label="Results pages"] a').click()`,
    );
    await waitFor('document.querySelectorAll(".space-card").length===12');
    assert.deepEqual(await formValues(), expected);
    assert.deepEqual(
        await evaluate(
            '[...document.querySelectorAll(".space-card h2")].map(e=>e.textContent)',
        ),
        first,
    );
    await evaluate(
        '[...document.querySelectorAll("a")].find(e=>e.textContent==="Clear filters").click()',
    );
    await waitFor(
        'location.search==="" && document.querySelector("[name=purpose]").value===""',
    );
    assert.equal((await formValues()).city, '');
});

void test('R2 keeps exactly one current metadata set across hard loads, missing recovery and history', async () => {
    const resultsTitle = 'Houses and land for rent or sale';
    const resultsDescription =
        'Find your next space. Browse houses and land by city and area.';
    const detail = `/listings/${fixtures.land}`;
    await load('/listings');
    await assertHead('/listings', resultsTitle, resultsDescription);
    await evaluate(`document.querySelector('a[href="${detail}"]').click()`);
    await waitFor('document.querySelector("h1")?.textContent==="Browser Land"');
    await assertHead(
        detail,
        'Browser Land',
        'land for sale in Test Area, Test City.',
    );
    await screenshot('detail-desktop');
    await load('/listings/unknown');
    await waitFor(
        'document.querySelector("meta[name=robots]")?.content==="noindex"',
    );
    assert.deepEqual((await head()).robots, ['noindex']);
    await evaluate('document.querySelector("a.primary-button").click()');
    await assertHead('/listings', resultsTitle, resultsDescription);
    await evaluate(`document.querySelector('a[href="${detail}"]').click()`);
    await assertHead(
        detail,
        'Browser Land',
        'land for sale in Test Area, Test City.',
    );
    await evaluate('history.back()');
    await assertHead('/listings', resultsTitle, resultsDescription);
    await evaluate('history.forward()');
    await assertHead(
        detail,
        'Browser Land',
        'land for sale in Test Area, Test City.',
    );
    await evaluate('history.back()');
    await assertHead('/listings', resultsTitle, resultsDescription);
    await call('Emulation.setDeviceMetricsOverride', {
        width: 360,
        height: 1000,
        deviceScaleFactor: 1,
        mobile: false,
    });
    await screenshot('results-mobile');
    await load(detail);
    await assertHead(
        detail,
        'Browser Land',
        'land for sale in Test Area, Test City.',
    );
    await screenshot('detail-mobile');
});

void test('Open Courtyard keeps search edits, link actions and area discovery accessible', async () => {
    await call('Emulation.setDeviceMetricsOverride', {
        width: 360,
        height: 900,
        deviceScaleFactor: 1,
        mobile: false,
    });
    await call('Emulation.setEmulatedMedia', {
        features: [{ name: 'prefers-reduced-motion', value: 'reduce' }],
    });
    await load('/listings');
    await setField('city', 'Unsubmitted city');
    await evaluate(
        'document.querySelector(".marketplace-grid").scrollIntoView()',
    );
    await waitFor('!!document.querySelector(".results-toolbar.is-condensed")');
    await evaluate(
        'document.querySelector("button[aria-controls=search-panel]").focus()',
    );
    await call('Input.dispatchKeyEvent', {
        type: 'keyDown',
        text: '\r',
        key: 'Enter',
        code: 'Enter',
        windowsVirtualKeyCode: 13,
    });
    await call('Input.dispatchKeyEvent', {
        type: 'keyUp',
        key: 'Enter',
        code: 'Enter',
        windowsVirtualKeyCode: 13,
    });
    await waitFor(
        'document.activeElement?.name === "purpose" && !document.querySelector(".results-toolbar.is-condensed")',
    );
    assert.equal((await formValues()).city, 'Unsubmitted city');
    assert.equal(
        await evaluate(
            'getComputedStyle(document.querySelector(".space-card")).transitionDuration',
        ),
        '0s',
    );
    await evaluate(
        'Object.defineProperty(navigator,"clipboard",{ configurable:true, value:{writeText:async()=>{throw new Error("Test denied clipboard")}}})',
    );
    for (let attempt = 0; attempt < 2; attempt++) {
        await evaluate(
            'document.querySelector("button[aria-label^=\\"Copy link\\"]").click()',
        );
        await waitFor('document.activeElement?.readOnly === true');
        assert.ok(
            (await evaluate('document.activeElement.value')).startsWith(
                origin + '/listings/',
            ),
        );
        await call('Input.dispatchKeyEvent', {
            type: 'keyDown',
            key: 'Escape',
            code: 'Escape',
            windowsVirtualKeyCode: 27,
        });
        await call('Input.dispatchKeyEvent', {
            type: 'keyUp',
            key: 'Escape',
            code: 'Escape',
            windowsVirtualKeyCode: 27,
        });
        await waitFor('!document.querySelector(".share-fallback")');
        assert.ok(
            (
                await evaluate(
                    'document.activeElement.getAttribute("aria-label")',
                )
            ).startsWith('Copy link to '),
        );
    }
    await evaluate(
        'Object.defineProperty(navigator,"clipboard",{ configurable:true,value:{writeText:async(value)=>{window.__copiedListingUrl=value}}})',
    );
    await evaluate(
        'document.querySelector("button[aria-label^=\\"Copy link\\"]").click()',
    );
    await waitFor('!!window.__copiedListingUrl');
    assert.ok(
        (await evaluate('window.__copiedListingUrl')).startsWith(
            origin + '/listings/',
        ),
    );
    await evaluate('document.querySelector(".area-card").click()');
    await waitFor('location.search.includes("area=Test")');
    assert.equal((await formValues()).area, 'Test Area');
    assert.equal((await formValues()).city, 'Test City');
    assert.equal(
        await evaluate('document.querySelectorAll(".public-media img").length'),
        0,
    );
    await screenshot('integrated-mobile');
    await call('Emulation.setEmulatedMedia', { features: [] });
});

void test('approved pricing displays NGN monthly yearly and sale totals without mixing comparisons', async () => {
    await load(
        '/listings?purpose=rent&currency=NGN&rental_period=month&sort=price_asc',
    );
    await waitFor('document.querySelectorAll(".space-card").length === 12');
    assert.ok(
        (
            await evaluate(
                '[...document.querySelectorAll(".public-card .public-price")].map(e=>e.textContent)',
            )
        ).every((text) => text.includes('NGN') && text.includes('per month')),
    );
    await load(
        '/listings?purpose=rent&currency=NGN&rental_period=year&sort=price_asc',
    );
    await waitFor('document.querySelectorAll(".space-card").length === 1');
    assert.match(
        await evaluate(
            'document.querySelector(".public-card .public-price").textContent',
        ),
        /NGN[\s\S]*per year/,
    );
    await load(`/listings/${fixtures.year}`);
    assert.ok(await evaluate('document.body.textContent.includes("Per year")'));
    await load(`/listings/${fixtures.land}`);
    assert.ok(
        await evaluate('document.body.textContent.includes("Sale total")'),
    );
    assert.equal(
        await evaluate(
            'document.body.textContent.includes("Per month") || document.body.textContent.includes("Per year")',
        ),
        false,
    );
});

void test('homepage stays at root and searches real results with safe history and metadata', async () => {
    const title = 'Find a space. Make it yours.';
    const description =
        'Houses to call home. Land to build on. Explore houses and land for rent or sale with SeeSpace.';
    for (const width of [1440, 360]) {
        await call('Emulation.setDeviceMetricsOverride', {
            width,
            height: 1000,
            deviceScaleFactor: 1,
            mobile: width === 360,
        });
        await call('Emulation.setEmulatedMedia', {
            features: [
                {
                    name: 'prefers-reduced-motion',
                    value: width === 360 ? 'reduce' : 'no-preference',
                },
            ],
        });
        await load('/');
        assert.equal(await evaluate('location.pathname'), '/');
        await waitFor(
            '!!document.querySelector("#home-heading") && document.querySelectorAll(".public-card").length === 3',
        );
        await assertHead('/', title, description);
        assert.equal(
            await evaluate(
                'document.querySelector(".hero-photo figcaption").textContent.includes("not a listed property")',
            ),
            true,
        );
        assert.equal(
            await evaluate(
                'document.querySelectorAll(".public-media img").length',
            ),
            0,
        );
        assert.equal(
            await evaluate(
                'document.querySelector(".wordmark").getAttribute("href")',
            ),
            '/',
        );
        await screenshot(`home-${width}`);
        await setField('city', 'Test City');
        await setField('area', 'Test Area');
        await setField('category', 'house');
        await evaluate(
            'document.querySelector(".home-search").requestSubmit()',
        );
        await waitFor(
            'location.pathname === "/listings" && !!document.querySelector("#search-panel")',
        );
        assert.equal((await formValues()).city, 'Test City');
        assert.equal((await formValues()).area, 'Test Area');
        assert.equal((await formValues()).category, 'house');
        assert.equal((await formValues()).purpose, 'rent');
        await waitFor(
            'document.querySelectorAll(".public-card").length === 12',
        );
        await evaluate('history.back()');
        await waitFor(
            'location.pathname === "/" && !!document.querySelector("#home-heading")',
        );
        assert.equal(
            await evaluate('document.querySelector("[name=city]").value'),
            'Test City',
        );
        await assertHead('/', title, description);
        await evaluate(
            'document.querySelector(".marketplace-nav a[href*=sale]").click()',
        );
        await waitFor(
            'location.pathname === "/listings" && document.querySelector("[name=purpose]")?.value === "sale"',
        );
        await evaluate('document.querySelector(".wordmark").click()');
        await waitFor(
            'location.pathname === "/" && !!document.querySelector("#home-heading")',
        );
        await assertHead('/', title, description);
        await load('/listings/unknown');
        await waitFor('!!document.querySelector("meta[name=robots]")');
        await evaluate('document.querySelector(".wordmark").click()');
        await waitFor('!!document.querySelector("#home-heading")');
        await assertHead('/', title, description);
    }
    await call('Emulation.setEmulatedMedia', { features: [] });
});

void test('all four persisted category and purpose journeys retain their own details on desktop tablet and mobile', async () => {
    for (const width of [1440, 768, 360]) {
        await call('Emulation.setDeviceMetricsOverride', {
            width,
            height: 1000,
            deviceScaleFactor: 1,
            mobile: width === 360,
        });
        for (const fixture of fixtures.matrix) {
            await load('/listings');
            await evaluate('document.querySelector("details").open=true');
            const filters = {
                purpose: fixture.purpose,
                category: fixture.category,
                city: fixture.city,
                area: fixture.area,
                currency: 'NGN',
                rental_period: fixture.period ?? '',
                min_price: fixture.amount,
                max_price: fixture.amount,
                sort: 'price_asc',
            };
            for (const [name, value] of Object.entries(filters)) {
                if (name !== 'rental_period' || fixture.period !== null) {
                    await setField(name, value);
                }
            }
            await evaluate('document.querySelector("form").requestSubmit()');
            await waitFor(
                `document.querySelectorAll('.public-card').length===1 && document.querySelector('.public-card h2')?.textContent===${JSON.stringify(fixture.title)}`,
            );
            const searchPath = await evaluate(
                'location.pathname+location.search',
            );
            const card = await evaluate(
                `document.querySelector('.public-card').textContent.replace(/\\s+/g,' ').trim()`,
            );
            for (const text of [
                fixture.title,
                fixture.city,
                fixture.area,
                `NGN ${fixture.amount}`,
                `${fixture.size} square metres`,
            ])
                assert.ok(
                    card.includes(text),
                    `${fixture.title}: missing ${text}`,
                );
            assert.ok(
                card.includes(
                    fixture.purpose === 'sale'
                        ? ' total'
                        : `per ${fixture.period}`,
                ),
            );
            if (fixture.category === 'land')
                assert.doesNotMatch(card, /beds|baths/);
            else {
                assert.ok(card.includes(`${fixture.bedrooms} beds`));
                assert.ok(card.includes(`${fixture.bathrooms} baths`));
            }
            await evaluate(
                'document.querySelector(".public-card").scrollIntoView({block:"center"})',
            );
            if (fixture.cover) {
                await waitFor(
                    'document.querySelector(".public-media img")?.naturalWidth > 0',
                );
                assert.deepEqual(
                    await evaluate(
                        '(() => { const image = document.querySelector(".public-media img"); return [image.getAttribute("src"), image.alt]; })()',
                    ),
                    [fixture.cover, ''],
                );
            } else {
                assert.ok(card.includes('Photos not available'));
                assert.equal(
                    await evaluate(
                        'document.querySelectorAll(".public-media img").length',
                    ),
                    0,
                );
            }
            await screenshot(
                `matrix-${fixture.category}-${fixture.purpose}-${width}-results`,
            );
            await evaluate(
                `document.querySelector('.public-card h2 a').click()`,
            );
            await waitFor(
                `document.querySelector('h1')?.textContent===${JSON.stringify(fixture.title)}`,
            );
            const detail = `/listings/${fixture.reference}`;
            await assertHead(
                detail,
                fixture.title,
                `${fixture.category} for ${fixture.purpose} in ${fixture.area}, ${fixture.city}.`,
            );
            const details = await evaluate(
                `({location:document.querySelector('.detail-location').textContent.trim(),description:document.querySelector('.detail-description p').textContent,price:document.querySelector('.detail-summary .public-price').textContent.trim(),facts:Object.fromEntries([...document.querySelectorAll('.detail-summary dt')].map(e=>[e.textContent.trim(),e.nextElementSibling.textContent.trim().replace(/\\s+/g,' ')])),text:document.querySelector('.detail-summary').textContent})`,
            );
            assert.equal(details.location, `${fixture.area}, ${fixture.city}`);
            assert.equal(details.description, fixture.description);
            assert.equal(details.price, `NGN ${fixture.amount}`);
            assert.equal(details.facts.Size, `${fixture.size} square metres`);
            assert.equal(
                details.facts.Property,
                fixture.category === 'house' ? 'House' : 'Land',
            );
            if (fixture.category === 'land') {
                assert.equal(details.facts.Bedrooms, undefined);
                assert.equal(details.facts.Bathrooms, undefined);
            } else {
                assert.equal(details.facts.Bedrooms, String(fixture.bedrooms));
                assert.equal(
                    details.facts.Bathrooms,
                    String(fixture.bathrooms),
                );
            }
            assert.ok(
                details.text.includes(
                    fixture.purpose === 'sale'
                        ? 'Sale total'
                        : `Per ${fixture.period}`,
                ),
            );
            if (fixture.purpose === 'sale')
                assert.doesNotMatch(details.text, /Per month|Per year/);
            if (fixture.cover) {
                await waitFor(
                    'document.querySelector(".detail-media img")?.naturalWidth > 0',
                );
                assert.deepEqual(
                    await evaluate(
                        '(() => { const image = document.querySelector(".detail-media img"); return [image.getAttribute("src"), image.alt]; })()',
                    ),
                    [fixture.cover, fixture.cover_alt],
                );
            } else {
                assert.equal(
                    await evaluate(
                        'document.querySelectorAll(".detail-media img").length',
                    ),
                    0,
                );
                assert.ok(
                    await evaluate(
                        'document.querySelector(".detail-media").textContent.includes("Photos not available")',
                    ),
                );
            }
            await screenshot(
                `matrix-${fixture.category}-${fixture.purpose}-${width}-detail`,
            );
            await load(detail);
            await assertHead(
                detail,
                fixture.title,
                `${fixture.category} for ${fixture.purpose} in ${fixture.area}, ${fixture.city}.`,
            );
            await evaluate('history.back()');
            await waitFor(
                `location.pathname+location.search===${JSON.stringify(searchPath)} && !!document.querySelector('form')`,
            );
            const restored = await formValues();
            for (const [name, value] of Object.entries(filters))
                assert.equal(restored[name], value);
            await load(searchPath);
            await waitFor(
                'document.querySelectorAll(".public-card").length===1',
            );
            await setField('city', 'No matching disposable city');
            await evaluate('document.querySelector("form").requestSubmit()');
            await waitFor(
                'document.querySelectorAll(".public-card").length===0 && location.search.includes("No")',
            );
            assert.ok(
                await evaluate(
                    '!!document.querySelector(".marketplace-empty")',
                ),
            );
            await evaluate(
                '[...document.querySelectorAll("a")].find(e=>e.textContent==="Clear filters").click()',
            );
            await waitFor(
                'location.search==="" && document.querySelectorAll(".public-card").length===12',
            );
            observations.push({
                journey: `${fixture.category}-${fixture.purpose}`,
                width,
                card,
                details,
                restored,
                emptyAndReset: true,
            });
        }
    }
});

void test('explicit searches announce once and focus results without hijacking edits or history', async () => {
    await call('Emulation.setDeviceMetricsOverride', {
        width: 360,
        height: 1000,
        deviceScaleFactor: 1,
        mobile: true,
    });
    await call('Emulation.setEmulatedMedia', {
        features: [{ name: 'prefers-reduced-motion', value: 'reduce' }],
    });
    await load('/');
    assert.equal(
        await evaluate(
            'document.querySelectorAll("#search-status[role=status][aria-live=polite]").length',
        ),
        1,
    );
    assert.equal(
        await evaluate('document.querySelector("#search-status").textContent'),
        '',
    );
    await evaluate(`window.__searchAnnouncements=[]; window.__resultsFocusCount=0;
        new MutationObserver(()=>{const text=document.querySelector('#search-status')?.textContent;if(text)window.__searchAnnouncements.push(text)}).observe(document.querySelector('#search-status'),{childList:true,subtree:true,characterData:true});
        document.addEventListener('focusin',e=>{if(e.target.id==='results-heading')window.__resultsFocusCount++});`);
    await setField('city', 'Test City');
    await setField('category', 'house');
    await evaluate('document.querySelector(".home-search").requestSubmit()');
    await waitFor(
        'document.activeElement.id === "results-heading" && document.querySelector("#search-status").textContent === "12 spaces on this page."',
    );
    assert.deepEqual(await evaluate('window.__searchAnnouncements'), [
        '12 spaces on this page.',
    ]);
    assert.equal(
        await evaluate('getComputedStyle(document.activeElement).outlineStyle'),
        'solid',
    );
    await call('Input.dispatchKeyEvent', {
        type: 'keyDown',
        key: 'Tab',
        code: 'Tab',
        windowsVirtualKeyCode: 9,
    });
    await call('Input.dispatchKeyEvent', {
        type: 'keyUp',
        key: 'Tab',
        code: 'Tab',
        windowsVirtualKeyCode: 9,
    });
    assert.notEqual(await evaluate('document.activeElement.tagName'), 'BODY');
    await evaluate(
        '[...document.querySelectorAll(".marketplace-pagination a")].find(e=>e.textContent==="Next").focus()',
    );
    await call('Input.dispatchKeyEvent', {
        type: 'keyDown',
        key: 'Enter',
        code: 'Enter',
        windowsVirtualKeyCode: 13,
    });
    await call('Input.dispatchKeyEvent', {
        type: 'keyUp',
        key: 'Enter',
        code: 'Enter',
        windowsVirtualKeyCode: 13,
    });
    await waitFor(
        'document.activeElement.id === "results-heading" && document.querySelector("#search-status").textContent === "5 spaces on this page."',
    );
    assert.deepEqual(await evaluate('window.__searchAnnouncements'), [
        '12 spaces on this page.',
        '5 spaces on this page.',
    ]);
    const focusCount = await evaluate('window.__resultsFocusCount');
    await evaluate('history.back()');
    await waitFor(
        '!location.search.includes("cursor") && document.querySelectorAll(".public-card").length===12',
    );
    assert.equal(await evaluate('window.__resultsFocusCount'), focusCount);
    assert.equal(
        await evaluate('document.querySelector("#search-status").textContent'),
        '',
    );
    assert.equal((await formValues()).city, 'Test City');
    await evaluate('history.forward()');
    await waitFor(
        'location.search.includes("cursor") && document.querySelectorAll(".public-card").length===5',
    );
    assert.equal(await evaluate('window.__resultsFocusCount'), focusCount);
    assert.equal(
        await evaluate('document.querySelector("#search-status").textContent'),
        '',
    );

    await call('Network.enable');
    await call('Network.emulateNetworkConditions', {
        offline: false,
        latency: 350,
        downloadThroughput: -1,
        uploadThroughput: -1,
    });
    try {
        await evaluate('document.querySelector("form").requestSubmit()');
        await waitFor(
            'document.querySelector(".search-actions button").disabled',
        );
        await evaluate('document.querySelector("[name=city]").focus()');
        await setField('city', 'Typing while waiting');
        await waitFor(
            '!document.querySelector(".search-actions button").disabled && document.querySelector("#search-status").textContent==="12 spaces on this page."',
        );
        assert.equal(
            await evaluate('document.activeElement.getAttribute("name")'),
            'city',
        );
        assert.equal((await formValues()).city, 'Typing while waiting');
        assert.equal(await evaluate('window.__resultsFocusCount'), focusCount);
    } finally {
        await call('Network.emulateNetworkConditions', {
            offline: false,
            latency: 0,
            downloadThroughput: -1,
            uploadThroughput: -1,
        });
    }
    await setField('city', 'PRIVATE-SEARCH-QUERY');
    const beforeEmpty = await evaluate('window.__searchAnnouncements.length');
    await evaluate('document.querySelector("form").requestSubmit()');
    await waitFor(
        'document.activeElement.id==="results-heading" && document.querySelector("#search-status").textContent==="No spaces found. Try different filters."',
    );
    assert.equal(
        await evaluate('window.__searchAnnouncements.length'),
        beforeEmpty + 1,
    );
    assert.equal(
        await evaluate(
            'document.querySelector("#search-status").textContent.includes("PRIVATE")',
        ),
        false,
    );
    await screenshot('search-empty-keyboard-focus');
    await evaluate('document.querySelector("form").requestSubmit()');
    await waitFor(`window.__searchAnnouncements.length===${beforeEmpty + 2}`);
    assert.equal(
        await evaluate('document.querySelectorAll("[role=status]").length'),
        1,
    );
    await evaluate(
        '[...document.querySelectorAll("a")].find(e=>e.textContent==="Clear filters").click()',
    );
    await waitFor(
        'location.search==="" && document.activeElement.id==="results-heading" && document.querySelector("#search-status").textContent==="12 spaces on this page."',
    );
    observations.push({
        searchFeedback: await evaluate('window.__searchAnnouncements'),
        focusCount: await evaluate('window.__resultsFocusCount'),
        typingPreserved: true,
        historyQuiet: true,
    });
    await load('/');
    await call('Emulation.setTouchEmulationEnabled', {
        enabled: true,
        maxTouchPoints: 1,
    });
    const tap = await evaluate(
        `(() => { const button=document.querySelector('.home-search button');button.scrollIntoView({block:'center'});const r=button.getBoundingClientRect();return {x:r.x+r.width/2,y:r.y+r.height/2}; })()`,
    );
    await call('Input.dispatchTouchEvent', {
        type: 'touchStart',
        touchPoints: [{ ...tap, id: 0 }],
    });
    await call('Input.dispatchTouchEvent', {
        type: 'touchEnd',
        touchPoints: [],
    });
    await waitFor(
        'document.activeElement.id==="results-heading" && document.querySelector("#search-status").textContent==="12 spaces on this page."',
    );
    await call('Emulation.setTouchEmulationEnabled', { enabled: false });
    await evaluate(
        `window.__replacementAnnouncements=[];new MutationObserver(()=>{const text=document.querySelector('#search-status').textContent;if(text)window.__replacementAnnouncements.push(text)}).observe(document.querySelector('#search-status'),{childList:true,subtree:true,characterData:true});`,
    );
    await call('Network.emulateNetworkConditions', {
        offline: false,
        latency: 350,
        downloadThroughput: -1,
        uploadThroughput: -1,
    });
    try {
        await setField('city', 'Cancelled empty search');
        await evaluate('document.querySelector("form").requestSubmit()');
        await waitFor(
            'document.querySelector(".search-actions button").disabled',
        );
        await evaluate(
            '[...document.querySelectorAll("a")].find(e=>e.textContent==="Clear filters").click()',
        );
        await waitFor(
            'location.search==="" && document.activeElement.id==="results-heading" && document.querySelector("#search-status").textContent==="12 spaces on this page."',
        );
        assert.deepEqual(await evaluate('window.__replacementAnnouncements'), [
            '12 spaces on this page.',
        ]);
        assert.equal((await formValues()).city, '');
    } finally {
        await call('Network.emulateNetworkConditions', {
            offline: false,
            latency: 0,
            downloadThroughput: -1,
            uploadThroughput: -1,
        });
    }
    observations.push({ touchSearch: true, cancelledSearchSilent: true });
    await call('Emulation.setEmulatedMedia', { features: [] });
});

void test('approved publisher names are escaped on home results and details with no account fallback', async () => {
    for (const width of [1440, 360]) {
        await call('Emulation.setDeviceMetricsOverride', {
            width,
            height: 1000,
            deviceScaleFactor: 1,
            mobile: false,
        });
        for (const path of ['/', '/listings', `/listings/${fixtures.land}`]) {
            await load(path);
            await waitFor('!!document.querySelector(".public-publisher")');
            assert.ok(
                await evaluate(
                    'document.querySelector(".public-publisher").textContent.includes("Fixture <Courtyard> & Co")',
                ),
            );
            assert.equal(
                await evaluate('document.querySelectorAll("courtyard").length'),
                0,
            );
            assert.equal(
                await evaluate(
                    '/PRIVATE-BROWSER-ACCOUNT|private-browser@example.test|PRIVATE-SUBMITTED-NAME/.test(document.documentElement.outerHTML)',
                ),
                false,
            );
            await screenshot(
                `identity-${path === '/' ? 'home' : path === '/listings' ? 'results' : 'detail'}-${width}`,
            );
        }
        await load(`/listings/${fixtures.year}`);
        assert.equal(
            await evaluate(
                'document.querySelectorAll(".public-publisher").length',
            ),
            0,
        );
        assert.equal(
            await evaluate(
                'document.documentElement.outerHTML.includes("PRIVATE-SUBMITTED-NAME")',
            ),
            false,
        );
    }
    observations.push({
        approvedNameEscaped: true,
        unapprovedNameAbsent: true,
        identityWidths: [1440, 360],
    });
});

void test('unavailable navigation refresh and detail history revalidate without former content or metadata', async () => {
    const resultsTitle = 'Houses and land for rent or sale';
    const resultsDescription =
        'Find your next space. Browse houses and land by city and area.';

    for (const [index, state, width] of [
        [0, 'withdrawn_at', 1440],
        [1, 'suspended_at', 360],
    ]) {
        const fixture = fixtures.matrix[index];
        const path = `/listings/${fixture.reference}`;
        await call('Emulation.setDeviceMetricsOverride', {
            width,
            height: 1000,
            deviceScaleFactor: 1,
            mobile: false,
        });
        await load(path);
        await waitFor(
            `document.querySelector('h1')?.textContent === ${JSON.stringify(fixture.title)}`,
        );
        await evaluate('document.querySelector(".detail-heading a").click()');
        await assertHead('/listings', resultsTitle, resultsDescription);
        markUnavailable(directory, fixture.reference, state);
        await evaluate(
            'window.__detailHistoryOldDocument = true; history.back()',
        );
        await waitFor(
            '!window.__detailHistoryOldDocument && document.querySelector("h1")?.textContent === "Listing unavailable"',
        );
        const neutralHead = {
            canonical: [],
            description: [],
            ogTitle: [],
            ogDescription: [],
            ogUrl: [],
            robots: ['noindex'],
        };
        for (const visit of ['history', 'refresh', 'direct']) {
            if (visit === 'refresh') {
                await evaluate(
                    'window.__detailHistoryOldDocument = true; location.reload()',
                );
                await waitFor(
                    '!window.__detailHistoryOldDocument && document.querySelector("h1")?.textContent === "Listing unavailable"',
                );
            } else if (visit === 'direct') {
                await load(path);
            }
            await waitFor(
                'document.querySelector("meta[name=robots]")?.content === "noindex"',
            );
            assert.deepEqual(await head(), neutralHead);
            const rendered = await evaluate(
                'document.querySelector("main").innerText',
            );
            for (const former of [
                fixture.title,
                fixture.description,
                fixture.amount,
                'Fixture <Courtyard> & Co',
                'PRIVATE-',
                'NGN',
            ]) {
                assert.equal(
                    rendered.includes(former),
                    false,
                    `No ${former} after ${visit}`,
                );
            }
            observations.push({
                unavailable: state,
                visit,
                head: await head(),
            });
        }
        await screenshot(`unavailable-${state}-${width}`);
        await evaluate('document.querySelector("a.primary-button").click()');
        await assertHead('/listings', resultsTitle, resultsDescription);
        assert.equal(
            await evaluate(`!!document.querySelector('a[href="${path}"]')`),
            false,
        );
        const sibling = fixtures.matrix[index + 2];
        await load(`/listings/${sibling.reference}`);
        await waitFor(
            `document.querySelector('h1')?.textContent === ${JSON.stringify(sibling.title)}`,
        );
        assert.ok((await head()).canonical[0].endsWith(sibling.reference));
    }
});

void test('a stale result link navigates to the neutral unavailable page and clears its head', async () => {
    const fixture = fixtures.matrix[2];
    const query = new URLSearchParams({
        purpose: 'sale',
        category: 'house',
        city: fixture.city,
    });
    await load(`/listings?${query}`);
    await waitFor(
        `!!document.querySelector('a[href="/listings/${fixture.reference}"]')`,
    );
    markUnavailable(directory, fixture.reference, 'withdrawn_at');
    await evaluate(
        `document.querySelector('a[href="/listings/${fixture.reference}"]').click()`,
    );
    await waitFor(
        'document.querySelector("h1")?.textContent === "Listing unavailable" && location.pathname === "/listings/unavailable"',
    );
    assert.deepEqual(await head(), {
        canonical: [],
        description: [],
        ogTitle: [],
        ogDescription: [],
        ogUrl: [],
        robots: ['noindex'],
    });
    for (const value of [
        fixture.title,
        fixture.description,
        fixture.amount,
        'Fixture <Courtyard> & Co',
    ]) {
        assert.equal(
            await evaluate(
                `document.querySelector('main').innerText.includes(${JSON.stringify(value)})`,
            ),
            false,
        );
    }
    observations.push({
        staleResultLink: true,
        neutralUnavailableUrl: '/listings/unavailable',
        head: await head(),
    });
});

void test('cross-document Back prefers a fresh unavailable response over an old detail snapshot', async () => {
    const path = `/listings/${fixtures.year}`;
    await load(path);
    await waitFor(
        'document.querySelector("h1")?.textContent === "Browser Yearly House"',
    );
    await load('/login');
    markUnavailable(directory, fixtures.year, 'suspended_at');

    await evaluate('history.back()');

    await waitFor(
        `location.pathname.startsWith('/listings/') && document.querySelector('h1')?.textContent === 'Listing unavailable'`,
    );
    assert.equal(
        await evaluate('performance.getEntriesByType("navigation")[0].type'),
        'back_forward',
    );
    assert.equal(
        await evaluate(
            'document.body.innerText.includes("Browser Yearly House")',
        ),
        false,
    );
    assert.deepEqual((await head()).robots, ['noindex']);
});

void test('Back refreshes discovery inventory without discarding the URL filters or unsubmitted edits', async () => {
    const fixture = fixtures.matrix[3];
    const query = new URLSearchParams({
        purpose: fixture.purpose,
        category: fixture.category,
        city: fixture.city,
    });
    const results = `/listings?${query}`;
    const link = `a[href="/listings/${fixture.reference}"]`;
    await load(results);
    await waitFor(`!!document.querySelector(${JSON.stringify(link)})`);
    await setField('city', 'Unsubmitted city draft');
    await evaluate(`document.querySelector(${JSON.stringify(link)}).click()`);
    await waitFor(
        `document.querySelector('h1')?.textContent === ${JSON.stringify(fixture.title)}`,
    );
    markUnavailable(directory, fixture.reference, 'withdrawn_at');

    await call('Network.enable');
    await call('Network.emulateNetworkConditions', {
        offline: true,
        latency: 0,
        downloadThroughput: 0,
        uploadThroughput: 0,
    });
    try {
        await evaluate('history.back()');
        await waitFor(
            'document.querySelector("[role=status]")?.textContent.includes("Couldn’t refresh listings.") || document.body.innerText.includes("Couldn’t refresh listings.")',
        );
        assert.equal(
            await evaluate(`!!document.querySelector(${JSON.stringify(link)})`),
            false,
        );
    } finally {
        await call('Network.emulateNetworkConditions', {
            offline: false,
            latency: 0,
            downloadThroughput: -1,
            uploadThroughput: -1,
        });
    }
    await evaluate(
        '[...document.querySelectorAll("button")].find(button => button.textContent.trim() === "Try again").click()',
    );

    await waitFor(
        `location.pathname === '/listings' && new URLSearchParams(location.search).toString() === ${JSON.stringify(query.toString())} && document.body.innerText.includes('No spaces found') && !document.querySelector(${JSON.stringify(link)})`,
    );
    assert.equal((await formValues()).city, 'Unsubmitted city draft');
    assert.equal((await fetch(origin + fixture.cover)).status, 404);
});

void test('stale name reviews recover inline and Back rechecks revoked reviewer access', async () => {
    const fixture = fixtures.name_review;
    const path = `/publisher/${fixture.publisher}/display-name/review`;
    await load('/login');
    await setField('email', fixture.email);
    await setField('password', 'password');
    await evaluate(
        'document.querySelector("[data-test=login-button]").click()',
    );
    await waitFor('location.pathname !== "/login"');
    await load(path);
    await waitFor(
        `document.body.innerText.includes(${JSON.stringify(fixture.original)})`,
    );
    runFixture('name-review-fixture.php', ['supersede'], directory);

    await evaluate(
        '[...document.querySelectorAll("button")].find(button => button.textContent.includes("Approve this exact name")).click()',
    );

    await waitFor(
        `document.body.innerText.includes("Review the current proposal before deciding") && document.body.innerText.includes(${JSON.stringify(fixture.replacement)})`,
    );
    assert.equal(
        await evaluate(
            `document.body.innerText.includes(${JSON.stringify(fixture.original)})`,
        ),
        false,
    );
    const alternatePath = `/publisher/${fixture.publisher}/display%2Dname/review/`;
    await load(alternatePath);
    await waitFor(
        `document.body.innerText.includes(${JSON.stringify(fixture.replacement)})`,
    );
    await evaluate(
        '[...document.querySelectorAll("a")].find(link => link.textContent.includes("Back to profile settings")).click()',
    );
    await waitFor('location.pathname === "/settings/profile"');
    runFixture('name-review-fixture.php', ['revoke'], directory);

    await evaluate('window.__oldReviewDocument = true; history.back()');

    await waitFor(
        `location.pathname === ${JSON.stringify(alternatePath)} && !window.__oldReviewDocument && document.body.innerText.includes('Not found.')`,
    );
    assert.equal(
        await evaluate(
            'document.body.innerText.includes("PRIVATE UPDATED BROWSER PROPOSAL")',
        ),
        false,
    );
});
