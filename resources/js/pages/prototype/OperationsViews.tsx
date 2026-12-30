import { useEffect, useId, useState } from 'react';
import { Button } from '@/components/ui/button';
import { operationScreens } from './model';
import type { Listing } from './model';
import { PriceDisplay } from './Shared';
import { usePrototype } from './usePrototype';

export function OperationsViews() {
    const idPrefix = useId();
    const {
        role,
        screen,
        listings,
        selected,
        scenario,
        setScenario,
        setMessage,
        busy,
        reports,
        setReports,
        enquiries,
        setEnquiries,
        publisherApproved,
        setPublisherApproved,
        publisherSuspended,
        setPublisherSuspended,
        pendingApplication,
        setPendingApplication,
        perform,
        updateListing,
        updateStatus,
        go,
    } = usePrototype();

    const [reason, setReason] = useState('');
    const [reviewedRevision, setReviewedRevision] = useState(0);

    useEffect(() => {
        setReviewedRevision(selected?.revision ?? 0);
        setReason('');
    }, [selected?.id, selected?.revision]);

    if (!operationScreens.includes(screen)) {
        return null;
    }

    const queue = listings.filter((item) => item.status === 'pending');

    function decide(approved: boolean) {
        if (!selected || role !== 'operator' || busy) {
            return;
        }
        const trimmedReason = reason.trim();
        if (!approved && trimmedReason.length < 10) {
            setMessage('Add clear feedback of at least 10 characters for the publisher.');
            return;
        }
        if (scenario === 'stale' || reviewedRevision !== selected.revision || selected.status !== 'pending') {
            setMessage(
                'This submission changed. No decision was applied. Load the current revision and review it again.',
            );
            return;
        }
        const target = selected;
        const expectedRevision = reviewedRevision;
        perform(() => {
            if (target.revision !== expectedRevision || target.status !== 'pending') {
                setMessage('The revision changed while saving. No decision was applied.');
                return;
            }
            if (approved && (!publisherApproved[target.owner] || publisherSuspended[target.owner])) {
                setMessage('Publisher approval and active access are required before publication.');
                return;
            }
            const feedback = approved ? '' : trimmedReason;
            const note = approved
                ? 'Exact reviewed revision approved for the sample public catalogue.'
                : `Changes requested: ${feedback}`;
            updateListing(
                target.id,
                (item) => ({
                    ...item,
                    feedback,
                    status: approved ? 'published' : 'rejected',
                }),
                note,
            );
        });
    }

    function suspend(item: Listing) {
        if (role !== 'operator' || !reason.trim()) {
            setMessage('Add a reason before changing listing availability.');
            return;
        }
        const trimmed = reason.trim();
        perform(() => updateStatus(item.id, 'suspended', `Suspended by sample operator: ${trimmed}`));
    }

    function restore(item: Listing) {
        if (role !== 'operator') {
            return;
        }
        perform(() =>
            updateListing(
                item.id,
                (current) => ({ ...current, revision: current.revision + 1, status: 'pending' }),
                'Restored to review queue. Not yet public.',
            ),
        );
    }

    return (
        <section className="workspace-content operations-content">
            {role !== 'operator' ? (
                <>
                    <p className="eyebrow">403 · Internal workspace</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        Operator access is required.
                    </h1>
                    <p>Use the sample operator in review controls to explore this simulated workspace.</p>
                </>
            ) : screen === 'queue' ? (
                <>
                    <p className="eyebrow">Operations · Listings</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        Ready for a careful look.
                    </h1>
                    <p className="muted">
                        {queue.length} submissions await a decision. Review the exact submitted revision.
                    </p>
                    {queue.length === 0 ? (
                        <div className="empty-state">
                            <h2>You&rsquo;re up to date.</h2>
                            <p>New submissions will appear here.</p>
                        </div>
                    ) : (
                        queue.map((item) => (
                            <article key={item.id} className="workspace-row">
                                {item.photos[0] && <img src={item.photos[0]} alt="" />}
                                <div className="row-main">
                                    <span className="status-badge">Pending review · Revision {item.revision}</span>
                                    <h2>{item.title}</h2>
                                    <p>
                                        {item.id} · {item.owner === 'owner' ? 'Demo Owner A' : 'Demo Agent B'}
                                    </p>
                                </div>
                                <Button
                                    type="button"
                                    className="primary-button"
                                    onClick={() => go('review', { listing: item.id })}
                                >
                                    Review submission
                                </Button>
                            </article>
                        ))
                    )}
                </>
            ) : screen === 'review' ? (
                <>
                    <button type="button" className="text-button" onClick={() => go('queue')}>
                        ← Review queue
                    </button>
                    {selected ? (
                        <>
                            <p className="eyebrow">
                                {selected.id} · Reviewing revision {reviewedRevision}
                            </p>
                            <h1 id="prototype-heading" tabIndex={-1}>
                                {selected.title}
                            </h1>
                            <div className="review-layout">
                                <div>
                                    {selected.photos[0] && (
                                        <img
                                            className="preview-photo"
                                            src={selected.photos[0]}
                                            alt="Illustrative property exterior"
                                        />
                                    )}
                                    <p className="detail-price">
                                        <PriceDisplay price={selected.price} purpose={selected.purpose} />
                                    </p>
                                    <p>
                                        {selected.kind} · {selected.area} · {selected.size} m²
                                        {selected.kind === 'house' && (
                                            <>
                                                {' '}
                                                · {selected.beds} beds · {selected.baths} baths
                                            </>
                                        )}
                                    </p>
                                    <p>{selected.description}</p>
                                    <h2>Decision history</h2>
                                    <ol className="history-list">
                                        {selected.history.map((entry, idx) => (
                                            <li key={`${idx}-${entry}`}>{entry}</li>
                                        ))}
                                    </ol>
                                </div>
                                <aside className="review-panel">
                                    <h2>Review decision</h2>
                                    <p className="status-badge">{selected.status}</p>
                                    <p>
                                        Check clarity, completeness and publication eligibility. Approval does not
                                        verify ownership or title.
                                    </p>
                                    <div className="stack-form">
                                        <div>
                                            <label htmlFor={`${idPrefix}-review-reason`}>Feedback / reason</label>
                                            <textarea
                                                id={`${idPrefix}-review-reason`}
                                                rows={5}
                                                value={reason}
                                                onChange={(event) => setReason(event.target.value)}
                                                placeholder="Describe what the publisher needs to change"
                                            />
                                        </div>
                                        {selected.status === 'pending' && (
                                            <>
                                                <Button
                                                    type="button"
                                                    className="primary-button"
                                                    disabled={busy}
                                                    onClick={() => decide(true)}
                                                >
                                                    Approve revision {reviewedRevision}
                                                </Button>
                                                <Button
                                                    type="button"
                                                    className="secondary-button"
                                                    disabled={busy}
                                                    onClick={() => decide(false)}
                                                >
                                                    Request changes
                                                </Button>
                                            </>
                                        )}
                                        {selected.status === 'published' && (
                                            <Button
                                                type="button"
                                                className="secondary-button"
                                                disabled={busy}
                                                onClick={() => suspend(selected)}
                                            >
                                                Suspend listing
                                            </Button>
                                        )}
                                        {selected.status === 'suspended' && (
                                            <Button
                                                type="button"
                                                className="secondary-button"
                                                disabled={busy}
                                                onClick={() => restore(selected)}
                                            >
                                                Restore to review
                                            </Button>
                                        )}
                                        {scenario === 'stale' && (
                                            <Button
                                                type="button"
                                                className="secondary-button"
                                                onClick={() => {
                                                    setReviewedRevision(selected.revision);
                                                    setScenario('normal');
                                                    setMessage('Current revision loaded. Review before deciding.');
                                                }}
                                            >
                                                Load current revision
                                            </Button>
                                        )}
                                    </div>
                                </aside>
                            </div>
                        </>
                    ) : (
                        <h1 id="prototype-heading" tabIndex={-1}>
                            Submission not found.
                        </h1>
                    )}
                </>
            ) : screen === 'reports' ? (
                <>
                    <p className="eyebrow">Operations · Trust &amp; safety</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        Listen. Review. Act.
                    </h1>
                    <p className="muted">Reports are concerns to investigate, not automatic proof of a violation.</p>
                    {reports.length === 0 ? (
                        <div className="empty-state">
                            <h2>No reports to review.</h2>
                        </div>
                    ) : (
                        reports.map((report) => (
                            <article key={report.id} className="inbox-item">
                                <div className="section-heading">
                                    <h2>{report.reason}</h2>
                                    <span className="status-badge">{report.resolved ? 'Resolved' : 'Open'}</span>
                                </div>
                                <p>
                                    {report.id} · {report.listingId}
                                </p>
                                <p>{report.detail}</p>
                                <div className="button-row">
                                    <Button
                                        type="button"
                                        className="primary-button"
                                        onClick={() => go('review', { listing: report.listingId })}
                                    >
                                        Review listing
                                    </Button>
                                    <button
                                        type="button"
                                        className="text-button"
                                        onClick={() =>
                                            setReports((prev) =>
                                                prev.map((row) =>
                                                    row.id === report.id ? { ...row, resolved: !row.resolved } : row,
                                                ),
                                            )
                                        }
                                    >
                                        {report.resolved ? 'Reopen report' : 'Mark resolved'}
                                    </button>
                                </div>
                            </article>
                        ))
                    )}
                </>
            ) : screen === 'publishers' ? (
                <>
                    <p className="eyebrow">Operations · Publisher access</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        Who can share a space?
                    </h1>
                    <p className="notice">
                        These are sample marketplace roles. Real account and team permissions are unchanged.
                    </p>
                    {pendingApplication && (
                        <p className="feedback">A new sample publisher application is awaiting review.</p>
                    )}
                    {(['owner', 'agent'] as const).map((publisher) => (
                        <article key={publisher} className="inbox-item">
                            <h2>{publisher === 'owner' ? 'Demo Owner A' : 'Demo Agent B'}</h2>
                            <p>
                                {publisherApproved[publisher] ? 'Approved publisher' : 'Awaiting approval'} ·{' '}
                                {publisherSuspended[publisher] ? 'Suspended' : 'Active'}
                            </p>
                            {publisher === 'agent' && (
                                <p>
                                    Scope: SS102 and SS104. Revoked-mandate scenario blocks this workspace without
                                    changing team membership.
                                </p>
                            )}
                            <div className="button-row">
                                {!publisherApproved[publisher] && (
                                    <Button
                                        type="button"
                                        className="primary-button"
                                        disabled={busy}
                                        onClick={() =>
                                            perform(() => {
                                                setPublisherApproved((prev) => ({ ...prev, [publisher]: true }));
                                                setPendingApplication(false);
                                                setMessage('Sample publisher approved.');
                                            })
                                        }
                                    >
                                        Approve publisher
                                    </Button>
                                )}
                                <Button
                                    type="button"
                                    className="secondary-button"
                                    disabled={busy}
                                    onClick={() =>
                                        perform(() => {
                                            setPublisherSuspended((prev) => {
                                                const next = !prev[publisher];
                                                setMessage(
                                                    next
                                                        ? 'Publisher suspended. Their public listings are hidden.'
                                                        : 'Publisher access restored in this simulation.',
                                                );
                                                return { ...prev, [publisher]: next };
                                            });
                                        })
                                    }
                                >
                                    {publisherSuspended[publisher] ? 'Restore access' : 'Suspend access'}
                                </Button>
                                {publisher === 'agent' && (
                                    <button
                                        type="button"
                                        className="text-button"
                                        onClick={() =>
                                            setScenario((prev) => (prev === 'revoked' ? 'normal' : 'revoked'))
                                        }
                                    >
                                        {scenario === 'revoked' ? 'Restore sample mandate' : 'Revoke sample mandate'}
                                    </button>
                                )}
                            </div>
                        </article>
                    ))}
                </>
            ) : (
                <>
                    <p className="eyebrow">Operations · Notifications</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        Saved isn&rsquo;t the same as sent.
                    </h1>
                    <p className="muted">
                        A failed email does not remove an enquiry from its publisher&rsquo;s inbox. Retry only the
                        notification, never create another enquiry.
                    </p>
                    {enquiries.length === 0 ? (
                        <div className="empty-state">
                            <h2>No notification attempts yet.</h2>
                            <p>Send a sample enquiry to see its delivery state here.</p>
                        </div>
                    ) : (
                        enquiries.map((enquiry) => (
                            <article key={enquiry.id} className="workspace-row">
                                <div className="row-main">
                                    <h2>
                                        {enquiry.id} · {enquiry.listingId}
                                    </h2>
                                    <p>Enquiry saved · Notification {enquiry.delivery}</p>
                                </div>
                                {enquiry.delivery !== 'delivered' && (
                                    <Button
                                        type="button"
                                        className="secondary-button"
                                        disabled={busy}
                                        onClick={() =>
                                            perform(() => {
                                                setEnquiries((prev) =>
                                                    prev.map((row) =>
                                                        row.id === enquiry.id ? { ...row, delivery: 'delivered' } : row,
                                                    ),
                                                );
                                                setMessage(
                                                    'Sample notification marked delivered. No real email was sent.',
                                                );
                                            })
                                        }
                                    >
                                        {enquiry.delivery === 'failed' ? 'Retry notification' : 'Simulate delivery'}
                                    </Button>
                                )}
                            </article>
                        ))
                    )}
                </>
            )}
        </section>
    );
}
