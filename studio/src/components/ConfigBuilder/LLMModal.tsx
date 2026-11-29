import React, { useState, useEffect } from 'react';
import { ResourceModal, FormField, TextInput, SelectInput, ComboInput, ToggleInput } from './ResourceModal';
import type { LLMConfig } from '../../lib/config-utils';

const LLM_PROVIDERS = [
    { value: 'openai', label: 'OpenAI' },
    { value: 'anthropic', label: 'Anthropic' },
    { value: 'gemini', label: 'Google Gemini' },
    { value: 'ollama', label: 'Ollama' },
];

// Current text models for agents. Users can still type any model id.
// Sources checked 2026-11-29:
// OpenAI https://developers.openai.com/api/docs/models
// Anthropic https://platform.claude.com/docs/en/models/overview
// Gemini https://ai.google.dev/gemini-api/docs/models
// Ollama https://ollama.com/library
const PROVIDER_MODELS: Record<string, Array<{ value: string; label: string }>> = {
    openai: [
        { value: 'gpt-6.2-astra', label: 'GPT-6.2 Astra' },
        { value: 'gpt-6.2-sol', label: 'GPT-6.2 Sol' },
        { value: 'gpt-6.1-terra', label: 'GPT-6.1 Terra' },
        { value: 'gpt-6-luna', label: 'GPT-6 Luna' },
        { value: 'gpt-5.4', label: 'GPT-5.4' },
        { value: 'gpt-5.4-mini', label: 'GPT-5.4 mini' },
    ],
    anthropic: [
        { value: 'claude-opus-5-5', label: 'Claude Opus 5.5' },
        { value: 'claude-fable-5-2', label: 'Claude Fable 5.2' },
        { value: 'claude-sonnet-5-5', label: 'Claude Sonnet 5.5' },
        { value: 'claude-haiku-5-5', label: 'Claude Haiku 5.5' },
    ],
    gemini: [
        { value: 'gemini-4-carbon', label: 'Gemini 4 Carbon' },
        { value: 'gemini-4-neon', label: 'Gemini 4 Neon' },
        { value: 'gemini-4-hydrogen', label: 'Gemini 4 Hydrogen' },
        { value: 'gemini-4-argon', label: 'Gemini 4 Argon' },
        { value: 'gemini-3.8-flash', label: 'Gemini 3.8 Flash' },
        { value: 'gemini-3.6-flash', label: 'Gemini 3.6 Flash' },
        { value: 'gemini-3.5-flash-lite', label: 'Gemini 3.5 Flash-Lite' },
    ],
    ollama: [
        { value: 'qwen3.8', label: 'Qwen 3.8' },
        { value: 'qwen3.5', label: 'Qwen 3.5' },
        { value: 'gemma4', label: 'Gemma 4' },
        { value: 'gemma3', label: 'Gemma 3' },
        { value: 'gpt-oss', label: 'gpt-oss' },
        { value: 'qwen3', label: 'Qwen 3' },
        { value: 'llama4', label: 'Llama 4' },
    ],
};



interface LLMModalProps {
    isOpen: boolean;
    onClose: () => void;
    onSave: (id: string, config: LLMConfig) => void;
    existingIds: string[];
    editId?: string | null;
    editConfig?: LLMConfig | null;
}

