const providerLabels: Record<string, string> = {
    openai: 'OpenAI',
    anthropic: 'Anthropic',
    gemini: 'Gemini',
};

const providerColors: Record<string, string> = {
    openai: 'text-emerald-400/80',
    anthropic: 'text-orange-400/80',
    gemini: 'text-accent-blue/80',
};

export function providerLabel(provider: string): string {
    return providerLabels[provider] ?? provider;
}

export function providerColor(provider: string): string {
    return providerColors[provider] ?? 'text-slate-500';
}

function titleWord(word: string): string {
    if (/^\d/.test(word)) {
        return word;
    }

    return word.charAt(0).toUpperCase() + word.slice(1);
}

export function modelLabel(provider: string, model: string): string {
    if (!model) {
        return providerLabel(provider);
    }

    if (model.startsWith('gpt-')) {
        return `GPT-${model.slice(4).split('-').map(titleWord).join(' ')}`;
    }
    if (model.startsWith('claude-')) {
        return `Claude ${model.slice(7).replace(/-20\d{6}$/, '').split('-').map(titleWord).join(' ')}`;
    }
    if (model.startsWith('gemini-')) {
        return `Gemini ${model.slice(7).split('-').map(titleWord).join(' ')}`;
    }

    return model;
}
