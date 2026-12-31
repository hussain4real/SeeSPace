import { useEffect, useId, useMemo, useRef, useState } from 'react';
import type { PointerEvent, ReactNode } from 'react';
import { Button } from '@/components/ui/button';
import { photos, priceLabel } from './model';
import type { Listing, Purpose } from './model';
import { usePrototype } from './usePrototype';

export function PriceDisplay({ price, purpose }: { price: number; purpose: Purpose }) {
    return <span>{priceLabel({ price, purpose })}</span>;
}

export function PurposeSelector({ value, onChange }: { value: Purpose; onChange: (next: Purpose) => void }) {
    const id = useId();
    return (
        <fieldset className="purpose-switch">
            <legend className="sr-only">Find a place to</legend>
            <label htmlFor={`${id}-rent`}>
                <input
                    id={`${id}-rent`}
                    type="radio"
                    value="rent"
                    checked={value === 'rent'}
                    onChange={() => onChange('rent')}
                />
                Rent
            </label>
            <label htmlFor={`${id}-sale`}>
                <input
                    id={`${id}-sale`}
                    type="radio"
                    value="sale"
                    checked={value === 'sale'}
                    onChange={() => onChange('sale')}
                />
                Buy
            </label>
        </fieldset>
    );
}

export function PhotoPeek({
    photos: itemPhotos,
    title,
    children,
}: {
    photos: string[];
    title: string;
    children?: ReactNode;
}) {
    const helpId = useId();
    const [current, setCurrent] = useState(0);
    const touchStartRef = useRef<{ x: number; y: number } | null>(null);
    const photosKey = itemPhotos.join('|');

    useEffect(() => {
        setCurrent(0);
    }, [photosKey]);

    const frames = useMemo(() => {
        const images = itemPhotos.map((src, index) => ({
            src,
            crop: false,
            label: `Photo ${index + 1}`,
        }));
        if (images.length === 1 && images[0]) {
            images.push({ src: images[0].src, crop: true, label: 'Detail crop' });
        }
        return images;
    }, [itemPhotos]);

    const frame = frames[current];

    function move(direction: number) {
        if (frames.length === 0) {
            return;
        }
        setCurrent((prev) => (prev + direction + frames.length) % frames.length);
    }

    function handlePointerMove(event: PointerEvent<HTMLDivElement>) {
        if (event.pointerType !== 'mouse' || frames.length === 0) {
            return;
        }
        if (event.target instanceof Element && event.target.closest('button')) {
            return;
        }
        const bounds = event.currentTarget.getBoundingClientRect();
        const nextIndex = Math.min(
            frames.length - 1,
            Math.max(0, Math.floor(((event.clientX - bounds.left) / bounds.width) * frames.length)),
        );
        setCurrent(nextIndex);
    }

    function handlePointerDown(event: PointerEvent<HTMLDivElement>) {
        if (event.pointerType === 'mouse') {
            return;
        }
        if (event.target instanceof Element && event.target.closest('button')) {
            return;
        }
        touchStartRef.current = { x: event.clientX, y: event.clientY };
        event.currentTarget.setPointerCapture(event.pointerId);
    }

    function handlePointerUp(event: PointerEvent<HTMLDivElement>) {
        const start = touchStartRef.current;
        if (!start) {
            return;
        }
        const dx = event.clientX - start.x;
        const dy = event.clientY - start.y;
        if (Math.abs(dx) > 40 && Math.abs(dx) > Math.abs(dy) * 1.5) {
            move(dx < 0 ? 1 : -1);
        }
        touchStartRef.current = null;
    }

    return (
        <div
            className="card-photo photo-peek"
            role="group"
            aria-label={`Photo peek: ${title}`}
            aria-describedby={helpId}
            onPointerMove={handlePointerMove}
            onPointerDown={handlePointerDown}
            onPointerUp={handlePointerUp}
            onPointerCancel={() => {
                touchStartRef.current = null;
            }}
        >
            {frame && (
                <img
                    src={frame.src}
                    className={frame.crop ? 'detail-crop' : undefined}
                    alt={`${title} — illustrative ${frame.label.toLowerCase()}`}
                    loading="lazy"
                    decoding="async"
                    width={1536}
                    height={1024}
                    draggable={false}
                />
            )}
            {children}
            {frames.length > 1 && (
                <div className="peek-controls">
                    <button type="button" aria-label={`Previous photo view of ${title}`} onClick={() => move(-1)}>
                        ←
                    </button>
                    <span className="peek-caption">
                        {current + 1}/{frames.length} · {frame?.label}
                    </span>
                    <button type="button" aria-label={`Next photo view of ${title}`} onClick={() => move(1)}>
                        →
                    </button>
                </div>
            )}
            <span id={helpId} className="sr-only">
                Move the mouse across the photo or swipe horizontally to peek. Previous and next buttons work with
                keyboard and touch. A detail crop is the same photo, not another camera angle.
            </span>
        </div>
    );
}