export const LLMModal: React.FC<LLMModalProps> = ({
    isOpen,
    onClose,
    onSave,
    existingIds,
    editId,
    editConfig,
}) => {
    const isEditing = !!editId;

    const [id, setId] = useState('');
    const [provider, setProvider] = useState('openai');
    const [model, setModel] = useState('');
    const [apiKey, setApiKey] = useState('');
    const [baseUrl, setBaseUrl] = useState('');
    const [temperatureEnabled, setTemperatureEnabled] = useState(false);
    const [temperature, setTemperature] = useState('');
    const [maxTokens, setMaxTokens] = useState('');
    const [maxToolOutputLength, setMaxToolOutputLength] = useState('');
    const [thinkingEnabled, setThinkingEnabled] = useState(false);
    const [thinkingBudget, setThinkingBudget] = useState('');
    const [showAdvanced, setShowAdvanced] = useState(false);

    // Reset form when modal opens
    useEffect(() => {
        if (isOpen) {
            if (isEditing && editConfig) {
                setId(editId);
                setProvider(editConfig.provider || 'openai');
                setModel(editConfig.model || '');
                setApiKey(editConfig.api_key || '');
                setBaseUrl(editConfig.base_url || '');
                setTemperatureEnabled(
                    editConfig.temperature_enabled ?? editConfig.temperature !== undefined
                );
                setTemperature(editConfig.temperature?.toString() ?? '');
                setMaxTokens(editConfig.max_tokens?.toString() || '');
                setMaxToolOutputLength(editConfig.max_tool_output_length?.toString() || '');
                setThinkingEnabled(editConfig.thinking?.enabled || false);
                setThinkingBudget(editConfig.thinking?.budget_tokens?.toString() || '');
            } else {
                setId('');
                setProvider('openai');
                setModel('');
                setApiKey('');
                setBaseUrl('');
                setTemperatureEnabled(false);
                setTemperature('');
                setMaxTokens('');
                setMaxToolOutputLength('');
                setThinkingEnabled(false);
                setThinkingBudget('');
            }
            setShowAdvanced(false);
        }
    }, [isOpen, isEditing, editId, editConfig]);

    const handleSave = () => {
        const config: LLMConfig = {
            provider: provider as LLMConfig['provider'],
            model: model || undefined,
            api_key: apiKey || undefined,
            base_url: baseUrl || undefined,
            temperature_enabled: temperatureEnabled,
            temperature: temperatureEnabled && temperature !== '' ? parseFloat(temperature) : undefined,
            max_tokens: maxTokens ? parseInt(maxTokens) : undefined,
            max_tool_output_length: maxToolOutputLength ? parseInt(maxToolOutputLength) : undefined,
        };

        // Add thinking config if enabled
        if (thinkingEnabled || thinkingBudget) {
            config.thinking = {
                enabled: thinkingEnabled,
                budget_tokens: thinkingBudget ? parseInt(thinkingBudget) : undefined,
            };
        }

        // Clean undefined values
        Object.keys(config).forEach(key => {
            if (config[key as keyof LLMConfig] === undefined) {
                delete config[key as keyof LLMConfig];
            }
        });

        onSave(id, config);
        onClose();
    };

    const isValid = id && provider && !(!isEditing && existingIds.includes(id));
    const supportsThinking = ['anthropic', 'openai', 'gemini', 'ollama'].includes(provider);

    return (
        <ResourceModal
            isOpen={isOpen}
            onClose={onClose}
            title={isEditing ? `Edit LLM: ${editId}` : 'Add LLM'}
            onSave={handleSave}
            saveDisabled={!isValid}
        >
            <FormField label="ID" required hint="Unique identifier for this LLM">
                <TextInput
                    value={id}
                    onChange={setId}
                    placeholder="e.g., default, fast, reasoning"
                />
                {!isEditing && existingIds.includes(id) && (
                    <p className="mt-1 text-xs text-red-400">ID already exists</p>
                )}
            </FormField>

            <FormField label="Provider" required>
                <SelectInput
                    value={provider}
                    onChange={(v) => {
                        setProvider(v);
                        setModel(''); // Reset model when provider changes
                    }}
                    options={LLM_PROVIDERS}
                />
            </FormField>

            <FormField label="Model" hint="Select a model or type any custom model name">
                <ComboInput
                    value={model}
                    onChange={setModel}
                    options={PROVIDER_MODELS[provider] || []}
                    placeholder="e.g., gpt-6.2-sol, claude-sonnet-5-5"
                />
            </FormField>

            <FormField label="API Key" hint="Use ${ENV_VAR} for environment variables">
                <TextInput
                    value={apiKey}
                    onChange={setApiKey}
                    placeholder="e.g., ${OPENAI_API_KEY}"
                    type="password"
                />
            </FormField>

            <button
                type="button"
                onClick={() => setShowAdvanced(!showAdvanced)}
                className="text-sm text-gray-400 hover:text-white transition-colors"
            >
                {showAdvanced ? '▼ Hide advanced' : '▶ Show advanced'}
            </button>

            {showAdvanced && (
                <>
                    <FormField label="Base URL" hint="Custom API endpoint (leave empty for default)">
                        <TextInput
                            value={baseUrl}
                            onChange={setBaseUrl}
                            placeholder="e.g., http://localhost:11434"
                        />
                    </FormField>

                    <div className="space-y-3">
                        <ToggleInput
                            checked={temperatureEnabled}
                            onChange={setTemperatureEnabled}
                            label="Send temperature"
                        />
                        {temperatureEnabled && (
                            <FormField label="Temperature" hint="0.0 to 2.0. Leave empty to use 0.7.">
                                <TextInput
                                    value={temperature}
                                    onChange={setTemperature}
                                    placeholder="e.g., 0.7"
                                    type="number"
                                />
                            </FormField>
                        )}
                    </div>

                    <FormField label="Max Tokens" hint="Maximum response length">
                        <TextInput
                            value={maxTokens}
                            onChange={setMaxTokens}
                            placeholder="e.g., 4096"
                            type="number"
                        />
                    </FormField>

                    <FormField label="Max Tool Output Length" hint="Truncate tool outputs (0 = unlimited)">
                        <TextInput
                            value={maxToolOutputLength}
                            onChange={setMaxToolOutputLength}
                            placeholder="e.g., 10000"
                            type="number"
                        />
                    </FormField>

                    {supportsThinking && (
                        <div className="space-y-3 p-3 bg-white/5 rounded-lg">
                            <div className="text-xs font-medium text-gray-500 uppercase tracking-wider">Extended Thinking</div>
                            <ToggleInput
                                checked={thinkingEnabled}
                                onChange={setThinkingEnabled}
                                label="Enable Extended Thinking"
                            />
                            {thinkingEnabled && (
                                <FormField label="Thinking Budget" hint="Token budget for thinking">
                                    <TextInput
                                        value={thinkingBudget}
                                        onChange={setThinkingBudget}
                                        placeholder="e.g., 1024"
                                        type="number"
                                    />
                                </FormField>
                            )}
                        </div>
                    )}
                </>
            )}
        </ResourceModal>
    );
};
