<script setup lang="ts">
import { Head, Link, useForm } from '@inertiajs/vue3';
import PublisherNameController from '@/actions/App/Http/Controllers/Marketplace/PublisherNameController';
import { edit as editProfile } from '@/routes/profile';
import InputError from '@/components/InputError.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const props = defineProps<{
    publisherId: number;
    approvedName: string | null;
    pending: { id: number; proposed_name: string } | null;
    review: boolean;
}>();
const form = useForm({ name: '' });
const decision = useForm({ decision: '' });
function submit() {
    form.submit(PublisherNameController.store(), {
        onSuccess: () => form.reset(),
    });
}
function decide(value: 'approve' | 'reject') {
    if (!props.pending) return;
    decision.decision = value;
    decision.submit(
        PublisherNameController.review({
            publisher: props.publisherId,
            nameRequest: props.pending.id,
        }),
    );
}
</script>

<template>
    <section class="mx-auto w-full max-w-xl space-y-6 p-6">
        <Link
            :href="editProfile()"
            class="text-primary underline underline-offset-4"
            >Back to profile settings</Link
        >
        <Head title="Publisher display name" />
        <h1 class="text-2xl font-semibold">Publisher display name</h1>
        <p>
            Last approved name:
            <strong>{{ approvedName || 'No approved name' }}</strong>
        </p>
        <p class="text-muted-foreground">
            A requested change remains private until its exact request is
            approved. Your last approved name stays public while review is
            pending.
        </p>
        <div v-if="pending" class="rounded-lg border p-4">
            <h2 class="font-semibold">Pending request #{{ pending.id }}</h2>
            <p class="break-words">{{ pending.proposed_name }}</p>
        </div>
        <p v-else>No name change is pending.</p>
        <form v-if="!review" class="space-y-3" @submit.prevent="submit">
            <Label for="publisher-name">Requested display name</Label>
            <Input
                id="publisher-name"
                v-model="form.name"
                required
                maxlength="160"
                autocomplete="organization"
            />
            <InputError :message="form.errors.name" />
            <p class="text-sm text-muted-foreground">
                Submitting another request replaces your pending request. It
                does not change your public name.
            </p>
            <Button :disabled="form.processing">Request review</Button>
        </form>
        <div v-else-if="pending" class="flex gap-3">
            <Button :disabled="decision.processing" @click="decide('approve')"
                >Approve this exact name</Button
            >
            <Button
                variant="outline"
                :disabled="decision.processing"
                @click="decide('reject')"
                >Reject request</Button
            >
        </div>
        <InputError v-if="review" :message="decision.errors.decision" />
    </section>
</template>