export function PrototypeModal({
    open,
    title,
    onClose,
    children,
}: {
    open: boolean;
    title: string;
    onClose: () => void;
    children: ReactNode;
}) {
    const dialogRef = useRef<HTMLDialogElement>(null);
    const headingId = useId();

    useEffect(() => {
        const dialog = dialogRef.current;
        if (!dialog) {
            return;
        }
        if (open && !dialog.open) {
            dialog.showModal();
        } else if (!open && dialog.open) {
            dialog.close();
        }
    }, [open]);

    return (
        <dialog ref={dialogRef} className="prototype prototype-modal" aria-labelledby={headingId} onClose={onClose}>
            <div className="section-heading">
                <h2 id={headingId}>{title}</h2>
                <button type="button" className="text-button" onClick={() => dialogRef.current?.close()}>
                    Close
                </button>
            </div>
            {children}
        </dialog>
    );
}

export function EditorStepper({
    current,
    steps,
    onSelect,
}: {
    current: number;
    steps: string[];
    onSelect: (step: number) => void;
}) {
    return (
        <ol className="editor-steps">
            {steps.map((label, index) => (
                <li key={label}>
                    <button
                        type="button"
                        aria-current={current === index + 1 ? 'step' : undefined}
                        onClick={() => onSelect(index + 1)}
                    >
                        <span>{index + 1}</span>
                        {label}
                    </button>
                </li>
            ))}
        </ol>
    );
}

export function SearchPanel({
    compact = false,
    extra,
    purpose,
    area,
    kind,
    onPurposeChange,
    onAreaChange,
    onKindChange,
    onSearch,
    onEdit,
}: {
    compact?: boolean;
    extra?: string;
    purpose: Purpose;
    area: string;
    kind: 'all' | 'house' | 'land';
    onPurposeChange: (value: Purpose) => void;
    onAreaChange: (value: string) => void;
    onKindChange: (value: 'all' | 'house' | 'land') => void;
    onSearch: (nextPurpose?: Purpose) => void;
    onEdit?: () => void;
}) {
    const idPrefix = useId();

    function handlePurposeChange(next: Purpose) {
        onPurposeChange(next);
        if (compact) {
            queueMicrotask(() => onSearch(next));
        }
    }

    return (
        <form
            className={compact ? 'search-box discovery-search compact-search' : 'search-box discovery-search'}
            aria-label="Property search"
            onSubmit={(event) => {
                event.preventDefault();
                onSearch();
            }}
        >
            <PurposeSelector value={purpose} onChange={handlePurposeChange} />
            {compact ? (
                <>
                    <button type="button" className="search-summary" onClick={onEdit}>
                        <span>{area || 'Demo City'}</span>
                        <span>
                            {kind === 'all' ? 'Houses & land' : kind === 'land' ? 'Land' : 'Houses'}
                            {extra ? ` · ${extra}` : ''}
                        </span>
                    </button>
                    <Button type="button" className="secondary-button" onClick={onEdit}>
                        Filters &amp; sort
                    </Button>
                </>
            ) : (
                <div className="search-fields">
                    <div>
                        <label htmlFor={`${idPrefix}-area`}>Where are you looking?</label>
                        <input
                            id={`${idPrefix}-area`}
                            value={area}
                            onChange={(event) => onAreaChange(event.target.value)}
                            placeholder="Try Garden District"
                        />
                    </div>
                    <div>
                        <label htmlFor={`${idPrefix}-kind`}>Property type</label>
                        <select
                            id={`${idPrefix}-kind`}
                            value={kind}
                            onChange={(event) => onKindChange(event.target.value as 'all' | 'house' | 'land')}
                        >
                            <option value="all">Houses &amp; land</option>
                            <option value="house">Houses</option>
                            <option value="land">Land</option>
                        </select>
                    </div>
                    <Button type="submit" className="primary-button">
                        Find a space <span aria-hidden="true">↗</span>
                    </Button>
                </div>
            )}
        </form>
    );
}

