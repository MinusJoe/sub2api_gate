-- A fresh database runs 245_openai_bps_platform.sql after upstream 243.
-- Restore the combined whitelist after that historical migration.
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
