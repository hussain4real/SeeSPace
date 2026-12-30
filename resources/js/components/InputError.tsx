import { cn } from '@/lib/utils';

export type InputErrorProps = {
    message?: string;
    id?: string;
    className?: string;
};

export function InputError({ message, id, className }: InputErrorProps) {
    if (!message) {
        return null;
    }

    return (
        <p id={id} role="alert" className={cn('text-sm text-red-600 dark:text-red-400', className)}>
            {message}
        </p>
    );
}