export function PrototypeListingCard({
    listing,
    selectable = false,
    selected = false,
    highlighted = false,
    onSelect,
    onHighlight,
}: {
    listing: Listing;
    selectable?: boolean;
    selected?: boolean;
    highlighted?: boolean;
    onSelect?: (id: string) => void;
    onHighlight?: (id: string | null) => void;
}) {
    const { go, href, filters } = usePrototype();
    const classes = [
        'space-card',
        `space-${listing.kind}`,
        selected ? 'map-selected' : '',
        highlighted ? 'map-highlighted' : '',
    ]
        .filter(Boolean)
        .join(' ');

    return (
        <article
            id={`space-${listing.id}`}
            data-map-listing={listing.id}
            className={classes}
            onMouseEnter={() => onHighlight?.(listing.id)}
            onMouseLeave={() => onHighlight?.(null)}
            onFocus={() => onHighlight?.(listing.id)}
            onBlur={() => onHighlight?.(null)}
        >
            <PhotoPeek photos={listing.photos} title={listing.title}>
                <span className="photo-label">
                    For {listing.purpose === 'sale' ? 'sale' : 'rent'} · {listing.kind}
                </span>
            </PhotoPeek>
            <a
                id={`space-link-${listing.id}`}
                className="card-copy"
                href={href('detail', { ...filters, listing: listing.id })}
                onClick={(event) => {
                    event.preventDefault();
                    go('detail', { ...filters, listing: listing.id });
                }}
            >
                <p className="price">
                    <PriceDisplay price={listing.price} purpose={listing.purpose} />
                </p>
                <h3>{listing.title}</h3>
                <p className="muted">{listing.area}, Demo City</p>
                <p className="card-facts">
                    {listing.kind === 'house' && (
                        <>
                            {listing.beds} beds <span>·</span> {listing.baths} baths <span>·</span>{' '}
                        </>
                    )}
                    {listing.size} m²
                </p>
            </a>
            <div className="card-actions">
                <button
                    type="button"
                    aria-label={`Enquire about ${listing.title}`}
                    onClick={() => go('enquiry', { ...filters, listing: listing.id })}
                >
                    Enquire <span aria-hidden="true">↗</span>
                </button>
                {selectable ? (
                    <button
                        type="button"
                        aria-label={`Show ${listing.title} on map`}
                        aria-pressed={selected}
                        onClick={() => onSelect?.(listing.id)}
                    >
                        {selected ? 'Selected on map' : 'Show on map'}
                    </button>
                ) : (
                    <span className="small muted">View details above</span>
                )}
            </div>
        </article>
    );
}

const mapPositions: Record<string, { x: number; y: number }> = {
    SS101: { x: 27, y: 33 },
    SS102: { x: 72, y: 30 },
    SS107: { x: 65, y: 70 },
    SS108: { x: 32, y: 59 },
    SS109: { x: 22, y: 79 },
    SS110: { x: 76, y: 49 },
};

function mapPosition(item: Listing, index: number) {
    return (
        mapPositions[item.id] ?? {
            x: 18 + (index % 3) * 27,
            y: 22 + Math.floor(index / 3) * 17,
        }
    );
}

function shortPrice(item: Listing): string {
    return `₦${item.price >= 1_000_000 ? `${(item.price / 1_000_000).toFixed(1)}m` : `${Math.round(item.price / 1_000)}k`}`;
}

export function DiscoveryMap({
    id,
    visible,
    listings,
    selectedId,
    highlightedId,
    onSelect,
    onHighlight,
    onLocate,
}: {
    id?: string;
    visible: boolean;
    listings: Listing[];
    selectedId: string | null;
    highlightedId: string | null;
    onSelect: (id: string) => void;
    onHighlight: (id: string | null) => void;
    onLocate: (id: string) => void;
}) {
    const selectedItem = listings.find((row) => row.id === selectedId);

    return (
        <aside id={id} hidden={!visible} className="discovery-map" aria-label="Illustrative property map">
            <div className="map-heading">
                <h2>A different way to look.</h2>
                <p>Fictional Demo City · Illustrative positions only</p>
            </div>
            <div className="map-canvas">
                <svg viewBox="0 0 640 420" preserveAspectRatio="none" aria-hidden="true">
                    <rect width="640" height="420" fill="#e4edda" />
                    <path d="M0 225 Q150 155 265 240 T640 200" fill="none" stroke="#b7d9d5" strokeWidth="44" />
                    <path d="M0 225 Q150 155 265 240 T640 200" fill="none" stroke="#cce8e1" strokeWidth="25" />
                    <path
                        d="M-20 85L660 140M75 -20L110 440M330 -20L280 440M535 -20L510 440M-20 350L660 320"
                        fill="none"
                        stroke="#fafcf4"
                        strokeWidth="14"
                    />
                    <path
                        d="M-20 85L660 140M75 -20L110 440M330 -20L280 440M535 -20L510 440M-20 350L660 320"
                        fill="none"
                        stroke="#c2d0b8"
                        strokeWidth="1"
                    />
                </svg>
                <span className="map-area area-garden">Garden District</span>
                <span className="map-area area-hill">Hillview</span>
                <span className="map-area area-meadow">Meadow</span>
                {listings.map((item, index) => {
                    const pos = mapPosition(item, index);
                    const pinClass = [
                        'map-pin',
                        selectedId === item.id ? 'selected' : '',
                        highlightedId === item.id ? 'highlighted' : '',
                        item.kind === 'land' ? 'land-pin' : '',
                    ]
                        .filter(Boolean)
                        .join(' ');
                    return (
                        <button
                            key={item.id}
                            id={`map-${item.id}`}
                            data-map-listing={item.id}
                            type="button"
                            className={pinClass}
                            style={{ left: `${pos.x}%`, top: `${pos.y}%` }}
                            aria-label={`Select ${item.title} on illustrative map, ${priceLabel(item)}`}
                            aria-pressed={selectedId === item.id}
                            onClick={() => onSelect(item.id)}
                            onMouseEnter={() => onHighlight(item.id)}
                            onMouseLeave={() => onHighlight(null)}
                            onFocus={() => onHighlight(item.id)}
                            onBlur={() => onHighlight(null)}
                        >
                            {shortPrice(item)}
                            <span className="sr-only">{item.kind}</span>
                        </button>
                    );
                })}
                {listings.length === 0 && <p className="map-empty">No matching sample spaces</p>}
            </div>
            <div className="map-selection" aria-live="polite">
                {selectedItem ? (
                    <>
                        <p className="small">Selected space · {selectedItem.kind}</p>
                        <h3>{selectedItem.title}</h3>
                        <p>{priceLabel(selectedItem)}</p>
                        <button type="button" className="text-button" onClick={() => onLocate(selectedItem.id)}>
                            Show selected space in list
                        </button>
                    </>
                ) : (
                    <p>
                        Select a price marker or use &ldquo;Show on map&rdquo; on a listing. Both views follow the same
                        filters.
                    </p>
                )}
            </div>
            <p className="small map-disclaimer">
                Not a real map, location claim or directions service. No device location is used.
            </p>
        </aside>
    );
}

