import { AlertCircle } from 'lucide-react';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';

export type AlertErrorProps = {
    errors: string[];
    title?: string;
};

export function AlertError({ errors, title = 'Something went wrong.' }: AlertErrorProps) {
    const uniqueErrors = Array.from(new Set(errors.filter(Boolean)));
    if (uniqueErrors.length === 0) {
        return null;
    }

    return (
        <Alert variant="destructive">
            <AlertCircle aria-hidden="true" />
            <AlertTitle>{title}</AlertTitle>
            <AlertDescription>
                <ul className="list-inside list-disc text-sm">
                    {uniqueErrors.map((error) => (
                        <li key={error}>{error}</li>
                    ))}
                </ul>
            </AlertDescription>
        </Alert>
    );
}
