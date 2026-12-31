<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue';
import RulesContent from '@/components/RulesContent.vue';
import type { SettingData } from '@/types';

const props = defineProps<{
    open: boolean;
    settings: SettingData[];
}>();

const emit = defineEmits<{
    close: [];
}>();

function handleKey(event: KeyboardEvent) {
    if (event.key === 'Escape' && props.open) {
        emit('close');
    }
}

onMounted(() => window.addEventListener('keydown', handleKey));
onUnmounted(() => window.removeEventListener('keydown', handleKey));
</script>

<template>
    <Teleport to="body">
        <div
            v-if="open"
            class="fixed inset-0 z-[80] flex items-center justify-center bg-black/70 p-3 sm:p-6"
            role="dialog"
            aria-modal="true"
            aria-label="Rules"
            @click.self="emit('close')"
        >
            <div class="flex max-h-[92vh] w-full max-w-4xl flex-col overflow-hidden rounded-2xl border border-white/15 bg-[#0d0c0b] text-gray-100 shadow-[0_24px_80px_rgba(0,0,0,0.65)]">
                <header class="flex shrink-0 items-center justify-between gap-3 border-b border-white/10 px-4 py-3 sm:px-6">
                    <div>
                        <p class="text-[10px] font-medium tracking-[0.18em] text-accent-cyan/75 uppercase">Table reference</p>
                        <h2 class="mt-0.5 text-lg font-semibold text-gray-50">Rules</h2>
                    </div>
                    <button
                        type="button"
                        class="rounded-md border border-white/15 bg-black/30 px-3 py-1.5 text-xs font-medium text-gray-300 transition hover:bg-black/50 hover:text-white"
                        aria-label="Close rules"
                        @click="emit('close')"
                    >
                        Close
                    </button>
                </header>
                <div class="min-h-0 flex-1 overflow-y-auto px-4 py-6 sm:px-6">
                    <RulesContent :settings="settings" embedded />
                </div>
            </div>
        </div>
    </Teleport>
</template>
