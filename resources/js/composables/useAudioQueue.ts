import { ref } from 'vue';

const SILENT_AUDIO_URL =
    'data:audio/wav;base64,UklGRiQAAABXQVZFZm10IBAAAAABAAEARKwAAIhYAQACABAAZGF0YQAAAAA=';

const queue = ref<string[]>([]);
const isPlaying = ref(false);
const playingUrl = ref<string | null>(null);
const muted = ref(false);

let audioElement: HTMLAudioElement | null = null;
const preloaded = new Map<string, string>();
const preloading = new Set<string>();

function preload(url: string) {
    if (!url || preloaded.has(url) || preloading.has(url)) {
        return;
    }
    preloading.add(url);
    fetch(url)
        .then((response) => (response.ok ? response.blob() : null))
        .then((blob) => {
            if (blob) {
                preloaded.set(url, URL.createObjectURL(blob));
            }
        })
        .catch(() => {})
        .finally(() => {
            preloading.delete(url);
        });
}

function takeSource(url: string): { src: string; revoke?: string } {
    const cached = preloaded.get(url);
    if (cached) {
        preloaded.delete(url);
        return { src: cached, revoke: cached };
    }
    return { src: url };
}

function getAudioElement(): HTMLAudioElement {
    if (!audioElement) {
        audioElement = new Audio();
    }
    return audioElement;
}

function stopAudio(): HTMLAudioElement {
    const audio = getAudioElement();
    audio.pause();
    audio.onended = null;
    audio.onerror = null;
    isPlaying.value = false;
    playingUrl.value = null;
    return audio;
}

export function useAudioQueue() {
    function enqueue(url: string) {
        if (!url || muted.value) {
            return;
        }
        queue.value.push(url);
        preload(url);
        if (!isPlaying.value) {
            playNext();
        }
    }

    function playNext() {
        if (isPlaying.value || queue.value.length === 0 || muted.value) {
            return;
        }

        const url = queue.value.shift()!;
        if (queue.value[0]) {
            preload(queue.value[0]);
        }
        const source = takeSource(url);
        const audio = getAudioElement();
        audio.onended = null;
        audio.onerror = null;
        audio.src = source.src;
        isPlaying.value = true;
        playingUrl.value = url;

        let settled = false;
        const finish = () => {
            if (settled) {
                return;
            }
            settled = true;
            isPlaying.value = false;
            if (source.revoke) {
                URL.revokeObjectURL(source.revoke);
            }
            playNext();
        };

        audio.onended = finish;
        audio.onerror = finish;
        audio.play().catch((error: DOMException) => {
            if (error.name === 'NotAllowedError') {
                setTimeout(() => {
                    if (!settled) {
                        audio.play().catch(finish);
                    }
                }, 500);
                return;
            }
            finish();
        });
    }

    function playOne(url: string) {
        if (!url) {
            return;
        }

        const audio = stopAudio();
        const savedQueue = queue.value;
        queue.value = [];
        const source = takeSource(url);
        audio.src = source.src;
        isPlaying.value = true;
        playingUrl.value = url;

        let settled = false;
        const finish = () => {
            if (settled) {
                return;
            }
            settled = true;
            isPlaying.value = false;
            if (source.revoke) {
                URL.revokeObjectURL(source.revoke);
            }
            queue.value = [...savedQueue, ...queue.value];
            playNext();
        };

        audio.onended = finish;
        audio.onerror = finish;
        audio.play().catch(finish);
    }

    function unlock() {
        const audio = getAudioElement();
        audio.src = SILENT_AUDIO_URL;
        audio.volume = 0;
        audio.play()
            .then(() => {
                audio.pause();
                audio.volume = 1;
                audio.src = '';
                if (!isPlaying.value && queue.value.length > 0) {
                    playNext();
                }
            })
            .catch(() => {
                audio.volume = 1;
            });
    }

    function toggleMute() {
        muted.value = !muted.value;
        if (muted.value) {
            queue.value = [];
            stopAudio();
            return;
        }
        unlock();
    }

    function clearQueue() {
        queue.value = [];
        stopAudio();
    }

    function interrupt() {
        queue.value = [];
        stopAudio();
    }

    return {
        enqueue,
        playOne,
        toggleMute,
        unlock,
        clearQueue,
        interrupt,
        muted,
        isPlaying,
        playingUrl,
        queueLength: queue,
    };
}
