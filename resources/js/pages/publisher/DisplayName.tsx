import { Head, Link, router, useForm } from '@inertiajs/react';
import { useId, useState } from 'react';
import type { FormEvent } from 'react';
import { InputError } from '@/components/InputError';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { publisherRoutes, settingsRoutes } from '@/lib/routes';

export interface PublisherDisplayNameProps {
    publisherId: number;
    approvedName: string | null;
    pending: { id: number; proposed_name: string } | null;
    review: boolean;
}

export default function PublisherDisplayName({
    publisherId,
    approvedName,
    pending,
    review,
}: PublisherDisplayNameProps) {
    const inputId = useId();
    const helpId = useId();
    const errorId = useId();
    const form = useForm({ proposed_name: '' });
    const [reviewProcessing, setReviewProcessing] = useState(false);
    const [decisionError, setDecisionError] = useState<string | undefined>(undefined);

    function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        form.post(publisherRoutes.storeNameRequest(), {
            preserveScroll: true,
            onSuccess: () => form.reset(),
        });
    }

    function decide(decision: 'approve' | 'reject') {
        if (!pending || reviewProcessing) {
            return;
        }

        setDecisionError(undefined);
        router.post(
            publisherRoutes.reviewNameRequest(publisherId, pending.id),
            { decision },
            {
                preserveScroll: true,
                onStart: () => setReviewProcessing(true),
                onFinish: () => setReviewProcessing(false),
                onError: (errors) => {
                    setDecisionError(errors.decision);
                },
            },
        );
    }

    return (
        <section className="mx-auto w-full max-w-xl space-y-6 p-6">
            <Head title="Publisher display name" />
            <Link
                href={settingsRoutes.profile()}
                className="inline-flex min-h-11 items-center text-sm font-medium text-primary underline underline-offset-4 focus-visible:outline-3 focus-visible:outline-offset-2 focus-visible:outline-[#bd6b27]"
            >
                Back to profile settings
            </Link>

            <header className="space-y-2">
                <h1 className="text-2xl font-semibold tracking-tight">Publisher display name</h1>
                <p className="text-sm text-foreground">
                    Last approved name: <strong>{approvedName || 'No approved name'}</strong>
                </p>
                <p className="text-sm text-muted-foreground">
                    A requested change remains private until its exact request is approved. Your last approved name
                    stays public while review is pending.
                </p>
            </header>

            {pending ? (
                <div className="rounded-lg border border-border bg-card p-4">
                    <h2 className="text-sm font-semibold">Pending request #{pending.id}</h2>
                    <p className="mt-1 break-words text-sm">{pending.proposed_name}</p>
                </div>
            ) : (
                <p className="text-sm text-muted-foreground">No name change is pending.</p>
            )}

            {!review ? (
                <form className="space-y-3" onSubmit={submit}>
                    <div className="space-y-2">
                        <Label htmlFor={inputId}>Requested display name</Label>
                        <p id={helpId} className="text-sm text-muted-foreground">
                            Submitting another request replaces your pending request. It does not change your public
                            name.
                        </p>
                        <Input
                            id={inputId}
                            name="proposed_name"
                            value={form.data.proposed_name}
                            onChange={(event) => form.setData('proposed_name', event.target.value)}
                            required
                            maxLength={160}
                            autoComplete="organization"
                            aria-invalid={Boolean(form.errors.proposed_name)}
                            aria-describedby={form.errors.proposed_name ? `${helpId} ${errorId}` : helpId}
                            className="min-h-12"
                        />
                        <InputError id={errorId} message={form.errors.proposed_name} />
                    </div>
                    <Button type="submit" disabled={form.processing} className="min-h-11">
                        {form.processing ? 'Submitting…' : 'Request review'}
                    </Button>
                </form>
            ) : pending ? (
                <div className="space-y-3">
                    <div className="flex flex-wrap gap-3">
                        <Button
                            type="button"
                            disabled={reviewProcessing}
                            onClick={() => decide('approve')}
                            className="min-h-11"
                        >
                            Approve this exact name
                        </Button>
                        <Button
                            type="button"
                            variant="outline"
                            disabled={reviewProcessing}
                            onClick={() => decide('reject')}
                            className="min-h-11"
                        >
                            Reject request
                        </Button>
                    </div>
                    <InputError message={decisionError} />
                </div>
            ) : (
                <InputError message={decisionError} />
            )}
        </section>
    );
}
