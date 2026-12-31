import '../../../css/prototype.css';
import { Head } from '@inertiajs/react';
import { useState } from 'react';
import { authRoutes } from '@/lib/routes';
import { operationScreens, publisherScreens, scenarioNames, screenNames } from './model';
import type { DemoRole, Scenario, Screen } from './model';
import { OperationsViews } from './OperationsViews';
import { PublicViews } from './PublicViews';
import { PublisherViews } from './PublisherViews';
import { PrototypeProvider, usePrototype } from './usePrototype';

function StudioShell() {
    const state = usePrototype();
    const { role, setRole, scenario, setScenario, screen, go, href, message, setMessage } = state;
    const [menuOpen, setMenuOpen] = useState(false);
    const [resetCount, setResetCount] = useState(0);

    const isOperations = operationScreens.includes(screen);
    const isPublisher = publisherScreens.includes(screen);
    const isWorkspace = isOperations || isPublisher;

    const sidebar: { label: string; screen: Screen }[] = isOperations
        ? [
              { label: 'Review queue', screen: 'queue' },
              { label: 'Reports', screen: 'reports' },
              { label: 'Publisher access', screen: 'publishers' },
              { label: 'Notification delivery', screen: 'deliveries' },
          ]
        : [
              { label: 'Your listings', screen: 'listings' },
              { label: 'Enquiries', screen: 'inbox' },
          ];

    function selectRole(value: DemoRole) {
        setRole(value);
        setMenuOpen(false);
        go(value === 'operator' ? 'queue' : value === 'guest' ? 'home' : 'listings');
    }

    function jump(target: Screen, listing?: string) {
        setMenuOpen(false);
        go(target, listing ? { listing } : {});
    }

    const rootClass = ['prototype', isWorkspace ? 'workspace-page' : '', isOperations ? 'operations-page' : '']
        .filter(Boolean)
        .join(' ');

    return (
        <div className={rootClass}>
            <Head title={`${screenNames[screen]} · SeeSpace design review`} />
            <a className="skip-link" href="#prototype-heading">
                Skip to content
            </a>

            <aside className="review-controls" aria-label="Prototype review controls">
                <details>
                    <summary>
                        <span>DESIGN REVIEW</span> Open Courtyard · Sample data only
                        <span className="review-toggle">Review controls +</span>
                    </summary>
                    <div className="review-tools">
                        <div className="review-selects">
                            <div>
                                <label htmlFor="demo-role">Simulated role</label>
                                <select
                                    id="demo-role"
                                    value={role}
                                    onChange={(event) => selectRole(event.target.value as DemoRole)}
                                >
                                    <option value="guest">Public guest</option>
                                    <option value="owner">Demo Owner A</option>
                                    <option value="agent">Demo Agent B</option>
                                    <option value="operator">Demo operator</option>
                                </select>
                            </div>
                            <div>
                                <label htmlFor="demo-scenario">Failure / state scenario</label>
                                <select
                                    id="demo-scenario"
                                    value={scenario}
                                    onChange={(event) => setScenario(event.target.value as Scenario)}
                                >
                                    {(Object.entries(scenarioNames) as [Scenario, string][]).map(([value, label]) => (
                                        <option key={value} value={value}>
                                            {label}
                                        </option>
                                    ))}
                                </select>
                            </div>
                            <button
                                type="button"
                                className="text-button"
                                onClick={() => {
                                    state.reset();
                                    setResetCount((prev) => prev + 1);
                                }}
                            >
                                Reset all sample data
                            </button>
                        </div>
                        <p>
                            Only screen and search settings enter the URL. Drafts, messages and role choices exist in
                            memory; refresh resets them. No permissions, emails, bookings or uploads are real.
                        </p>
                        <div className="flow-links">
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('guest');
                                    go('results', { purpose: 'rent', kind: 'house' });
                                }}
                            >
                                F01 · Rent &amp; enquire
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('guest');
                                    go('results', { purpose: 'sale', kind: 'land' });
                                }}
                            >
                                F02 · Buy land
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('owner');
                                    go('onboarding');
                                }}
                            >
                                F03 · Publish a listing
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('owner');
                                    go('editor', { listing: 'SS101' });
                                }}
                            >
                                F04 · Availability
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('owner');
                                    setScenario('upload-failure');
                                    go('editor', { listing: 'SS103' });
                                }}
                            >
                                F05 · Recovery states
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('guest');
                                    go('detail', { listing: 'SS103' });
                                }}
                            >
                                F06 · Private draft boundary
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('guest');
                                    go('report', { listing: 'SS102' });
                                }}
                            >
                                F07 · Report &amp; review
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('owner');
                                    go('editor', { listing: 'SS102' });
                                }}
                            >
                                Unrelated publisher · 403
                            </button>
                            <button
                                type="button"
                                onClick={() => {
                                    setRole('guest');
                                    go('detail', { listing: 'SS105' });
                                }}
                            >
                                Unavailable listing
                            </button>
                        </div>
                        <p className="small">
                            Open decisions: D01–D12 remain as recorded. In particular, edited live listings hide during
                            review in this simulation; D05 policy is not approved. Real account links:{' '}
                            <a href={authRoutes.login()}>Sign in</a> ·{' '}
                            <a href={authRoutes.register()}>Create account</a>.
                        </p>
                    </div>
                </details>
            </aside>

            <header className="site-header">
                <div className="wrap header-inner">
                    <a
                        className="wordmark"
                        href={href('home')}
                        onClick={(event) => {
                            event.preventDefault();
                            jump('home');
                        }}
                    >
                        <span className="brand-mark" aria-hidden="true">
                            ⌑
                        </span>
                        SeeSpace<span className="brand-dot">.</span>
                    </a>
                    {isWorkspace && (
                        <span className="workspace-label">{isOperations ? 'Operations' : 'Publisher workspace'}</span>
                    )}
                    <nav className="desktop-nav" aria-label="Primary">
                        {!isWorkspace ? (
                            <>
                                <a
                                    href={href('results', { purpose: 'rent' })}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        go('results', { purpose: 'rent' });
                                    }}
                                >
                                    Rent
                                </a>
                                <a
                                    href={href('results', { purpose: 'sale' })}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        go('results', { purpose: 'sale' });
                                    }}
                                >
                                    Buy
                                </a>
                                <a
                                    href={href('onboarding')}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        go('onboarding');
                                    }}
                                >
                                    List a property <span aria-hidden="true">↗</span>
                                </a>
                                <a className="sign-in" href={authRoutes.login()}>
                                    Sign in
                                </a>
                            </>
                        ) : (
                            <a
                                href={href('home')}
                                onClick={(event) => {
                                    event.preventDefault();
                                    jump('home');
                                }}
                            >
                                View public site ↗
                            </a>
                        )}
                    </nav>
                    <button
                        type="button"
                        className="mobile-menu text-button"
                        aria-expanded={menuOpen}
                        aria-controls="mobile-navigation"
                        onClick={() => setMenuOpen((prev) => !prev)}
                    >
                        {menuOpen ? 'Close menu −' : 'Menu +'}
                    </button>
                </div>
                {menuOpen && (
                    <nav id="mobile-navigation" className="mobile-navigation" aria-label="Mobile">
                        {isWorkspace ? (
                            <>
                                {sidebar.map((item) => (
                                    <a
                                        key={item.screen}
                                        href={href(item.screen)}
                                        onClick={(event) => {
                                            event.preventDefault();
                                            jump(item.screen);
                                        }}
                                    >
                                        {item.label}
                                    </a>
                                ))}
                                <a
                                    href={href('home')}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        jump('home');
                                    }}
                                >
                                    View public site
                                </a>
                            </>
                        ) : (
                            <>
                                <a
                                    href={href('results', { purpose: 'rent' })}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        setMenuOpen(false);
                                        go('results', { purpose: 'rent' });
                                    }}
                                >
                                    Rent
                                </a>
                                <a
                                    href={href('results', { purpose: 'sale' })}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        setMenuOpen(false);
                                        go('results', { purpose: 'sale' });
                                    }}
                                >
                                    Buy
                                </a>
                                <a
                                    href={href('onboarding')}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        jump('onboarding');
                                    }}
                                >
                                    List a property
                                </a>
                                <a href={authRoutes.login()}>Sign in</a>
                            </>
                        )}
                    </nav>
                )}
            </header>

            <div className="status-region" role="status" aria-live="polite">
                {message && <div className="wrap status-message">{message}</div>}
            </div>

            {scenario === 'expired' && (
                <div className="wrap scenario-alert" role="alert">
                    The sample session has expired. Input remains in this tab.{' '}
                    <button
                        type="button"
                        className="text-button"
                        onClick={() => {
                            setScenario('normal');
                            setMessage('Sample session restored.');
                        }}
                    >
                        Restore demo session
                    </button>
                </div>
            )}

            <div className={isWorkspace ? 'workspace-layout wrap' : undefined}>
                {isWorkspace && (
                    <aside className="workspace-sidebar">
                        <p className="eyebrow">{isOperations ? 'Internal review' : 'Your workspace'}</p>
                        <nav aria-label="Workspace">
                            {sidebar.map((item) => (
                                <a
                                    key={item.screen}
                                    href={href(item.screen)}
                                    aria-current={screen === item.screen ? 'page' : undefined}
                                    onClick={(event) => {
                                        event.preventDefault();
                                        jump(item.screen);
                                    }}
                                >
                                    {item.label}
                                </a>
                            ))}
                        </nav>
                        <p className="small muted">
                            Sample {role}
                            <br />
                            No real account privileges
                        </p>
                    </aside>
                )}
                <main key={resetCount}>
                    <PublicViews />
                    <PublisherViews />
                    <OperationsViews />
                </main>
            </div>

            <footer className="site-footer">
                <div className="wrap footer-inner">
                    <div>
                        <a
                            className="wordmark"
                            href={href('home')}
                            onClick={(event) => {
                                event.preventDefault();
                                jump('home');
                            }}
                        >
                            SeeSpace<span className="brand-dot">.</span>
                        </a>
                        <p>A place for your next chapter.</p>
                    </div>
                    <nav aria-label="Footer">
                        {(['help', 'privacy', 'terms'] as const).map((target) => (
                            <a
                                key={target}
                                href={href(target)}
                                onClick={(event) => {
                                    event.preventDefault();
                                    jump(target);
                                }}
                            >
                                {target === 'help' ? 'Help' : target === 'privacy' ? 'Privacy' : 'Terms'}
                            </a>
                        ))}
                    </nav>
                    <p className="small muted">
                        Fictional listings &amp; generated photography.
                        <br />
                        Design prototype · No real enquiries sent.
                    </p>
                </div>
            </footer>
        </div>
    );
}

export default function PrototypeStudio() {
    return (
        <PrototypeProvider>
            <StudioShell />
        </PrototypeProvider>
    );
}
