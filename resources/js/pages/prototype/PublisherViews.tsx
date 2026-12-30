import { useEffect, useId, useState } from 'react';
import { Button } from '@/components/ui/button';
import { photos, priceLabel, publisherScreens } from './model';
import type { Listing, ListingStatus, Purpose } from './model';
import { EditorStepper, PriceDisplay, PrototypeModal } from './Shared';
import { usePrototype } from './usePrototype';

const editorSteps = ['The basics', 'Location & price', 'Property details', 'Photos', 'Review'];
const statusTabs: (ListingStatus | 'all')[] = [
    'all',
    'draft',
    'pending',
    'published',
    'rejected',
    'withdrawn',
    'rented',
    'sold',
    'suspended',
];

function cloneListing(item: Listing): Listing {
    return { ...item, photos: [...item.photos], history: [...item.history] };
}

export function PublisherViews() {
    const idPrefix = useId();
    const {
        role,
        selected,
        screen,
        listings,
        setListings,
        enquiries,
        setEnquiries,
        scenario,
        setScenario,
        setMessage,
        busy,
        canEdit,
        perform,
        updateStatus,
        go,
        newDraft,
        publisherApproved,
        publisherSuspended,
    } = usePrototype();

    const [tab, setTab] = useState<ListingStatus | 'all'>('all');
    const [drafts, setDrafts] = useState<Record<string, Listing>>({});
    const [step, setStep] = useState(1);
    const [errors, setErrors] = useState<Record<string, string>>({});
    const [confirmation, setConfirmation] = useState<'withdrawn' | 'rented' | 'sold' | null>(null);

    useEffect(() => {
        if (selected) {
            setDrafts((prev) => (prev[selected.id] ? prev : { ...prev, [selected.id]: cloneListing(selected) }));
        }
        setStep(1);
        setErrors({});
    }, [selected]);

    if (!publisherScreens.includes(screen)) {
        return null;
    }

    const active = role === 'owner' || role === 'agent';
    const ownListings = listings.filter((item) => item.owner === role && (tab === 'all' || item.status === tab));
    const ownEnquiries = enquiries.filter((item) =>
        listings.some((listing) => listing.id === item.listingId && canEdit(listing)),
    );
    const draft = selected ? drafts[selected.id] : undefined;
    const blocked =
        !active ||
        (role === 'agent' && scenario === 'revoked') ||
        ((role === 'owner' || role === 'agent') && publisherSuspended[role]);

    function updateDraft(id: string, mutate: (item: Listing) => Listing) {
        setDrafts((prev) => {
            const current = prev[id];
            if (!current) {
                return prev;
            }
            return { ...prev, [id]: mutate(current) };
        });
    }

    function validate(item: Listing): boolean {
        const nextErrors: Record<string, string> = {};
        if (!item.title.trim()) {
            nextErrors.title = 'Add a clear listing title.';
        }
        if (!item.area.trim()) {
            nextErrors.area = 'Add the approximate area.';
        }
        if (!Number.isFinite(item.price) || item.price <= 0) {
            nextErrors.price = 'Enter a price greater than zero.';
        }
        if (!Number.isFinite(item.size) || item.size <= 0) {
            nextErrors.size = 'Enter the area in square metres.';
        }
        if (item.description.trim().length < 20) {
            nextErrors.description = 'Describe the space in at least 20 characters.';
        }
        if (item.kind === 'house' && (!Number.isInteger(item.beds) || item.beds < 1)) {
            nextErrors.beds = 'Enter at least one bedroom as a whole number.';
        }
        if (item.kind === 'house' && (!Number.isInteger(item.baths) || item.baths < 0)) {
            nextErrors.baths = 'Enter bathrooms as a nonnegative whole number.';
        }
        if (item.photos.length === 0) {
            nextErrors.photos = 'Add at least one sample photo.';
        }
        setErrors(nextErrors);
        return Object.keys(nextErrors).length === 0;
    }

    function changeKind(item: Listing, value: string) {
        const base = {
            id: item.id,
            title: item.title,
            purpose: item.purpose,
            price: item.price,
            area: item.area,
            size: item.size,
            description: item.description,
            status: item.status,
            owner: item.owner,
            photos: item.photos,
            revision: item.revision,
            feedback: item.feedback,
            history: item.history,
        };
        const updated: Listing =
            value === 'land'
                ? { ...base, kind: 'land' }
                : { ...base, kind: 'house', beds: 1, baths: 1, furnishing: 'Unfurnished' };
        setDrafts((prev) => ({ ...prev, [item.id]: updated }));
    }

    function save(submit: boolean) {
        if (!draft || !selected || !canEdit(selected) || busy) {
            return;
        }
        if (submit && !validate(draft)) {
            setMessage('Please complete the highlighted fields before submitting.');
            setStep(5);
            return;
        }
        if (submit && !publisherApproved[draft.owner]) {
            setMessage('Your publisher application must be approved before submission.');
            return;
        }
        if (scenario === 'stale' || draft.revision !== selected.revision) {
            setMessage(
                'This draft has changed since you opened it. Your input is kept. Load the latest revision before trying again.',
            );
            return;
        }
        const snapshot = cloneListing(draft);
        const current = cloneListing(selected);
        perform(() => {
            if (!canEdit(current)) {
                setMessage('Your access changed. This draft was not saved.');
                return;
            }
            const status: ListingStatus = submit ? 'pending' : 'draft';
            const note = submit
                ? 'Submitted for review. It is not publicly visible.'
                : 'Draft saved in this browser tab.';
            const next: Listing = {
                ...snapshot,
                revision: current.revision + 1,
                status,
                history: [`Revision ${current.revision + 1} · ${note}`, ...current.history],
            };
            setListings((prev) => prev.map((row) => (row.id === current.id ? next : row)));
            setDrafts((prev) => ({ ...prev, [next.id]: cloneListing(next) }));
            setMessage(note);
            if (submit) {
                go('listings');
            }
        });
    }

    function reloadLatest() {
        if (!selected) {
            return;
        }
        setDrafts((prev) => ({ ...prev, [selected.id]: cloneListing(selected) }));
        setScenario('normal');
        setMessage('Latest sample revision loaded. Unsaved changes were replaced.');
    }

    function addPhoto() {
        if (!draft || busy) {
            return;
        }
        if (scenario === 'upload-failure') {
            setErrors((prev) => ({
                ...prev,
                photos: 'The sample photo could not be added. Your other changes are safe. Retry when ready.',
            }));
            return;
        }
        const targetId = draft.id;
        perform(() => {
            updateDraft(targetId, (item) => ({
                ...item,
                photos: [
                    ...item.photos,
                    item.kind === 'land' ? photos.land : item.photos.length > 0 ? photos.family : photos.courtyard,
                ],
            }));
            setErrors((prev) => ({ ...prev, photos: '' }));
        });
    }

    function movePhoto(index: number, offset: number) {
        if (!draft) {
            return;
        }
        const target = index + offset;
        if (target < 0 || target >= draft.photos.length) {
            return;
        }
        updateDraft(draft.id, (item) => {
            const nextPhotos = [...item.photos];
            const [moved] = nextPhotos.splice(index, 1);
            nextPhotos.splice(target, 0, moved);
            return { ...item, photos: nextPhotos };
        });
        setMessage(`Photo moved to position ${target + 1}.`);
    }

    function confirmAvailability() {
        if (!confirmation || !selected || !canEdit(selected)) {
            return;
        }
        const targetId = selected.id;
        const targetStatus = confirmation;
        const current = selected;
        perform(() => {
            if (!canEdit(current)) {
                return;
            }
            updateStatus(targetId, targetStatus, `Marked ${targetStatus}. Public enquiries are closed.`);
            setConfirmation(null);
        });
    }

    return (
        <section className="workspace-content">
            {blocked ? (
                <>
                    <p className="eyebrow">403 · Access unavailable</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        This workspace isn&rsquo;t available.
                    </h1>
                    <p>
                        {scenario === 'revoked'
                            ? 'The sample agent mandate has been revoked. Editing and enquiries are no longer accessible.'
                            : 'Choose an authorised sample publisher in review controls to explore their workspace.'}
                    </p>
                    <Button type="button" className="secondary-button" onClick={() => go('home')}>
                        Return to public spaces
                    </Button>
                </>
            ) : screen === 'listings' ? (
                <>
                    <p className="eyebrow">
                        Publisher workspace · {role === 'owner' ? 'Demo Owner A' : 'Demo Agent B'}
                    </p>
                    <div className="section-heading">
                        <div>
                            <h1 id="prototype-heading" tabIndex={-1}>
                                Room for your listings.
                            </h1>
                            <p className="muted">Keep every space up to date, from first draft to its next chapter.</p>
                        </div>
                        <Button type="button" className="primary-button" onClick={newDraft}>
                            Create listing +
                        </Button>
                    </div>
                    {!publisherApproved[role === 'agent' ? 'agent' : 'owner'] && (
                        <p className="notice">Your publisher application awaits approval. You can prepare drafts.</p>
                    )}
                    <div className="status-tabs" aria-label="Filter listings">
                        {statusTabs.map((status) => (
                            <button
                                key={status}
                                type="button"
                                aria-pressed={tab === status}
                                onClick={() => setTab(status)}
                            >
                                {status === 'all' ? 'All listings' : status}
                            </button>
                        ))}
                    </div>
                    {ownListings.length === 0 ? (
                        <div className="empty-state">
                            <h2>No {tab === 'all' ? '' : tab} listings yet.</h2>
                            <p>Your next listing starts with a few details.</p>
                            <Button type="button" className="primary-button" onClick={newDraft}>
                                Start a draft
                            </Button>
                        </div>
                    ) : (
                        ownListings.map((item) => (
                            <div key={item.id} className="workspace-row">
                                {item.photos[0] && <img src={item.photos[0]} alt="" width={160} height={110} />}
                                <div className="row-main">
                                    <span className="status-badge">{item.status}</span>
                                    <h2>{item.title || 'Untitled draft'}</h2>
                                    <p className="muted">
                                        {item.id} · {item.area || 'Area needed'} · {priceLabel(item)}
                                    </p>
                                    {item.feedback && <p className="feedback">Review feedback: {item.feedback}</p>}
                                </div>
                                <Button
                                    type="button"
                                    className="secondary-button"
                                    onClick={() => go('editor', { listing: item.id })}
                                >
                                    Manage listing
                                </Button>
                            </div>
                        ))
                    )}
                </>
            ) : screen === 'inbox' ? (
                <>
                    <p className="eyebrow">Private publisher inbox</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        A conversation starts here.
                    </h1>
                    <p className="muted">
                        Enquiries are saved separately from email delivery. No real messages are sent.
                    </p>
                    {ownEnquiries.length === 0 ? (
                        <div className="empty-state">
                            <h2>No enquiries yet.</h2>
                            <p>Public enquiries about your available spaces will appear here.</p>
                            <Button type="button" className="secondary-button" onClick={() => go('home')}>
                                Explore the public journey
                            </Button>
                        </div>
                    ) : (
                        ownEnquiries.map((enquiry) => (
                            <article key={enquiry.id} className="inbox-item">
                                <div className="section-heading">
                                    <h2>{enquiry.name}</h2>
                                    <span className="status-badge">{enquiry.read ? 'Read' : 'New'}</span>
                                </div>
                                <p>
                                    {enquiry.id} · {enquiry.listingId} · Notification {enquiry.delivery}
                                </p>
                                <p className="contact-line">{enquiry.email}</p>
                                <p className="body-copy">{enquiry.message}</p>
                                <button
                                    type="button"
                                    className="text-button"
                                    onClick={() =>
                                        setEnquiries((prev) =>
                                            prev.map((row) =>
                                                row.id === enquiry.id ? { ...row, read: !row.read } : row,
                                            ),
                                        )
                                    }
                                >
                                    Mark {enquiry.read ? 'unread' : 'read'}
                                </button>
                                <p className="small muted">
                                    Reply channel is a pending product decision (D07). This prototype does not send
                                    replies.
                                </p>
                            </article>
                        ))
                    )}
                </>
            ) : !selected || !draft || !canEdit(selected) ? (
                <>
                    <p className="eyebrow">403 · Listing access</p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        This listing belongs to another publisher.
                    </h1>
                    <p>Private draft details and enquiries aren&rsquo;t available in this workspace.</p>
                </>
            ) : (
                <>
                    <button type="button" className="text-button" onClick={() => go('listings')}>
                        ← Your listings
                    </button>
                    <p className="eyebrow">
                        {selected.id} · Revision {selected.revision} · {selected.status}
                    </p>
                    <h1 id="prototype-heading" tabIndex={-1}>
                        {screen === 'preview' ? 'One last look.' : selected.title || 'A fresh space to share.'}
                    </h1>
                    <p className="notice">
                        Changes remain in this open tab, including when you move between prototype screens. Refresh
                        resets them. Saving an edited live listing hides it in this simulation; D05 revision policy is
                        still open.
                    </p>
                    {selected.feedback && <p className="feedback">Review feedback: {selected.feedback}</p>}
                    {selected.status === 'pending' || selected.status === 'suspended' ? (
                        <div className="notice">
                            <h2>
                                {selected.status === 'pending'
                                    ? 'This revision is in review.'
                                    : 'This listing is suspended.'}
                            </h2>
                            <p>
                                {selected.status === 'pending'
                                    ? 'The operator reviews this exact revision. Editing is paused until a decision or withdrawal.'
                                    : 'Contact the operator for review. Publisher editing is paused.'}
                            </p>
                            {selected.status === 'pending' && (
                                <Button
                                    type="button"
                                    className="secondary-button"
                                    onClick={() => setConfirmation('withdrawn')}
                                >
                                    Withdraw submission
                                </Button>
                            )}
                        </div>
                    ) : (
                        <>
                            <EditorStepper
                                current={step}
                                steps={editorSteps}
                                onSelect={(nextStep) => {
                                    setStep(nextStep);
                                    if (screen === 'preview') {
                                        go('editor', { listing: selected.id });
                                    }
                                }}
                            />
                            <form
                                className="editor-form stack-form"
                                onSubmit={(event) => {
                                    event.preventDefault();
                                    save(false);
                                }}
                            >
                                {step === 1 && screen !== 'preview' ? (
                                    <>
                                        <h2>The basics</h2>
                                        <div>
                                            <label htmlFor={`${idPrefix}-listing-title`}>Listing title</label>
                                            <input
                                                id={`${idPrefix}-listing-title`}
                                                value={draft.title}
                                                onChange={(event) =>
                                                    updateDraft(draft.id, (item) => ({
                                                        ...item,
                                                        title: event.target.value,
                                                    }))
                                                }
                                                aria-invalid={Boolean(errors.title)}
                                                aria-describedby={errors.title ? `${idPrefix}-title-error` : undefined}
                                            />
                                            {errors.title && (
                                                <p id={`${idPrefix}-title-error`} className="field-error">
                                                    {errors.title}
                                                </p>
                                            )}
                                        </div>
                                        <div className="form-grid">
                                            <div>
                                                <label htmlFor={`${idPrefix}-listing-kind`}>Property type</label>
                                                <select
                                                    id={`${idPrefix}-listing-kind`}
                                                    value={draft.kind}
                                                    onChange={(event) => changeKind(draft, event.target.value)}
                                                >
                                                    <option value="house">House</option>
                                                    <option value="land">Land</option>
                                                </select>
                                            </div>
                                            <div>
                                                <label htmlFor={`${idPrefix}-listing-purpose`}>Offer</label>
                                                <select
                                                    id={`${idPrefix}-listing-purpose`}
                                                    value={draft.purpose}
                                                    onChange={(event) =>
                                                        updateDraft(draft.id, (item) => ({
                                                            ...item,
                                                            purpose: event.target.value as Purpose,
                                                        }))
                                                    }
                                                >
                                                    <option value="rent">For rent</option>
                                                    <option value="sale">For sale</option>
                                                </select>
                                            </div>
                                        </div>
                                    </>
                                ) : step === 2 && screen !== 'preview' ? (
                                    <>
                                        <h2>Location &amp; price</h2>
                                        <div>
                                            <label htmlFor={`${idPrefix}-listing-area`}>
                                                Approximate area in Demo City
                                            </label>
                                            <input
                                                id={`${idPrefix}-listing-area`}
                                                value={draft.area}
                                                onChange={(event) =>
                                                    updateDraft(draft.id, (item) => ({
                                                        ...item,
                                                        area: event.target.value,
                                                    }))
                                                }
                                                aria-invalid={Boolean(errors.area)}
                                                aria-describedby={errors.area ? `${idPrefix}-area-error` : undefined}
                                            />
                                            {errors.area && (
                                                <p id={`${idPrefix}-area-error`} className="field-error">
                                                    {errors.area}
                                                </p>
                                            )}
                                        </div>
                                        <div>
                                            <label htmlFor={`${idPrefix}-listing-price`}>
                                                Price in NGN {draft.purpose === 'rent' ? 'per month' : '(total)'}
                                            </label>
                                            <input
                                                id={`${idPrefix}-listing-price`}
                                                type="number"
                                                min={1}
                                                value={draft.price}
                                                onChange={(event) =>
                                                    updateDraft(draft.id, (item) => ({
                                                        ...item,
                                                        price: Number(event.target.value),
                                                    }))
                                                }
                                                aria-invalid={Boolean(errors.price)}
                                                aria-describedby={errors.price ? `${idPrefix}-price-error` : undefined}
                                            />
                                            {errors.price && (
                                                <p id={`${idPrefix}-price-error`} className="field-error">
                                                    {errors.price}
                                                </p>
                                            )}
                                        </div>
                                        <p className="small muted">
                                            Currency, rent periods and fee rules shown here are demo assumptions (D03).
                                        </p>
                                    </>
                                ) : step === 3 && screen !== 'preview' ? (
                                    <>
                                        <h2>A little more detail</h2>
                                        <div className="form-grid">
                                            <div>
                                                <label htmlFor={`${idPrefix}-listing-size`}>Area (m²)</label>
                                                <input
                                                    id={`${idPrefix}-listing-size`}
                                                    type="number"
                                                    min={1}
                                                    value={draft.size}
                                                    onChange={(event) =>
                                                        updateDraft(draft.id, (item) => ({
                                                            ...item,
                                                            size: Number(event.target.value),
                                                        }))
                                                    }
                                                    aria-invalid={Boolean(errors.size)}
                                                    aria-describedby={
                                                        errors.size ? `${idPrefix}-size-error` : undefined
                                                    }
                                                />
                                                {errors.size && (
                                                    <p id={`${idPrefix}-size-error`} className="field-error">
                                                        {errors.size}
                                                    </p>
                                                )}
                                            </div>
                                            {draft.kind === 'house' && (
                                                <>
                                                    <div>
                                                        <label htmlFor={`${idPrefix}-listing-beds`}>Bedrooms</label>
                                                        <input
                                                            id={`${idPrefix}-listing-beds`}
                                                            type="number"
                                                            min={1}
                                                            value={draft.beds}
                                                            onChange={(event) =>
                                                                updateDraft(draft.id, (item) =>
                                                                    item.kind === 'house'
                                                                        ? { ...item, beds: Number(event.target.value) }
                                                                        : item,
                                                                )
                                                            }
                                                        />
                                                    </div>
                                                    <div>
                                                        <label htmlFor={`${idPrefix}-listing-baths`}>Bathrooms</label>
                                                        <input
                                                            id={`${idPrefix}-listing-baths`}
                                                            type="number"
                                                            min={0}
                                                            value={draft.baths}
                                                            onChange={(event) =>
                                                                updateDraft(draft.id, (item) =>
                                                                    item.kind === 'house'
                                                                        ? { ...item, baths: Number(event.target.value) }
                                                                        : item,
                                                                )
                                                            }
                                                        />
                                                    </div>
                                                    <div>
                                                        <label htmlFor={`${idPrefix}-listing-furnishing`}>
                                                            Furnishing
                                                        </label>
                                                        <select
                                                            id={`${idPrefix}-listing-furnishing`}
                                                            value={draft.furnishing}
                                                            onChange={(event) =>
                                                                updateDraft(draft.id, (item) =>
                                                                    item.kind === 'house'
                                                                        ? { ...item, furnishing: event.target.value }
                                                                        : item,
                                                                )
                                                            }
                                                        >
                                                            <option>Unfurnished</option>
                                                            <option>Semi-furnished</option>
                                                            <option>Furnished</option>
                                                        </select>
                                                    </div>
                                                </>
                                            )}
                                        </div>
                                        <div>
                                            <label htmlFor={`${idPrefix}-listing-description`}>
                                                Describe the space
                                            </label>
                                            <textarea
                                                id={`${idPrefix}-listing-description`}
                                                rows={6}
                                                value={draft.description}
                                                onChange={(event) =>
                                                    updateDraft(draft.id, (item) => ({
                                                        ...item,
                                                        description: event.target.value,
                                                    }))
                                                }
                                                aria-invalid={Boolean(errors.description)}
                                                aria-describedby={
                                                    errors.description ? `${idPrefix}-description-error` : undefined
                                                }
                                            />
                                            {errors.description && (
                                                <p id={`${idPrefix}-description-error`} className="field-error">
                                                    {errors.description}
                                                </p>
                                            )}
                                        </div>
                                    </>
                                ) : step === 4 && screen !== 'preview' ? (
                                    <>
                                        <h2>Make a good first impression.</h2>
                                        <p>
                                            Use the supplied fictional photos to try adding, removing and ordering
                                            images. No device files are read or uploaded.
                                        </p>
                                        <div className="photo-uploader">
                                            <Button
                                                type="button"
                                                className="secondary-button"
                                                disabled={busy || draft.photos.length >= 5}
                                                onClick={addPhoto}
                                            >
                                                {busy ? 'Adding sample photo…' : 'Add sample photo +'}
                                            </Button>
                                            <p className="small">
                                                Review limit: 5 sample photos. Production upload limits remain open
                                                (D11).
                                            </p>
                                            <p className="field-error" role="status">
                                                {errors.photos}
                                            </p>
                                            {scenario === 'upload-failure' && errors.photos && (
                                                <Button
                                                    type="button"
                                                    className="secondary-button"
                                                    onClick={() => {
                                                        setScenario('normal');
                                                        addPhoto();
                                                    }}
                                                >
                                                    Retry photo
                                                </Button>
                                            )}
                                        </div>
                                        <ol className="upload-list">
                                            {draft.photos.map((photo, index) => (
                                                <li key={`${index}-${photo}`}>
                                                    <img
                                                        src={photo}
                                                        alt={`Sample photo ${index + 1}`}
                                                        width={120}
                                                        height={80}
                                                    />
                                                    <div>
                                                        <p>{index === 0 ? 'Cover photo' : `Photo ${index + 1}`}</p>
                                                        <div className="button-row">
                                                            <button
                                                                type="button"
                                                                className="text-button"
                                                                disabled={index === 0}
                                                                aria-label={`Move photo ${index + 1} earlier`}
                                                                onClick={() => movePhoto(index, -1)}
                                                            >
                                                                Move earlier
                                                            </button>
                                                            <button
                                                                type="button"
                                                                className="text-button"
                                                                disabled={index === draft.photos.length - 1}
                                                                aria-label={`Move photo ${index + 1} later`}
                                                                onClick={() => movePhoto(index, 1)}
                                                            >
                                                                Move later
                                                            </button>
                                                            <button
                                                                type="button"
                                                                className="text-button"
                                                                aria-label={`Remove photo ${index + 1}`}
                                                                onClick={() =>
                                                                    updateDraft(draft.id, (item) => ({
                                                                        ...item,
                                                                        photos: item.photos.filter(
                                                                            (_, i) => i !== index,
                                                                        ),
                                                                    }))
                                                                }
                                                            >
                                                                Remove
                                                            </button>
                                                        </div>
                                                    </div>
                                                </li>
                                            ))}
                                        </ol>
                                    </>
                                ) : (
                                    <>
                                        <h2>{draft.title || 'Untitled draft'}</h2>
                                        {draft.photos[0] && (
                                            <img
                                                className="preview-photo"
                                                src={draft.photos[0]}
                                                alt="Illustrative cover photo"
                                            />
                                        )}
                                        <p className="detail-price">
                                            <PriceDisplay price={draft.price} purpose={draft.purpose} />
                                        </p>
                                        <p>
                                            {draft.kind} · {draft.area || 'Area needed'} · {draft.size} m²
                                            {draft.kind === 'house' && (
                                                <>
                                                    {' '}
                                                    · {draft.beds} beds · {draft.baths} baths
                                                </>
                                            )}
                                        </p>
                                        <p className="body-copy">{draft.description || 'A description is needed.'}</p>
                                        {Object.values(errors).filter(Boolean).length > 0 && (
                                            <div className="feedback" role="alert">
                                                <h3>Before you submit</h3>
                                                <ul>
                                                    {Object.values(errors)
                                                        .filter(Boolean)
                                                        .map((error) => (
                                                            <li key={error}>{error}</li>
                                                        ))}
                                                </ul>
                                            </div>
                                        )}
                                        <p className="muted">
                                            This is a private preview. Submission sends this exact revision to the
                                            review queue.
                                        </p>
                                    </>
                                )}
                                <div className="editor-actions">
                                    <Button type="submit" className="secondary-button" disabled={busy}>
                                        {busy ? 'Saving…' : 'Save draft'}
                                    </Button>
                                    {step < 5 && screen !== 'preview' ? (
                                        <Button
                                            type="button"
                                            className="primary-button"
                                            onClick={() => setStep((prev) => prev + 1)}
                                        >
                                            Continue →
                                        </Button>
                                    ) : (
                                        <Button
                                            type="button"
                                            className="primary-button"
                                            disabled={busy}
                                            onClick={() => save(true)}
                                        >
                                            Submit for review
                                        </Button>
                                    )}
                                    <button
                                        type="button"
                                        className="text-button"
                                        onClick={() => go('preview', { listing: selected.id })}
                                    >
                                        Preview
                                    </button>
                                </div>
                                {scenario === 'stale' && (
                                    <Button type="button" className="secondary-button" onClick={reloadLatest}>
                                        Discard input &amp; load latest revision
                                    </Button>
                                )}
                            </form>
                            {selected.status === 'published' && (
                                <section className="availability">
                                    <h2>Keep availability up to date</h2>
                                    <p>Closing a listing removes it from discovery and stops new enquiries.</p>
                                    <div className="button-row">
                                        <Button
                                            type="button"
                                            className="secondary-button"
                                            onClick={() =>
                                                setConfirmation(selected.purpose === 'rent' ? 'rented' : 'sold')
                                            }
                                        >
                                            Mark {selected.purpose === 'rent' ? 'rented' : 'sold'}
                                        </Button>
                                        <button
                                            type="button"
                                            className="text-button"
                                            onClick={() => setConfirmation('withdrawn')}
                                        >
                                            Withdraw listing
                                        </button>
                                    </div>
                                </section>
                            )}
                        </>
                    )}
                    <details className="history">
                        <summary>Revision history</summary>
                        <ol>
                            {selected.history.map((entry, idx) => (
                                <li key={`${idx}-${entry}`}>{entry}</li>
                            ))}
                        </ol>
                    </details>
                </>
            )}

            <PrototypeModal
                open={confirmation !== null}
                title="Close this listing?"
                onClose={() => setConfirmation(null)}
            >
                <p>Marking this listing {confirmation} removes it from public discovery and closes new enquiries.</p>
                <div className="button-row">
                    <Button type="button" className="secondary-button" onClick={() => setConfirmation(null)}>
                        Keep listing
                    </Button>
                    <Button type="button" className="primary-button" disabled={busy} onClick={confirmAvailability}>
                        Confirm {confirmation}
                    </Button>
                </div>
            </PrototypeModal>
        </section>
    );
}
