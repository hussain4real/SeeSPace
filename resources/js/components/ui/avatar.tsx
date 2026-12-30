import * as AvatarPrimitive from '@radix-ui/react-avatar';
import type { ComponentProps } from 'react';
import { cn } from '@/lib/utils';

type RootProps = ComponentProps<typeof AvatarPrimitive.Root>;
type ImageProps = ComponentProps<typeof AvatarPrimitive.Image>;
type FallbackProps = ComponentProps<typeof AvatarPrimitive.Fallback>;

export function Avatar({ className, ...rest }: RootProps) {
    return (
        <AvatarPrimitive.Root
            className={cn('relative flex size-8 shrink-0 overflow-hidden rounded-full', className)}
            {...rest}
        />
    );
}

export function AvatarImage({ className, ...rest }: ImageProps) {
    return <AvatarPrimitive.Image className={cn('aspect-square size-full object-cover', className)} {...rest} />;
}

export function AvatarFallback({ className, ...rest }: FallbackProps) {
    return (
        <AvatarPrimitive.Fallback
            className={cn(
                'flex size-full items-center justify-center rounded-full bg-muted text-xs font-medium',
                className,
            )}
            {...rest}
        />
    );
}