export function NeighbourhoodDiscovery({
    onExplore,
}: {
    onExplore: (area: string, purpose: Purpose, kind: 'all' | 'land') => void;
}) {
    const { listings, isPublic } = usePrototype();

    const neighbourhoods = useMemo(
        () =>
            [
                {
                    area: 'Garden District',
                    title: 'A little green. A little breathing room.',
                    description: 'Courtyard homes and a garden plot, in our fictional neighbourhood collection.',
                    purpose: 'rent' as const,
                    kind: 'all' as const,
                    photo: photos.courtyard,
                    tone: 'homes',
                },
                {
                    area: 'Hillview',
                    title: 'Room for the whole household.',
                    description: 'Explore the sample family-house collection.',
                    purpose: 'sale' as const,
                    kind: 'all' as const,
                    photo: photos.family,
                    tone: 'homes',
                },
                {
                    area: 'Meadow',
                    title: 'Start with a possibility.',
                    description: 'A fictional corner of Demo City for your land search.',
                    purpose: 'sale' as const,
                    kind: 'land' as const,
                    photo: photos.land,
                    tone: 'land',
                },
            ].map((area) => {
                const matches = listings.filter(
                    (item) => isPublic(item) && item.area === area.area && item.purpose === area.purpose,
                );
                const sorted = [...matches].sort((a, b) => a.price - b.price);
                return {
                    ...area,
                    count: matches.length,
                    lowest: sorted[0],
                };
            }),
        [isPublic, listings],
    );

    return (
        <section className="wrap neighbourhood-discovery">
            <div className="section-heading">
                <h2>Find your kind of neighbourhood.</h2>
                <p className="small muted">
                    A fictional Demo City guide.
                    <br />
                    Facts below describe sample listings only.
                </p>
            </div>
            <div className="neighbourhood-grid">
                {neighbourhoods.map((area) => (
                    <article key={area.area} className={`neighbourhood-card neighbourhood-${area.tone}`}>
                        <img src={area.photo} alt="" loading="lazy" decoding="async" width={1536} height={1024} />
                        <div className="neighbourhood-copy">
                            <p className="neighbourhood-name">{area.area}</p>
                            <h3>{area.title}</h3>
                            <p>{area.description}</p>
                            <dl>
                                <div>
                                    <dt>Sample spaces</dt>
                                    <dd>
                                        {area.count} for {area.purpose}
                                    </dd>
                                </div>
                                {area.lowest && (
                                    <div>
                                        <dt>From</dt>
                                        <dd>{priceLabel(area.lowest)}</dd>
                                    </div>
                                )}
                            </dl>
                            <button type="button" onClick={() => onExplore(area.area, area.purpose, area.kind)}>
                                Explore {area.area} <span aria-hidden="true">↗</span>
                            </button>
                        </div>
                    </article>
                ))}
            </div>
        </section>
    );
}
