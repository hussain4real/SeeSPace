import { useEffect, useRef, useState } from 'react';

export function ListingLink({ url, title }: { url: string; title: string }) {
    const [status, setStatus] = useState('');
    const [fallback, setFallback] = useState('');
    const inputRef = useRef<HTMLInputElement>(null);
    const buttonRef = useRef<HTMLButtonElement>(null);

    useEffect(() => {
        if (fallback) {
            inputRef.current?.focus();
            inputRef.current?.select();
        }
    }, [fallback]);

    const copyLink = async () => {
        setStatus('');
        const absoluteUrl = new URL(url, window.location.origin).href;
        try {
            await navigator.clipboard.writeText(absoluteUrl);
            setFallback('');
            setStatus('Link copied');
        } catch {
            setFallback(absoluteUrl);
            setStatus('Select and copy the link below.');
        }
    };

    const closeFallback = () => {
        setFallback('');
        setStatus('');
        buttonRef.current?.focus();
    };

    return (
        <div className="listing-share">
            <button
                ref={buttonRef}
                type="button"
                className="text-button"
                aria-label={`Copy link to ${title}`}
                onClick={() => void copyLink()}
            >
                Copy link
            </button>
            <span role="status" className="small">
                {status}
            </span>
            {fallback && (
                <div
                    className="share-fallback"
                    onKeyDown={(event) => {
                        if (event.key === 'Escape') {
                            event.stopPropagation();
                            closeFallback();
                        }
                    }}
                >
                    <label>
                        Listing link
                        <input
                            ref={inputRef}
                            value={fallback}
                            readOnly
                            onFocus={(event) => event.currentTarget.select()}
                        />
                    </label>
                    <button type="button" className="text-button" onClick={closeFallback}>
                        Close link
                    </button>
                </div>
            )}
        </div>
    );
}
