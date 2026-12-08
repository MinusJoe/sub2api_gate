-- Widen the monitor provider constraints before the upstream 243 migration
-- validates its whitelist against existing OpenAI BPS rows. Upstream 243
-- recognizes the Ollama Cloud entry and skips rebuilding these constraints.
ALTER TABLE channel_monitors
    DROP CONSTRAINT IF EXISTS channel_monitors_provider_check,
    ADD CONSTRAINT channel_monitors_provider_check
    CHECK (provider IN ('openai', 'anthropic', 'gemini', 'grok',
                        'antigravity', 'kimi', 'zhipu', 'deepseek', 'minimax',
                        'opencode_go', 'ollama_cloud', 'openai_bps'));

ALTER TABLE channel_monitor_request_templates
    DROP CONSTRAINT IF EXISTS channel_monitor_request_templates_provider_check,
    ADD CONSTRAINT channel_monitor_request_templates_provider_check
    CHECK (provider IN ('openai', 'anthropic', 'gemini', 'grok',
                        'antigravity', 'kimi', 'zhipu', 'deepseek', 'minimax',
                        'opencode_go', 'ollama_cloud', 'openai_bps'));
