type QueryValue = string | number | boolean | null | undefined;
type QueryParams = Record<string, QueryValue>;

function withQuery(path: string, query?: QueryParams): string {
    if (!query) {
        return path;
    }

    const params = new URLSearchParams();

    for (const [key, value] of Object.entries(query)) {
        if (value === undefined || value === null || value === '') {
            continue;
        }
        params.set(key, String(value));
    }

    const qs = params.toString();
    return qs ? `${path}?${qs}` : path;
}

const enc = (value: string | number): string => encodeURIComponent(String(value));

export const home = (): string => '/';

export const marketplaceRoutes = {
    index: (query?: QueryParams): string => withQuery('/listings', query),
    show: (reference: string): string => `/listings/${enc(reference)}`,
    cover: (reference: string, image: string): string => `/listings/${enc(reference)}/cover/${enc(image)}`,
    sitemap: (): string => '/sitemap.xml',
} as const;

export const prototypeRoutes = {
    index: (): string => '/design-prototype',
} as const;

export const authRoutes = {
    login: (query?: { invitation?: string }): string => withQuery('/login', query),
    loginStore: (): string => '/login',
    logout: (): string => '/logout',
    register: (query?: { invitation?: string }): string => withQuery('/register', query),
    registerStore: (): string => '/register',
} as const;

export const passwordRoutes = {
    request: (): string => '/forgot-password',
    email: (): string => '/forgot-password',
    reset: (token: string): string => `/reset-password/${enc(token)}`,
    update: (): string => '/reset-password',
    confirm: (): string => '/confirm-password',
    confirmStore: (): string => '/confirm-password',
} as const;

export const verificationRoutes = {
    notice: (): string => '/email/verify',
    verify: (id: string | number, hash: string): string => `/email/verify/${enc(id)}/${enc(hash)}`,
    send: (): string => '/email/verification-notification',
} as const;

export const twoFactorRoutes = {
    challenge: (): string => '/two-factor-challenge',
    challengeStore: (): string => '/two-factor-challenge',
    enable: (): string => '/settings/two-factor',
    confirm: (): string => '/settings/two-factor/confirm',
    recoveryCodes: (): string => '/settings/two-factor/recovery-codes',
    disable: (): string => '/settings/two-factor',
} as const;

export const dashboardUrl = (teamSlug: string): string => `/teams/${enc(teamSlug)}/dashboard`;

export const invitationRoutes = {
    accept: (code: string): string => `/invitations/${enc(code)}/accept`,
    decline: (code: string): string => `/invitations/${enc(code)}`,
} as const;

export const publisherRoutes = {
    displayName: (): string => '/publisher/display-name',
    displayNameReview: (publisherId: string | number): string => `/publisher/${enc(publisherId)}/display-name/review`,
    storeNameRequest: (): string => '/publisher/name-requests',
    reviewNameRequest: (publisherId: string | number, nameRequestId: string | number): string =>
        `/publisher/${enc(publisherId)}/name-requests/${enc(nameRequestId)}/review`,
    storeAsset: (): string => '/publisher/assets',
    storeListing: (assetId: string | number): string => `/publisher/assets/${enc(assetId)}/listings`,
    showListing: (listingId: string | number): string => `/publisher/listings/${enc(listingId)}`,
    storeRevision: (listingId: string | number): string => `/publisher/listings/${enc(listingId)}/revisions`,
    withdrawListing: (listingId: string | number): string => `/publisher/listings/${enc(listingId)}/publication`,
    revokeMandate: (assetId: string | number, mandateId: string | number): string =>
        `/publisher/assets/${enc(assetId)}/mandates/${enc(mandateId)}`,
} as const;

export const settingsRoutes = {
    index: (): string => '/settings',
    profile: (): string => '/settings/profile',
    updateProfile: (): string => '/settings/profile',
    destroyProfile: (): string => '/settings/profile',
    security: (): string => '/settings/security',
    updatePassword: (): string => '/settings/password',
    appearance: (): string => '/settings/appearance',
} as const;

export const teamRoutes = {
    index: (): string => '/settings/teams',
    store: (): string => '/settings/teams',
    edit: (slug: string): string => `/settings/teams/${enc(slug)}`,
    update: (slug: string): string => `/settings/teams/${enc(slug)}`,
    destroy: (slug: string): string => `/settings/teams/${enc(slug)}`,
    switch: (slug: string): string => `/settings/teams/${enc(slug)}/switch`,
    leave: (slug: string): string => `/settings/teams/${enc(slug)}/leave`,
    updateMember: (slug: string, userId: string | number): string =>
        `/settings/teams/${enc(slug)}/members/${enc(userId)}`,
    removeMember: (slug: string, userId: string | number): string =>
        `/settings/teams/${enc(slug)}/members/${enc(userId)}`,
    storeInvitation: (slug: string): string => `/settings/teams/${enc(slug)}/invitations`,
    destroyInvitation: (slug: string, code: string): string => `/settings/teams/${enc(slug)}/invitations/${enc(code)}`,
} as const;

export const routes = {
    home,
    marketplace: marketplaceRoutes,
    prototype: prototypeRoutes,
    auth: authRoutes,
    password: passwordRoutes,
    verification: verificationRoutes,
    twoFactor: twoFactorRoutes,
    dashboard: dashboardUrl,
    invitations: invitationRoutes,
    publisher: publisherRoutes,
    settings: settingsRoutes,
    teams: teamRoutes,
} as const;
