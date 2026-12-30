<script setup lang="ts">
import { Head, Link } from '@inertiajs/vue3';

const props = defineProps<{
    error: { status: number; message: string };
}>();
</script>

<template>
    <Head :title="`${props.error.status} - ${props.error.message}`" />
    <main class="flex min-h-screen items-center justify-center bg-dark-primary px-6 text-gray-100">
        <div class="text-center">
            <p class="text-sm font-medium text-slate-400">{{ props.error.status }}</p>
            <h1 class="mt-2 text-3xl font-semibold">{{ props.error.message }}</h1>
            <Link href="/" class="btn-brand-solid mt-6 inline-flex">Go home</Link>
        </div>
    </main>
</template>
