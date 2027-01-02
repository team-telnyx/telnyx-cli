// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestAIAssistantsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "create",
			"--instructions", "instructions",
			"--name", "name",
			"--a2a-agent", "{name: billing_agent, url: https://agents.example.com, async: true, headers: [{name: X-Api-Key, value: '{{#integration_secret}}my_agent_api_key{{/integration_secret}}'}], messages: [{content: x, type: request_start, timing_ms: 100}], poll_interval_ms: 500, timeout_ms: 30000}",
			"--avatar-settings", "{avatar_id: elena, model: foxtrot-1, provider: telnyx, background_color: '#1F1F1F', background_id: office}",
			"--conversation-flow", "{nodes: [{id: n_intake, instructions: Greet the caller and ask what they're calling about., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: replace, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Intake, position: {x: 120, 'y': 80}, shared_tool_ids: [tool-faq-kb], tools_mode: replace, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}, {id: n_billing, instructions: Focus on billing questions. Look up the caller's latest invoice with the billing tool before answering., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: append, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Billing, position: {x: 420, 'y': 80}, shared_tool_ids: [tool-billing-lookup], tools_mode: append, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}], start_node_id: n_intake, edges: [{id: e_intake_to_billing, condition: {prompt: The caller is asking about a bill or charge., type: llm}, start_node_id: n_intake, target: {node_id: n_billing, type: node}}, {id: e_intake_to_escalation_assistant, condition: {prompt: The caller has explicitly asked for a human., type: llm}, start_node_id: n_intake, target: {assistant_id: assistant-human-handoff, type: assistant, position: {x: 600, 'y': 80}, voice_mode: distinct}}]}",
			"--delegation-settings", "{enabled: true, external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions: instructions, llm_api_key_ref: llm_api_key_ref, mode: telnyx, model: model, speak_results: true}",
			"--description", "description",
			"--dynamic-variables", "{foo: bar}",
			"--dynamic-variables-webhook-timeout-ms", "1",
			"--dynamic-variables-webhook-url", "dynamic_variables_webhook_url",
			"--enabled-feature", "telephony",
			"--external-llm", "{base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}",
			"--fallback-config", "{external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, llm_api_key_ref: llm_api_key_ref, model: model}",
			"--greeting", "greeting",
			"--insight-settings", "{insight_group_id: insight_group_id, model: zai-org/GLM-5.3-Flash}",
			"--integration", "{integration_id: integration_id, allowed_list: [string]}",
			"--interruption-settings", "{disable_greeting_interruption: true, enable: true, interrupt_prediction_threshold: 0, start_speaking_plan: {transcription_endpointing_plan: {on_no_punctuation_seconds: 0, on_number_seconds: 0, on_punctuation_seconds: 0}, wait_seconds: 0}}",
			"--llm-api-key-ref", "llm_api_key_ref",
			"--mcp-server", "{id: id, allowed_tools: [string]}",
			"--messaging-settings", "{conversation_inactivity_minutes: 1, default_messaging_profile_id: default_messaging_profile_id, delivery_status_webhook_url: delivery_status_webhook_url}",
			"--model", "model",
			"--observability-settings", "{host: host, prompt_label: prompt_label, prompt_name: prompt_name, prompt_sync: enabled, prompt_version: 1, public_key_ref: public_key_ref, secret_key_ref: secret_key_ref, status: enabled}",
			"--post-conversation-settings", "{enabled: true}",
			"--privacy-settings", "{data_retention: true, in_transit_data_locality: true, pii_redaction: disabled}",
			"--tag", "string",
			"--telephony-settings", "{conversation_ended_full_history: true, default_texml_app_id: default_texml_app_id, disable_dtmf: true, fallback_destination: fallback_destination, greeting_delay_ms: 0, noise_suppression: aicoustics, noise_suppression_config: {attenuation_limit: 0, enhancement_level: 0, family: quail, mode: advanced, size: vf}, recording_settings: {channels: single, enabled: true, format: wav, redaction: [pci, pii], stop_on_conversation_end: true}, send_conversation_message_events: true, send_message_history_updates: true, supports_unauthenticated_web_calls: true, time_limit_secs: 30, user_idle_reply_secs: 0, user_idle_timeout_secs: 10, voicemail_detection: {on_voicemail_detected: {action: stop_assistant, voicemail_message: {message: message, prompt: prompt, type: prompt}}}}",
			"--tool-id", "string",
			"--tool", "{function: {name: name, description: description, parameters: {foo: bar}}, type: function}",
			"--transcription", "{api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}",
			"--voice-settings", "{voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}",
			"--websocket-settings", "{auth_ref: auth_ref, enabled: true, url: url}",
			"--widget-settings", "{agent_thinking_text: agent_thinking_text, audio_visualizer_config: {color: verdant, preset: preset}, default_state: expanded, give_feedback_url: give_feedback_url, logo_icon_url: logo_icon_url, position: fixed, report_issue_url: report_issue_url, speak_to_interrupt_text: speak_to_interrupt_text, start_call_text: start_call_text, theme: light, view_history_url: view_history_url}",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(aiAssistantsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "create",
			"--instructions", "instructions",
			"--name", "name",
			"--a2a-agent.name", "billing_agent",
			"--a2a-agent.url", "https://agents.example.com",
			"--a2a-agent.async=true",
			"--a2a-agent.headers", "[{name: X-Api-Key, value: '{{#integration_secret}}my_agent_api_key{{/integration_secret}}'}]",
			"--a2a-agent.messages", "[{content: x, type: request_start, timing_ms: 100}]",
			"--a2a-agent.poll-interval-ms", "500",
			"--a2a-agent.timeout-ms", "30000",
			"--avatar-settings.avatar-id", "elena",
			"--avatar-settings.model", "foxtrot-1",
			"--avatar-settings.provider", "telnyx",
			"--avatar-settings.background-color", "#1F1F1F",
			"--avatar-settings.background-id", "office",
			"--conversation-flow.nodes", "[{id: n_intake, instructions: Greet the caller and ask what they're calling about., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: replace, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Intake, position: {x: 120, 'y': 80}, shared_tool_ids: [tool-faq-kb], tools_mode: replace, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}, {id: n_billing, instructions: Focus on billing questions. Look up the caller's latest invoice with the billing tool before answering., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: append, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Billing, position: {x: 420, 'y': 80}, shared_tool_ids: [tool-billing-lookup], tools_mode: append, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}]",
			"--conversation-flow.start-node-id", "n_intake",
			"--conversation-flow.edges", "[{id: e_intake_to_billing, condition: {prompt: The caller is asking about a bill or charge., type: llm}, start_node_id: n_intake, target: {node_id: n_billing, type: node}}, {id: e_intake_to_escalation_assistant, condition: {prompt: The caller has explicitly asked for a human., type: llm}, start_node_id: n_intake, target: {assistant_id: assistant-human-handoff, type: assistant, position: {x: 600, 'y': 80}, voice_mode: distinct}}]",
			"--delegation-settings.enabled=true",
			"--delegation-settings.external-llm", "{base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}",
			"--delegation-settings.instructions", "instructions",
			"--delegation-settings.llm-api-key-ref", "llm_api_key_ref",
			"--delegation-settings.mode", "telnyx",
			"--delegation-settings.model", "model",
			"--delegation-settings.speak-results=true",
			"--description", "description",
			"--dynamic-variables", "{foo: bar}",
			"--dynamic-variables-webhook-timeout-ms", "1",
			"--dynamic-variables-webhook-url", "dynamic_variables_webhook_url",
			"--enabled-feature", "telephony",
			"--external-llm.base-url", "base_url",
			"--external-llm.model", "model",
			"--external-llm.authentication-method", "token",
			"--external-llm.certificate-ref", "certificate_ref",
			"--external-llm.extra-headers", "{foo: '>Q0]'}",
			"--external-llm.forward-metadata=true",
			"--external-llm.llm-api-key-ref", "llm_api_key_ref",
			"--external-llm.token-retrieval-url", "token_retrieval_url",
			"--fallback-config.external-llm", "{base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}",
			"--fallback-config.llm-api-key-ref", "llm_api_key_ref",
			"--fallback-config.model", "model",
			"--greeting", "greeting",
			"--insight-settings.insight-group-id", "insight_group_id",
			"--insight-settings.model", "zai-org/GLM-5.3-Flash",
			"--integration.integration-id", "integration_id",
			"--integration.allowed-list", "[string]",
			"--interruption-settings.disable-greeting-interruption=true",
			"--interruption-settings.enable=true",
			"--interruption-settings.interrupt-prediction-threshold", "0",
			"--interruption-settings.start-speaking-plan", "{transcription_endpointing_plan: {on_no_punctuation_seconds: 0, on_number_seconds: 0, on_punctuation_seconds: 0}, wait_seconds: 0}",
			"--llm-api-key-ref", "llm_api_key_ref",
			"--mcp-server.id", "id",
			"--mcp-server.allowed-tools", "[string]",
			"--messaging-settings.conversation-inactivity-minutes", "1",
			"--messaging-settings.default-messaging-profile-id", "default_messaging_profile_id",
			"--messaging-settings.delivery-status-webhook-url", "delivery_status_webhook_url",
			"--model", "model",
			"--observability-settings.host", "host",
			"--observability-settings.prompt-label", "prompt_label",
			"--observability-settings.prompt-name", "prompt_name",
			"--observability-settings.prompt-sync", "enabled",
			"--observability-settings.prompt-version", "1",
			"--observability-settings.public-key-ref", "public_key_ref",
			"--observability-settings.secret-key-ref", "secret_key_ref",
			"--observability-settings.status", "enabled",
			"--post-conversation-settings.enabled=true",
			"--privacy-settings.data-retention=true",
			"--privacy-settings.in-transit-data-locality=true",
			"--privacy-settings.pii-redaction", "disabled",
			"--tag", "string",
			"--telephony-settings.conversation-ended-full-history=true",
			"--telephony-settings.default-texml-app-id", "default_texml_app_id",
			"--telephony-settings.disable-dtmf=true",
			"--telephony-settings.fallback-destination", "fallback_destination",
			"--telephony-settings.greeting-delay-ms", "0",
			"--telephony-settings.noise-suppression", "aicoustics",
			"--telephony-settings.noise-suppression-config", "{attenuation_limit: 0, enhancement_level: 0, family: quail, mode: advanced, size: vf}",
			"--telephony-settings.recording-settings", "{channels: single, enabled: true, format: wav, redaction: [pci, pii], stop_on_conversation_end: true}",
			"--telephony-settings.send-conversation-message-events=true",
			"--telephony-settings.send-message-history-updates=true",
			"--telephony-settings.supports-unauthenticated-web-calls=true",
			"--telephony-settings.time-limit-secs", "30",
			"--telephony-settings.user-idle-reply-secs", "0",
			"--telephony-settings.user-idle-timeout-secs", "10",
			"--telephony-settings.voicemail-detection", "{on_voicemail_detected: {action: stop_assistant, voicemail_message: {message: message, prompt: prompt, type: prompt}}}",
			"--tool-id", "string",
			"--tool", "{function: {name: name, description: description, parameters: {foo: bar}}, type: function}",
			"--transcription.api-key-ref", "api_key_ref",
			"--transcription.challenger", "{model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}",
			"--transcription.fallback-models", "[{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}]",
			"--transcription.language", "language",
			"--transcription.model", "deepgram/flux",
			"--transcription.region", "region",
			"--transcription.settings", "{context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}",
			"--voice-settings.voice", "voice",
			"--voice-settings.api-key-ref", "api_key_ref",
			"--voice-settings.background-audio", "{type: predefined_media, value: silence, volume: 0.1}",
			"--voice-settings.expressive-mode=true",
			"--voice-settings.language", "language",
			"--voice-settings.language-boost", "auto",
			"--voice-settings.language-voices", "[{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}]",
			"--voice-settings.similarity-boost", "0",
			"--voice-settings.style", "0",
			"--voice-settings.temperature", "0",
			"--voice-settings.tool-call-audio", "{type: predefined_media, value: typing, volume: 0.5}",
			"--voice-settings.use-speaker-boost=true",
			"--voice-settings.voice-speed", "0",
			"--websocket-settings.auth-ref", "auth_ref",
			"--websocket-settings.enabled=true",
			"--websocket-settings.url", "url",
			"--widget-settings.agent-thinking-text", "agent_thinking_text",
			"--widget-settings.audio-visualizer-config", "{color: verdant, preset: preset}",
			"--widget-settings.default-state", "expanded",
			"--widget-settings.give-feedback-url", "give_feedback_url",
			"--widget-settings.logo-icon-url", "logo_icon_url",
			"--widget-settings.position", "fixed",
			"--widget-settings.report-issue-url", "report_issue_url",
			"--widget-settings.speak-to-interrupt-text", "speak_to_interrupt_text",
			"--widget-settings.start-call-text", "start_call_text",
			"--widget-settings.theme", "light",
			"--widget-settings.view-history-url", "view_history_url",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"instructions: instructions\n" +
			"name: name\n" +
			"a2a_agents:\n" +
			"  - name: billing_agent\n" +
			"    url: https://agents.example.com\n" +
			"    async: true\n" +
			"    headers:\n" +
			"      - name: X-Api-Key\n" +
			"        value: '{{#integration_secret}}my_agent_api_key{{/integration_secret}}'\n" +
			"    messages:\n" +
			"      - content: x\n" +
			"        type: request_start\n" +
			"        timing_ms: 100\n" +
			"    poll_interval_ms: 500\n" +
			"    timeout_ms: 30000\n" +
			"avatar_settings:\n" +
			"  avatar_id: elena\n" +
			"  model: foxtrot-1\n" +
			"  provider: telnyx\n" +
			"  background_color: '#1F1F1F'\n" +
			"  background_id: office\n" +
			"conversation_flow:\n" +
			"  nodes:\n" +
			"    - id: n_intake\n" +
			"      instructions: Greet the caller and ask what they're calling about.\n" +
			"      external_llm:\n" +
			"        base_url: base_url\n" +
			"        model: model\n" +
			"        authentication_method: token\n" +
			"        certificate_ref: certificate_ref\n" +
			"        extra_headers:\n" +
			"          foo: '>Q0]'\n" +
			"        forward_metadata: true\n" +
			"        llm_api_key_ref: llm_api_key_ref\n" +
			"        token_retrieval_url: token_retrieval_url\n" +
			"      instructions_mode: replace\n" +
			"      llm_api_key_ref: my-key-ref\n" +
			"      model: moonshotai/Kimi-K2.6\n" +
			"      name: Intake\n" +
			"      position:\n" +
			"        x: 120\n" +
			"        'y': 80\n" +
			"      shared_tool_ids:\n" +
			"        - tool-faq-kb\n" +
			"      tools_mode: replace\n" +
			"      transcription:\n" +
			"        api_key_ref: api_key_ref\n" +
			"        challenger:\n" +
			"          model: deepgram/nova-3\n" +
			"          language: en\n" +
			"          rule: best_turn\n" +
			"          settings:\n" +
			"            context: context\n" +
			"            eager_eot_threshold: 0.3\n" +
			"            enable_endpoint_detection: true\n" +
			"            end_of_turn_confidence_threshold: 0\n" +
			"            eot_threshold: 0.5\n" +
			"            eot_timeout_ms: 500\n" +
			"            interim_results: true\n" +
			"            keyterm: keyterm\n" +
			"            language_hints:\n" +
			"              - string\n" +
			"            max_endpoint_delay_ms: 500\n" +
			"            max_turn_silence: 100\n" +
			"            min_turn_silence: 100\n" +
			"            numerals: true\n" +
			"            prompt: prompt\n" +
			"            remove_disfluencies: true\n" +
			"            smart_format: true\n" +
			"        fallback_models:\n" +
			"          - model: deepgram/nova-3\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: context\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: Telnyx,VoIP,SIP\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"          - model: soniox/stt-rt-v5\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: Telnyx,VoIP,SIP\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: keyterm\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"        language: language\n" +
			"        model: deepgram/flux\n" +
			"        region: region\n" +
			"        settings:\n" +
			"          context: context\n" +
			"          eager_eot_threshold: 0.3\n" +
			"          enable_endpoint_detection: true\n" +
			"          end_of_turn_confidence_threshold: 0\n" +
			"          eot_threshold: 0.5\n" +
			"          eot_timeout_ms: 500\n" +
			"          interim_results: true\n" +
			"          keyterm: keyterm\n" +
			"          language_hints:\n" +
			"            - string\n" +
			"          max_endpoint_delay_ms: 500\n" +
			"          max_turn_silence: 100\n" +
			"          min_turn_silence: 100\n" +
			"          numerals: true\n" +
			"          prompt: prompt\n" +
			"          remove_disfluencies: true\n" +
			"          smart_format: true\n" +
			"      type: prompt\n" +
			"      voice_settings:\n" +
			"        voice: voice\n" +
			"        api_key_ref: api_key_ref\n" +
			"        background_audio:\n" +
			"          type: predefined_media\n" +
			"          value: silence\n" +
			"          volume: 0.1\n" +
			"        expressive_mode: true\n" +
			"        language: language\n" +
			"        language_boost: auto\n" +
			"        language_voices:\n" +
			"          - language: se\n" +
			"            voice: voice\n" +
			"            api_key_ref: api_key_ref\n" +
			"            expressive_mode: true\n" +
			"            language_boost: auto\n" +
			"            region: global\n" +
			"            repetition_penalty: 1\n" +
			"            similarity_boost: 0\n" +
			"            style: 0\n" +
			"            temperature: 0\n" +
			"            top_p: 1\n" +
			"            use_speaker_boost: true\n" +
			"            voice_speed: 1\n" +
			"        similarity_boost: 0\n" +
			"        style: 0\n" +
			"        temperature: 0\n" +
			"        tool_call_audio:\n" +
			"          type: predefined_media\n" +
			"          value: typing\n" +
			"          volume: 0.5\n" +
			"        use_speaker_boost: true\n" +
			"        voice_speed: 0\n" +
			"    - id: n_billing\n" +
			"      instructions: >-\n" +
			"        Focus on billing questions. Look up the caller's latest invoice with the\n" +
			"        billing tool before answering.\n" +
			"      external_llm:\n" +
			"        base_url: base_url\n" +
			"        model: model\n" +
			"        authentication_method: token\n" +
			"        certificate_ref: certificate_ref\n" +
			"        extra_headers:\n" +
			"          foo: '>Q0]'\n" +
			"        forward_metadata: true\n" +
			"        llm_api_key_ref: llm_api_key_ref\n" +
			"        token_retrieval_url: token_retrieval_url\n" +
			"      instructions_mode: append\n" +
			"      llm_api_key_ref: my-key-ref\n" +
			"      model: moonshotai/Kimi-K2.6\n" +
			"      name: Billing\n" +
			"      position:\n" +
			"        x: 420\n" +
			"        'y': 80\n" +
			"      shared_tool_ids:\n" +
			"        - tool-billing-lookup\n" +
			"      tools_mode: append\n" +
			"      transcription:\n" +
			"        api_key_ref: api_key_ref\n" +
			"        challenger:\n" +
			"          model: deepgram/nova-3\n" +
			"          language: en\n" +
			"          rule: best_turn\n" +
			"          settings:\n" +
			"            context: context\n" +
			"            eager_eot_threshold: 0.3\n" +
			"            enable_endpoint_detection: true\n" +
			"            end_of_turn_confidence_threshold: 0\n" +
			"            eot_threshold: 0.5\n" +
			"            eot_timeout_ms: 500\n" +
			"            interim_results: true\n" +
			"            keyterm: keyterm\n" +
			"            language_hints:\n" +
			"              - string\n" +
			"            max_endpoint_delay_ms: 500\n" +
			"            max_turn_silence: 100\n" +
			"            min_turn_silence: 100\n" +
			"            numerals: true\n" +
			"            prompt: prompt\n" +
			"            remove_disfluencies: true\n" +
			"            smart_format: true\n" +
			"        fallback_models:\n" +
			"          - model: deepgram/nova-3\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: context\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: Telnyx,VoIP,SIP\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"          - model: soniox/stt-rt-v5\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: Telnyx,VoIP,SIP\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: keyterm\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"        language: language\n" +
			"        model: deepgram/flux\n" +
			"        region: region\n" +
			"        settings:\n" +
			"          context: context\n" +
			"          eager_eot_threshold: 0.3\n" +
			"          enable_endpoint_detection: true\n" +
			"          end_of_turn_confidence_threshold: 0\n" +
			"          eot_threshold: 0.5\n" +
			"          eot_timeout_ms: 500\n" +
			"          interim_results: true\n" +
			"          keyterm: keyterm\n" +
			"          language_hints:\n" +
			"            - string\n" +
			"          max_endpoint_delay_ms: 500\n" +
			"          max_turn_silence: 100\n" +
			"          min_turn_silence: 100\n" +
			"          numerals: true\n" +
			"          prompt: prompt\n" +
			"          remove_disfluencies: true\n" +
			"          smart_format: true\n" +
			"      type: prompt\n" +
			"      voice_settings:\n" +
			"        voice: voice\n" +
			"        api_key_ref: api_key_ref\n" +
			"        background_audio:\n" +
			"          type: predefined_media\n" +
			"          value: silence\n" +
			"          volume: 0.1\n" +
			"        expressive_mode: true\n" +
			"        language: language\n" +
			"        language_boost: auto\n" +
			"        language_voices:\n" +
			"          - language: se\n" +
			"            voice: voice\n" +
			"            api_key_ref: api_key_ref\n" +
			"            expressive_mode: true\n" +
			"            language_boost: auto\n" +
			"            region: global\n" +
			"            repetition_penalty: 1\n" +
			"            similarity_boost: 0\n" +
			"            style: 0\n" +
			"            temperature: 0\n" +
			"            top_p: 1\n" +
			"            use_speaker_boost: true\n" +
			"            voice_speed: 1\n" +
			"        similarity_boost: 0\n" +
			"        style: 0\n" +
			"        temperature: 0\n" +
			"        tool_call_audio:\n" +
			"          type: predefined_media\n" +
			"          value: typing\n" +
			"          volume: 0.5\n" +
			"        use_speaker_boost: true\n" +
			"        voice_speed: 0\n" +
			"  start_node_id: n_intake\n" +
			"  edges:\n" +
			"    - id: e_intake_to_billing\n" +
			"      condition:\n" +
			"        prompt: The caller is asking about a bill or charge.\n" +
			"        type: llm\n" +
			"      start_node_id: n_intake\n" +
			"      target:\n" +
			"        node_id: n_billing\n" +
			"        type: node\n" +
			"    - id: e_intake_to_escalation_assistant\n" +
			"      condition:\n" +
			"        prompt: The caller has explicitly asked for a human.\n" +
			"        type: llm\n" +
			"      start_node_id: n_intake\n" +
			"      target:\n" +
			"        assistant_id: assistant-human-handoff\n" +
			"        type: assistant\n" +
			"        position:\n" +
			"          x: 600\n" +
			"          'y': 80\n" +
			"        voice_mode: distinct\n" +
			"delegation_settings:\n" +
			"  enabled: true\n" +
			"  external_llm:\n" +
			"    base_url: base_url\n" +
			"    model: model\n" +
			"    authentication_method: token\n" +
			"    certificate_ref: certificate_ref\n" +
			"    extra_headers:\n" +
			"      foo: '>Q0]'\n" +
			"    forward_metadata: true\n" +
			"    llm_api_key_ref: llm_api_key_ref\n" +
			"    token_retrieval_url: token_retrieval_url\n" +
			"  instructions: instructions\n" +
			"  llm_api_key_ref: llm_api_key_ref\n" +
			"  mode: telnyx\n" +
			"  model: model\n" +
			"  speak_results: true\n" +
			"description: description\n" +
			"dynamic_variables:\n" +
			"  foo: bar\n" +
			"dynamic_variables_webhook_timeout_ms: 1\n" +
			"dynamic_variables_webhook_url: dynamic_variables_webhook_url\n" +
			"enabled_features:\n" +
			"  - telephony\n" +
			"external_llm:\n" +
			"  base_url: base_url\n" +
			"  model: model\n" +
			"  authentication_method: token\n" +
			"  certificate_ref: certificate_ref\n" +
			"  extra_headers:\n" +
			"    foo: '>Q0]'\n" +
			"  forward_metadata: true\n" +
			"  llm_api_key_ref: llm_api_key_ref\n" +
			"  token_retrieval_url: token_retrieval_url\n" +
			"fallback_config:\n" +
			"  external_llm:\n" +
			"    base_url: base_url\n" +
			"    model: model\n" +
			"    authentication_method: token\n" +
			"    certificate_ref: certificate_ref\n" +
			"    extra_headers:\n" +
			"      foo: '>Q0]'\n" +
			"    forward_metadata: true\n" +
			"    llm_api_key_ref: llm_api_key_ref\n" +
			"    token_retrieval_url: token_retrieval_url\n" +
			"  llm_api_key_ref: llm_api_key_ref\n" +
			"  model: model\n" +
			"greeting: greeting\n" +
			"insight_settings:\n" +
			"  insight_group_id: insight_group_id\n" +
			"  model: zai-org/GLM-5.3-Flash\n" +
			"integrations:\n" +
			"  - integration_id: integration_id\n" +
			"    allowed_list:\n" +
			"      - string\n" +
			"interruption_settings:\n" +
			"  disable_greeting_interruption: true\n" +
			"  enable: true\n" +
			"  interrupt_prediction_threshold: 0\n" +
			"  start_speaking_plan:\n" +
			"    transcription_endpointing_plan:\n" +
			"      on_no_punctuation_seconds: 0\n" +
			"      on_number_seconds: 0\n" +
			"      on_punctuation_seconds: 0\n" +
			"    wait_seconds: 0\n" +
			"llm_api_key_ref: llm_api_key_ref\n" +
			"mcp_servers:\n" +
			"  - id: id\n" +
			"    allowed_tools:\n" +
			"      - string\n" +
			"messaging_settings:\n" +
			"  conversation_inactivity_minutes: 1\n" +
			"  default_messaging_profile_id: default_messaging_profile_id\n" +
			"  delivery_status_webhook_url: delivery_status_webhook_url\n" +
			"model: model\n" +
			"observability_settings:\n" +
			"  host: host\n" +
			"  prompt_label: prompt_label\n" +
			"  prompt_name: prompt_name\n" +
			"  prompt_sync: enabled\n" +
			"  prompt_version: 1\n" +
			"  public_key_ref: public_key_ref\n" +
			"  secret_key_ref: secret_key_ref\n" +
			"  status: enabled\n" +
			"post_conversation_settings:\n" +
			"  enabled: true\n" +
			"privacy_settings:\n" +
			"  data_retention: true\n" +
			"  in_transit_data_locality: true\n" +
			"  pii_redaction: disabled\n" +
			"tags:\n" +
			"  - string\n" +
			"telephony_settings:\n" +
			"  conversation_ended_full_history: true\n" +
			"  default_texml_app_id: default_texml_app_id\n" +
			"  disable_dtmf: true\n" +
			"  fallback_destination: fallback_destination\n" +
			"  greeting_delay_ms: 0\n" +
			"  noise_suppression: aicoustics\n" +
			"  noise_suppression_config:\n" +
			"    attenuation_limit: 0\n" +
			"    enhancement_level: 0\n" +
			"    family: quail\n" +
			"    mode: advanced\n" +
			"    size: vf\n" +
			"  recording_settings:\n" +
			"    channels: single\n" +
			"    enabled: true\n" +
			"    format: wav\n" +
			"    redaction:\n" +
			"      - pci\n" +
			"      - pii\n" +
			"    stop_on_conversation_end: true\n" +
			"  send_conversation_message_events: true\n" +
			"  send_message_history_updates: true\n" +
			"  supports_unauthenticated_web_calls: true\n" +
			"  time_limit_secs: 30\n" +
			"  user_idle_reply_secs: 0\n" +
			"  user_idle_timeout_secs: 10\n" +
			"  voicemail_detection:\n" +
			"    on_voicemail_detected:\n" +
			"      action: stop_assistant\n" +
			"      voicemail_message:\n" +
			"        message: message\n" +
			"        prompt: prompt\n" +
			"        type: prompt\n" +
			"tool_ids:\n" +
			"  - string\n" +
			"tools:\n" +
			"  - function:\n" +
			"      name: name\n" +
			"      description: description\n" +
			"      parameters:\n" +
			"        foo: bar\n" +
			"    type: function\n" +
			"transcription:\n" +
			"  api_key_ref: api_key_ref\n" +
			"  challenger:\n" +
			"    model: deepgram/nova-3\n" +
			"    language: en\n" +
			"    rule: best_turn\n" +
			"    settings:\n" +
			"      context: context\n" +
			"      eager_eot_threshold: 0.3\n" +
			"      enable_endpoint_detection: true\n" +
			"      end_of_turn_confidence_threshold: 0\n" +
			"      eot_threshold: 0.5\n" +
			"      eot_timeout_ms: 500\n" +
			"      interim_results: true\n" +
			"      keyterm: keyterm\n" +
			"      language_hints:\n" +
			"        - string\n" +
			"      max_endpoint_delay_ms: 500\n" +
			"      max_turn_silence: 100\n" +
			"      min_turn_silence: 100\n" +
			"      numerals: true\n" +
			"      prompt: prompt\n" +
			"      remove_disfluencies: true\n" +
			"      smart_format: true\n" +
			"  fallback_models:\n" +
			"    - model: deepgram/nova-3\n" +
			"      language: en\n" +
			"      settings:\n" +
			"        context: context\n" +
			"        eager_eot_threshold: 0.3\n" +
			"        enable_endpoint_detection: true\n" +
			"        end_of_turn_confidence_threshold: 0\n" +
			"        eot_threshold: 0.5\n" +
			"        eot_timeout_ms: 500\n" +
			"        interim_results: true\n" +
			"        keyterm: Telnyx,VoIP,SIP\n" +
			"        language_hints:\n" +
			"          - string\n" +
			"        max_endpoint_delay_ms: 500\n" +
			"        max_turn_silence: 100\n" +
			"        min_turn_silence: 100\n" +
			"        numerals: true\n" +
			"        prompt: prompt\n" +
			"        remove_disfluencies: true\n" +
			"        smart_format: true\n" +
			"    - model: soniox/stt-rt-v5\n" +
			"      language: en\n" +
			"      settings:\n" +
			"        context: Telnyx,VoIP,SIP\n" +
			"        eager_eot_threshold: 0.3\n" +
			"        enable_endpoint_detection: true\n" +
			"        end_of_turn_confidence_threshold: 0\n" +
			"        eot_threshold: 0.5\n" +
			"        eot_timeout_ms: 500\n" +
			"        interim_results: true\n" +
			"        keyterm: keyterm\n" +
			"        language_hints:\n" +
			"          - string\n" +
			"        max_endpoint_delay_ms: 500\n" +
			"        max_turn_silence: 100\n" +
			"        min_turn_silence: 100\n" +
			"        numerals: true\n" +
			"        prompt: prompt\n" +
			"        remove_disfluencies: true\n" +
			"        smart_format: true\n" +
			"  language: language\n" +
			"  model: deepgram/flux\n" +
			"  region: region\n" +
			"  settings:\n" +
			"    context: context\n" +
			"    eager_eot_threshold: 0.3\n" +
			"    enable_endpoint_detection: true\n" +
			"    end_of_turn_confidence_threshold: 0\n" +
			"    eot_threshold: 0.5\n" +
			"    eot_timeout_ms: 500\n" +
			"    interim_results: true\n" +
			"    keyterm: keyterm\n" +
			"    language_hints:\n" +
			"      - string\n" +
			"    max_endpoint_delay_ms: 500\n" +
			"    max_turn_silence: 100\n" +
			"    min_turn_silence: 100\n" +
			"    numerals: true\n" +
			"    prompt: prompt\n" +
			"    remove_disfluencies: true\n" +
			"    smart_format: true\n" +
			"voice_settings:\n" +
			"  voice: voice\n" +
			"  api_key_ref: api_key_ref\n" +
			"  background_audio:\n" +
			"    type: predefined_media\n" +
			"    value: silence\n" +
			"    volume: 0.1\n" +
			"  expressive_mode: true\n" +
			"  language: language\n" +
			"  language_boost: auto\n" +
			"  language_voices:\n" +
			"    - language: se\n" +
			"      voice: voice\n" +
			"      api_key_ref: api_key_ref\n" +
			"      expressive_mode: true\n" +
			"      language_boost: auto\n" +
			"      region: global\n" +
			"      repetition_penalty: 1\n" +
			"      similarity_boost: 0\n" +
			"      style: 0\n" +
			"      temperature: 0\n" +
			"      top_p: 1\n" +
			"      use_speaker_boost: true\n" +
			"      voice_speed: 1\n" +
			"  similarity_boost: 0\n" +
			"  style: 0\n" +
			"  temperature: 0\n" +
			"  tool_call_audio:\n" +
			"    type: predefined_media\n" +
			"    value: typing\n" +
			"    volume: 0.5\n" +
			"  use_speaker_boost: true\n" +
			"  voice_speed: 0\n" +
			"websocket_settings:\n" +
			"  auth_ref: auth_ref\n" +
			"  enabled: true\n" +
			"  url: url\n" +
			"widget_settings:\n" +
			"  agent_thinking_text: agent_thinking_text\n" +
			"  audio_visualizer_config:\n" +
			"    color: verdant\n" +
			"    preset: preset\n" +
			"  default_state: expanded\n" +
			"  give_feedback_url: give_feedback_url\n" +
			"  logo_icon_url: logo_icon_url\n" +
			"  position: fixed\n" +
			"  report_issue_url: report_issue_url\n" +
			"  speak_to_interrupt_text: speak_to_interrupt_text\n" +
			"  start_call_text: start_call_text\n" +
			"  theme: light\n" +
			"  view_history_url: view_history_url\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:assistants", "create",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})
}

func TestAIAssistantsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "retrieve",
			"--assistant-id", "assistant_id",
			"--call-control-id", "call_control_id",
			"--fetch-dynamic-variables-from-webhook=true",
			"--from", "from",
			"--to", "to",
		)
	})
}

func TestAIAssistantsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "update",
			"--assistant-id", "assistant_id",
			"--a2a-agent", "{name: billing_agent, url: https://agents.example.com, async: true, headers: [{name: X-Api-Key, value: '{{#integration_secret}}my_agent_api_key{{/integration_secret}}'}], messages: [{content: x, type: request_start, timing_ms: 100}], poll_interval_ms: 500, timeout_ms: 30000}",
			"--avatar-settings", "{avatar_id: elena, model: foxtrot-1, provider: telnyx, background_color: '#1F1F1F', background_id: office}",
			"--conversation-flow", "{nodes: [{id: n_intake, instructions: Greet the caller and ask what they're calling about., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: replace, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Intake, position: {x: 120, 'y': 80}, shared_tool_ids: [tool-faq-kb], tools_mode: replace, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}, {id: n_billing, instructions: Focus on billing questions. Look up the caller's latest invoice with the billing tool before answering., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: append, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Billing, position: {x: 420, 'y': 80}, shared_tool_ids: [tool-billing-lookup], tools_mode: append, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}], start_node_id: n_intake, edges: [{id: e_intake_to_billing, condition: {prompt: The caller is asking about a bill or charge., type: llm}, start_node_id: n_intake, target: {node_id: n_billing, type: node}}, {id: e_intake_to_escalation_assistant, condition: {prompt: The caller has explicitly asked for a human., type: llm}, start_node_id: n_intake, target: {assistant_id: assistant-human-handoff, type: assistant, position: {x: 600, 'y': 80}, voice_mode: distinct}}]}",
			"--delegation-settings", "{enabled: true, external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions: instructions, llm_api_key_ref: llm_api_key_ref, mode: telnyx, model: model, speak_results: true}",
			"--description", "description",
			"--dynamic-variables", "{foo: bar}",
			"--dynamic-variables-webhook-timeout-ms", "1",
			"--dynamic-variables-webhook-url", "dynamic_variables_webhook_url",
			"--enabled-feature", "telephony",
			"--external-llm", "{base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}",
			"--fallback-config", "{external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, llm_api_key_ref: llm_api_key_ref, model: model}",
			"--greeting", "greeting",
			"--insight-settings", "{insight_group_id: insight_group_id, model: zai-org/GLM-5.3-Flash}",
			"--instructions", "instructions",
			"--integration", "{integration_id: integration_id, allowed_list: [string]}",
			"--interruption-settings", "{disable_greeting_interruption: true, enable: true, interrupt_prediction_threshold: 0, start_speaking_plan: {transcription_endpointing_plan: {on_no_punctuation_seconds: 0, on_number_seconds: 0, on_punctuation_seconds: 0}, wait_seconds: 0}}",
			"--llm-api-key-ref", "llm_api_key_ref",
			"--mcp-server", "{id: id, allowed_tools: [string]}",
			"--messaging-settings", "{conversation_inactivity_minutes: 1, default_messaging_profile_id: default_messaging_profile_id, delivery_status_webhook_url: delivery_status_webhook_url}",
			"--model", "model",
			"--name", "name",
			"--observability-settings", "{host: host, prompt_label: prompt_label, prompt_name: prompt_name, prompt_sync: enabled, prompt_version: 1, public_key_ref: public_key_ref, secret_key_ref: secret_key_ref, status: enabled}",
			"--post-conversation-settings", "{enabled: true}",
			"--privacy-settings", "{data_retention: true, in_transit_data_locality: true, pii_redaction: disabled}",
			"--promote-to-main=true",
			"--tag", "string",
			"--telephony-settings", "{conversation_ended_full_history: true, default_texml_app_id: default_texml_app_id, disable_dtmf: true, fallback_destination: fallback_destination, greeting_delay_ms: 0, noise_suppression: aicoustics, noise_suppression_config: {attenuation_limit: 0, enhancement_level: 0, family: quail, mode: advanced, size: vf}, recording_settings: {channels: single, enabled: true, format: wav, redaction: [pci, pii], stop_on_conversation_end: true}, send_conversation_message_events: true, send_message_history_updates: true, supports_unauthenticated_web_calls: true, time_limit_secs: 30, user_idle_reply_secs: 0, user_idle_timeout_secs: 10, voicemail_detection: {on_voicemail_detected: {action: stop_assistant, voicemail_message: {message: message, prompt: prompt, type: prompt}}}}",
			"--tool-id", "string",
			"--tool", "{function: {name: name, description: description, parameters: {foo: bar}}, type: function}",
			"--transcription", "{api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}",
			"--version-name", "version_name",
			"--voice-settings", "{voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}",
			"--websocket-settings", "{auth_ref: auth_ref, enabled: true, url: url}",
			"--widget-settings", "{agent_thinking_text: agent_thinking_text, audio_visualizer_config: {color: verdant, preset: preset}, default_state: expanded, give_feedback_url: give_feedback_url, logo_icon_url: logo_icon_url, position: fixed, report_issue_url: report_issue_url, speak_to_interrupt_text: speak_to_interrupt_text, start_call_text: start_call_text, theme: light, view_history_url: view_history_url}",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(aiAssistantsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "update",
			"--assistant-id", "assistant_id",
			"--a2a-agent.name", "billing_agent",
			"--a2a-agent.url", "https://agents.example.com",
			"--a2a-agent.async=true",
			"--a2a-agent.headers", "[{name: X-Api-Key, value: '{{#integration_secret}}my_agent_api_key{{/integration_secret}}'}]",
			"--a2a-agent.messages", "[{content: x, type: request_start, timing_ms: 100}]",
			"--a2a-agent.poll-interval-ms", "500",
			"--a2a-agent.timeout-ms", "30000",
			"--avatar-settings.avatar-id", "elena",
			"--avatar-settings.model", "foxtrot-1",
			"--avatar-settings.provider", "telnyx",
			"--avatar-settings.background-color", "#1F1F1F",
			"--avatar-settings.background-id", "office",
			"--conversation-flow.nodes", "[{id: n_intake, instructions: Greet the caller and ask what they're calling about., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: replace, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Intake, position: {x: 120, 'y': 80}, shared_tool_ids: [tool-faq-kb], tools_mode: replace, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}, {id: n_billing, instructions: Focus on billing questions. Look up the caller's latest invoice with the billing tool before answering., external_llm: {base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}, instructions_mode: append, llm_api_key_ref: my-key-ref, model: moonshotai/Kimi-K2.6, name: Billing, position: {x: 420, 'y': 80}, shared_tool_ids: [tool-billing-lookup], tools_mode: append, transcription: {api_key_ref: api_key_ref, challenger: {model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, fallback_models: [{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}], language: language, model: deepgram/flux, region: region, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, type: prompt, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language: language, language_boost: auto, language_voices: [{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}], similarity_boost: 0, style: 0, temperature: 0, tool_call_audio: {type: predefined_media, value: typing, volume: 0.5}, use_speaker_boost: true, voice_speed: 0}}]",
			"--conversation-flow.start-node-id", "n_intake",
			"--conversation-flow.edges", "[{id: e_intake_to_billing, condition: {prompt: The caller is asking about a bill or charge., type: llm}, start_node_id: n_intake, target: {node_id: n_billing, type: node}}, {id: e_intake_to_escalation_assistant, condition: {prompt: The caller has explicitly asked for a human., type: llm}, start_node_id: n_intake, target: {assistant_id: assistant-human-handoff, type: assistant, position: {x: 600, 'y': 80}, voice_mode: distinct}}]",
			"--delegation-settings.enabled=true",
			"--delegation-settings.external-llm", "{base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}",
			"--delegation-settings.instructions", "instructions",
			"--delegation-settings.llm-api-key-ref", "llm_api_key_ref",
			"--delegation-settings.mode", "telnyx",
			"--delegation-settings.model", "model",
			"--delegation-settings.speak-results=true",
			"--description", "description",
			"--dynamic-variables", "{foo: bar}",
			"--dynamic-variables-webhook-timeout-ms", "1",
			"--dynamic-variables-webhook-url", "dynamic_variables_webhook_url",
			"--enabled-feature", "telephony",
			"--external-llm.base-url", "base_url",
			"--external-llm.model", "model",
			"--external-llm.authentication-method", "token",
			"--external-llm.certificate-ref", "certificate_ref",
			"--external-llm.extra-headers", "{foo: '>Q0]'}",
			"--external-llm.forward-metadata=true",
			"--external-llm.llm-api-key-ref", "llm_api_key_ref",
			"--external-llm.token-retrieval-url", "token_retrieval_url",
			"--fallback-config.external-llm", "{base_url: base_url, model: model, authentication_method: token, certificate_ref: certificate_ref, extra_headers: {foo: '>Q0]'}, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, token_retrieval_url: token_retrieval_url}",
			"--fallback-config.llm-api-key-ref", "llm_api_key_ref",
			"--fallback-config.model", "model",
			"--greeting", "greeting",
			"--insight-settings.insight-group-id", "insight_group_id",
			"--insight-settings.model", "zai-org/GLM-5.3-Flash",
			"--instructions", "instructions",
			"--integration.integration-id", "integration_id",
			"--integration.allowed-list", "[string]",
			"--interruption-settings.disable-greeting-interruption=true",
			"--interruption-settings.enable=true",
			"--interruption-settings.interrupt-prediction-threshold", "0",
			"--interruption-settings.start-speaking-plan", "{transcription_endpointing_plan: {on_no_punctuation_seconds: 0, on_number_seconds: 0, on_punctuation_seconds: 0}, wait_seconds: 0}",
			"--llm-api-key-ref", "llm_api_key_ref",
			"--mcp-server.id", "id",
			"--mcp-server.allowed-tools", "[string]",
			"--messaging-settings.conversation-inactivity-minutes", "1",
			"--messaging-settings.default-messaging-profile-id", "default_messaging_profile_id",
			"--messaging-settings.delivery-status-webhook-url", "delivery_status_webhook_url",
			"--model", "model",
			"--name", "name",
			"--observability-settings.host", "host",
			"--observability-settings.prompt-label", "prompt_label",
			"--observability-settings.prompt-name", "prompt_name",
			"--observability-settings.prompt-sync", "enabled",
			"--observability-settings.prompt-version", "1",
			"--observability-settings.public-key-ref", "public_key_ref",
			"--observability-settings.secret-key-ref", "secret_key_ref",
			"--observability-settings.status", "enabled",
			"--post-conversation-settings.enabled=true",
			"--privacy-settings.data-retention=true",
			"--privacy-settings.in-transit-data-locality=true",
			"--privacy-settings.pii-redaction", "disabled",
			"--promote-to-main=true",
			"--tag", "string",
			"--telephony-settings.conversation-ended-full-history=true",
			"--telephony-settings.default-texml-app-id", "default_texml_app_id",
			"--telephony-settings.disable-dtmf=true",
			"--telephony-settings.fallback-destination", "fallback_destination",
			"--telephony-settings.greeting-delay-ms", "0",
			"--telephony-settings.noise-suppression", "aicoustics",
			"--telephony-settings.noise-suppression-config", "{attenuation_limit: 0, enhancement_level: 0, family: quail, mode: advanced, size: vf}",
			"--telephony-settings.recording-settings", "{channels: single, enabled: true, format: wav, redaction: [pci, pii], stop_on_conversation_end: true}",
			"--telephony-settings.send-conversation-message-events=true",
			"--telephony-settings.send-message-history-updates=true",
			"--telephony-settings.supports-unauthenticated-web-calls=true",
			"--telephony-settings.time-limit-secs", "30",
			"--telephony-settings.user-idle-reply-secs", "0",
			"--telephony-settings.user-idle-timeout-secs", "10",
			"--telephony-settings.voicemail-detection", "{on_voicemail_detected: {action: stop_assistant, voicemail_message: {message: message, prompt: prompt, type: prompt}}}",
			"--tool-id", "string",
			"--tool", "{function: {name: name, description: description, parameters: {foo: bar}}, type: function}",
			"--transcription.api-key-ref", "api_key_ref",
			"--transcription.challenger", "{model: deepgram/nova-3, language: en, rule: best_turn, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}",
			"--transcription.fallback-models", "[{model: deepgram/nova-3, language: en, settings: {context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: 'Telnyx,VoIP,SIP', language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}, {model: soniox/stt-rt-v5, language: en, settings: {context: 'Telnyx,VoIP,SIP', eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}}]",
			"--transcription.language", "language",
			"--transcription.model", "deepgram/flux",
			"--transcription.region", "region",
			"--transcription.settings", "{context: context, eager_eot_threshold: 0.3, enable_endpoint_detection: true, end_of_turn_confidence_threshold: 0, eot_threshold: 0.5, eot_timeout_ms: 500, interim_results: true, keyterm: keyterm, language_hints: [string], max_endpoint_delay_ms: 500, max_turn_silence: 100, min_turn_silence: 100, numerals: true, prompt: prompt, remove_disfluencies: true, smart_format: true}",
			"--version-name", "version_name",
			"--voice-settings.voice", "voice",
			"--voice-settings.api-key-ref", "api_key_ref",
			"--voice-settings.background-audio", "{type: predefined_media, value: silence, volume: 0.1}",
			"--voice-settings.expressive-mode=true",
			"--voice-settings.language", "language",
			"--voice-settings.language-boost", "auto",
			"--voice-settings.language-voices", "[{language: se, voice: voice, api_key_ref: api_key_ref, expressive_mode: true, language_boost: auto, region: global, repetition_penalty: 1, similarity_boost: 0, style: 0, temperature: 0, top_p: 1, use_speaker_boost: true, voice_speed: 1}]",
			"--voice-settings.similarity-boost", "0",
			"--voice-settings.style", "0",
			"--voice-settings.temperature", "0",
			"--voice-settings.tool-call-audio", "{type: predefined_media, value: typing, volume: 0.5}",
			"--voice-settings.use-speaker-boost=true",
			"--voice-settings.voice-speed", "0",
			"--websocket-settings.auth-ref", "auth_ref",
			"--websocket-settings.enabled=true",
			"--websocket-settings.url", "url",
			"--widget-settings.agent-thinking-text", "agent_thinking_text",
			"--widget-settings.audio-visualizer-config", "{color: verdant, preset: preset}",
			"--widget-settings.default-state", "expanded",
			"--widget-settings.give-feedback-url", "give_feedback_url",
			"--widget-settings.logo-icon-url", "logo_icon_url",
			"--widget-settings.position", "fixed",
			"--widget-settings.report-issue-url", "report_issue_url",
			"--widget-settings.speak-to-interrupt-text", "speak_to_interrupt_text",
			"--widget-settings.start-call-text", "start_call_text",
			"--widget-settings.theme", "light",
			"--widget-settings.view-history-url", "view_history_url",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"a2a_agents:\n" +
			"  - name: billing_agent\n" +
			"    url: https://agents.example.com\n" +
			"    async: true\n" +
			"    headers:\n" +
			"      - name: X-Api-Key\n" +
			"        value: '{{#integration_secret}}my_agent_api_key{{/integration_secret}}'\n" +
			"    messages:\n" +
			"      - content: x\n" +
			"        type: request_start\n" +
			"        timing_ms: 100\n" +
			"    poll_interval_ms: 500\n" +
			"    timeout_ms: 30000\n" +
			"avatar_settings:\n" +
			"  avatar_id: elena\n" +
			"  model: foxtrot-1\n" +
			"  provider: telnyx\n" +
			"  background_color: '#1F1F1F'\n" +
			"  background_id: office\n" +
			"conversation_flow:\n" +
			"  nodes:\n" +
			"    - id: n_intake\n" +
			"      instructions: Greet the caller and ask what they're calling about.\n" +
			"      external_llm:\n" +
			"        base_url: base_url\n" +
			"        model: model\n" +
			"        authentication_method: token\n" +
			"        certificate_ref: certificate_ref\n" +
			"        extra_headers:\n" +
			"          foo: '>Q0]'\n" +
			"        forward_metadata: true\n" +
			"        llm_api_key_ref: llm_api_key_ref\n" +
			"        token_retrieval_url: token_retrieval_url\n" +
			"      instructions_mode: replace\n" +
			"      llm_api_key_ref: my-key-ref\n" +
			"      model: moonshotai/Kimi-K2.6\n" +
			"      name: Intake\n" +
			"      position:\n" +
			"        x: 120\n" +
			"        'y': 80\n" +
			"      shared_tool_ids:\n" +
			"        - tool-faq-kb\n" +
			"      tools_mode: replace\n" +
			"      transcription:\n" +
			"        api_key_ref: api_key_ref\n" +
			"        challenger:\n" +
			"          model: deepgram/nova-3\n" +
			"          language: en\n" +
			"          rule: best_turn\n" +
			"          settings:\n" +
			"            context: context\n" +
			"            eager_eot_threshold: 0.3\n" +
			"            enable_endpoint_detection: true\n" +
			"            end_of_turn_confidence_threshold: 0\n" +
			"            eot_threshold: 0.5\n" +
			"            eot_timeout_ms: 500\n" +
			"            interim_results: true\n" +
			"            keyterm: keyterm\n" +
			"            language_hints:\n" +
			"              - string\n" +
			"            max_endpoint_delay_ms: 500\n" +
			"            max_turn_silence: 100\n" +
			"            min_turn_silence: 100\n" +
			"            numerals: true\n" +
			"            prompt: prompt\n" +
			"            remove_disfluencies: true\n" +
			"            smart_format: true\n" +
			"        fallback_models:\n" +
			"          - model: deepgram/nova-3\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: context\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: Telnyx,VoIP,SIP\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"          - model: soniox/stt-rt-v5\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: Telnyx,VoIP,SIP\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: keyterm\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"        language: language\n" +
			"        model: deepgram/flux\n" +
			"        region: region\n" +
			"        settings:\n" +
			"          context: context\n" +
			"          eager_eot_threshold: 0.3\n" +
			"          enable_endpoint_detection: true\n" +
			"          end_of_turn_confidence_threshold: 0\n" +
			"          eot_threshold: 0.5\n" +
			"          eot_timeout_ms: 500\n" +
			"          interim_results: true\n" +
			"          keyterm: keyterm\n" +
			"          language_hints:\n" +
			"            - string\n" +
			"          max_endpoint_delay_ms: 500\n" +
			"          max_turn_silence: 100\n" +
			"          min_turn_silence: 100\n" +
			"          numerals: true\n" +
			"          prompt: prompt\n" +
			"          remove_disfluencies: true\n" +
			"          smart_format: true\n" +
			"      type: prompt\n" +
			"      voice_settings:\n" +
			"        voice: voice\n" +
			"        api_key_ref: api_key_ref\n" +
			"        background_audio:\n" +
			"          type: predefined_media\n" +
			"          value: silence\n" +
			"          volume: 0.1\n" +
			"        expressive_mode: true\n" +
			"        language: language\n" +
			"        language_boost: auto\n" +
			"        language_voices:\n" +
			"          - language: se\n" +
			"            voice: voice\n" +
			"            api_key_ref: api_key_ref\n" +
			"            expressive_mode: true\n" +
			"            language_boost: auto\n" +
			"            region: global\n" +
			"            repetition_penalty: 1\n" +
			"            similarity_boost: 0\n" +
			"            style: 0\n" +
			"            temperature: 0\n" +
			"            top_p: 1\n" +
			"            use_speaker_boost: true\n" +
			"            voice_speed: 1\n" +
			"        similarity_boost: 0\n" +
			"        style: 0\n" +
			"        temperature: 0\n" +
			"        tool_call_audio:\n" +
			"          type: predefined_media\n" +
			"          value: typing\n" +
			"          volume: 0.5\n" +
			"        use_speaker_boost: true\n" +
			"        voice_speed: 0\n" +
			"    - id: n_billing\n" +
			"      instructions: >-\n" +
			"        Focus on billing questions. Look up the caller's latest invoice with the\n" +
			"        billing tool before answering.\n" +
			"      external_llm:\n" +
			"        base_url: base_url\n" +
			"        model: model\n" +
			"        authentication_method: token\n" +
			"        certificate_ref: certificate_ref\n" +
			"        extra_headers:\n" +
			"          foo: '>Q0]'\n" +
			"        forward_metadata: true\n" +
			"        llm_api_key_ref: llm_api_key_ref\n" +
			"        token_retrieval_url: token_retrieval_url\n" +
			"      instructions_mode: append\n" +
			"      llm_api_key_ref: my-key-ref\n" +
			"      model: moonshotai/Kimi-K2.6\n" +
			"      name: Billing\n" +
			"      position:\n" +
			"        x: 420\n" +
			"        'y': 80\n" +
			"      shared_tool_ids:\n" +
			"        - tool-billing-lookup\n" +
			"      tools_mode: append\n" +
			"      transcription:\n" +
			"        api_key_ref: api_key_ref\n" +
			"        challenger:\n" +
			"          model: deepgram/nova-3\n" +
			"          language: en\n" +
			"          rule: best_turn\n" +
			"          settings:\n" +
			"            context: context\n" +
			"            eager_eot_threshold: 0.3\n" +
			"            enable_endpoint_detection: true\n" +
			"            end_of_turn_confidence_threshold: 0\n" +
			"            eot_threshold: 0.5\n" +
			"            eot_timeout_ms: 500\n" +
			"            interim_results: true\n" +
			"            keyterm: keyterm\n" +
			"            language_hints:\n" +
			"              - string\n" +
			"            max_endpoint_delay_ms: 500\n" +
			"            max_turn_silence: 100\n" +
			"            min_turn_silence: 100\n" +
			"            numerals: true\n" +
			"            prompt: prompt\n" +
			"            remove_disfluencies: true\n" +
			"            smart_format: true\n" +
			"        fallback_models:\n" +
			"          - model: deepgram/nova-3\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: context\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: Telnyx,VoIP,SIP\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"          - model: soniox/stt-rt-v5\n" +
			"            language: en\n" +
			"            settings:\n" +
			"              context: Telnyx,VoIP,SIP\n" +
			"              eager_eot_threshold: 0.3\n" +
			"              enable_endpoint_detection: true\n" +
			"              end_of_turn_confidence_threshold: 0\n" +
			"              eot_threshold: 0.5\n" +
			"              eot_timeout_ms: 500\n" +
			"              interim_results: true\n" +
			"              keyterm: keyterm\n" +
			"              language_hints:\n" +
			"                - string\n" +
			"              max_endpoint_delay_ms: 500\n" +
			"              max_turn_silence: 100\n" +
			"              min_turn_silence: 100\n" +
			"              numerals: true\n" +
			"              prompt: prompt\n" +
			"              remove_disfluencies: true\n" +
			"              smart_format: true\n" +
			"        language: language\n" +
			"        model: deepgram/flux\n" +
			"        region: region\n" +
			"        settings:\n" +
			"          context: context\n" +
			"          eager_eot_threshold: 0.3\n" +
			"          enable_endpoint_detection: true\n" +
			"          end_of_turn_confidence_threshold: 0\n" +
			"          eot_threshold: 0.5\n" +
			"          eot_timeout_ms: 500\n" +
			"          interim_results: true\n" +
			"          keyterm: keyterm\n" +
			"          language_hints:\n" +
			"            - string\n" +
			"          max_endpoint_delay_ms: 500\n" +
			"          max_turn_silence: 100\n" +
			"          min_turn_silence: 100\n" +
			"          numerals: true\n" +
			"          prompt: prompt\n" +
			"          remove_disfluencies: true\n" +
			"          smart_format: true\n" +
			"      type: prompt\n" +
			"      voice_settings:\n" +
			"        voice: voice\n" +
			"        api_key_ref: api_key_ref\n" +
			"        background_audio:\n" +
			"          type: predefined_media\n" +
			"          value: silence\n" +
			"          volume: 0.1\n" +
			"        expressive_mode: true\n" +
			"        language: language\n" +
			"        language_boost: auto\n" +
			"        language_voices:\n" +
			"          - language: se\n" +
			"            voice: voice\n" +
			"            api_key_ref: api_key_ref\n" +
			"            expressive_mode: true\n" +
			"            language_boost: auto\n" +
			"            region: global\n" +
			"            repetition_penalty: 1\n" +
			"            similarity_boost: 0\n" +
			"            style: 0\n" +
			"            temperature: 0\n" +
			"            top_p: 1\n" +
			"            use_speaker_boost: true\n" +
			"            voice_speed: 1\n" +
			"        similarity_boost: 0\n" +
			"        style: 0\n" +
			"        temperature: 0\n" +
			"        tool_call_audio:\n" +
			"          type: predefined_media\n" +
			"          value: typing\n" +
			"          volume: 0.5\n" +
			"        use_speaker_boost: true\n" +
			"        voice_speed: 0\n" +
			"  start_node_id: n_intake\n" +
			"  edges:\n" +
			"    - id: e_intake_to_billing\n" +
			"      condition:\n" +
			"        prompt: The caller is asking about a bill or charge.\n" +
			"        type: llm\n" +
			"      start_node_id: n_intake\n" +
			"      target:\n" +
			"        node_id: n_billing\n" +
			"        type: node\n" +
			"    - id: e_intake_to_escalation_assistant\n" +
			"      condition:\n" +
			"        prompt: The caller has explicitly asked for a human.\n" +
			"        type: llm\n" +
			"      start_node_id: n_intake\n" +
			"      target:\n" +
			"        assistant_id: assistant-human-handoff\n" +
			"        type: assistant\n" +
			"        position:\n" +
			"          x: 600\n" +
			"          'y': 80\n" +
			"        voice_mode: distinct\n" +
			"delegation_settings:\n" +
			"  enabled: true\n" +
			"  external_llm:\n" +
			"    base_url: base_url\n" +
			"    model: model\n" +
			"    authentication_method: token\n" +
			"    certificate_ref: certificate_ref\n" +
			"    extra_headers:\n" +
			"      foo: '>Q0]'\n" +
			"    forward_metadata: true\n" +
			"    llm_api_key_ref: llm_api_key_ref\n" +
			"    token_retrieval_url: token_retrieval_url\n" +
			"  instructions: instructions\n" +
			"  llm_api_key_ref: llm_api_key_ref\n" +
			"  mode: telnyx\n" +
			"  model: model\n" +
			"  speak_results: true\n" +
			"description: description\n" +
			"dynamic_variables:\n" +
			"  foo: bar\n" +
			"dynamic_variables_webhook_timeout_ms: 1\n" +
			"dynamic_variables_webhook_url: dynamic_variables_webhook_url\n" +
			"enabled_features:\n" +
			"  - telephony\n" +
			"external_llm:\n" +
			"  base_url: base_url\n" +
			"  model: model\n" +
			"  authentication_method: token\n" +
			"  certificate_ref: certificate_ref\n" +
			"  extra_headers:\n" +
			"    foo: '>Q0]'\n" +
			"  forward_metadata: true\n" +
			"  llm_api_key_ref: llm_api_key_ref\n" +
			"  token_retrieval_url: token_retrieval_url\n" +
			"fallback_config:\n" +
			"  external_llm:\n" +
			"    base_url: base_url\n" +
			"    model: model\n" +
			"    authentication_method: token\n" +
			"    certificate_ref: certificate_ref\n" +
			"    extra_headers:\n" +
			"      foo: '>Q0]'\n" +
			"    forward_metadata: true\n" +
			"    llm_api_key_ref: llm_api_key_ref\n" +
			"    token_retrieval_url: token_retrieval_url\n" +
			"  llm_api_key_ref: llm_api_key_ref\n" +
			"  model: model\n" +
			"greeting: greeting\n" +
			"insight_settings:\n" +
			"  insight_group_id: insight_group_id\n" +
			"  model: zai-org/GLM-5.3-Flash\n" +
			"instructions: instructions\n" +
			"integrations:\n" +
			"  - integration_id: integration_id\n" +
			"    allowed_list:\n" +
			"      - string\n" +
			"interruption_settings:\n" +
			"  disable_greeting_interruption: true\n" +
			"  enable: true\n" +
			"  interrupt_prediction_threshold: 0\n" +
			"  start_speaking_plan:\n" +
			"    transcription_endpointing_plan:\n" +
			"      on_no_punctuation_seconds: 0\n" +
			"      on_number_seconds: 0\n" +
			"      on_punctuation_seconds: 0\n" +
			"    wait_seconds: 0\n" +
			"llm_api_key_ref: llm_api_key_ref\n" +
			"mcp_servers:\n" +
			"  - id: id\n" +
			"    allowed_tools:\n" +
			"      - string\n" +
			"messaging_settings:\n" +
			"  conversation_inactivity_minutes: 1\n" +
			"  default_messaging_profile_id: default_messaging_profile_id\n" +
			"  delivery_status_webhook_url: delivery_status_webhook_url\n" +
			"model: model\n" +
			"name: name\n" +
			"observability_settings:\n" +
			"  host: host\n" +
			"  prompt_label: prompt_label\n" +
			"  prompt_name: prompt_name\n" +
			"  prompt_sync: enabled\n" +
			"  prompt_version: 1\n" +
			"  public_key_ref: public_key_ref\n" +
			"  secret_key_ref: secret_key_ref\n" +
			"  status: enabled\n" +
			"post_conversation_settings:\n" +
			"  enabled: true\n" +
			"privacy_settings:\n" +
			"  data_retention: true\n" +
			"  in_transit_data_locality: true\n" +
			"  pii_redaction: disabled\n" +
			"promote_to_main: true\n" +
			"tags:\n" +
			"  - string\n" +
			"telephony_settings:\n" +
			"  conversation_ended_full_history: true\n" +
			"  default_texml_app_id: default_texml_app_id\n" +
			"  disable_dtmf: true\n" +
			"  fallback_destination: fallback_destination\n" +
			"  greeting_delay_ms: 0\n" +
			"  noise_suppression: aicoustics\n" +
			"  noise_suppression_config:\n" +
			"    attenuation_limit: 0\n" +
			"    enhancement_level: 0\n" +
			"    family: quail\n" +
			"    mode: advanced\n" +
			"    size: vf\n" +
			"  recording_settings:\n" +
			"    channels: single\n" +
			"    enabled: true\n" +
			"    format: wav\n" +
			"    redaction:\n" +
			"      - pci\n" +
			"      - pii\n" +
			"    stop_on_conversation_end: true\n" +
			"  send_conversation_message_events: true\n" +
			"  send_message_history_updates: true\n" +
			"  supports_unauthenticated_web_calls: true\n" +
			"  time_limit_secs: 30\n" +
			"  user_idle_reply_secs: 0\n" +
			"  user_idle_timeout_secs: 10\n" +
			"  voicemail_detection:\n" +
			"    on_voicemail_detected:\n" +
			"      action: stop_assistant\n" +
			"      voicemail_message:\n" +
			"        message: message\n" +
			"        prompt: prompt\n" +
			"        type: prompt\n" +
			"tool_ids:\n" +
			"  - string\n" +
			"tools:\n" +
			"  - function:\n" +
			"      name: name\n" +
			"      description: description\n" +
			"      parameters:\n" +
			"        foo: bar\n" +
			"    type: function\n" +
			"transcription:\n" +
			"  api_key_ref: api_key_ref\n" +
			"  challenger:\n" +
			"    model: deepgram/nova-3\n" +
			"    language: en\n" +
			"    rule: best_turn\n" +
			"    settings:\n" +
			"      context: context\n" +
			"      eager_eot_threshold: 0.3\n" +
			"      enable_endpoint_detection: true\n" +
			"      end_of_turn_confidence_threshold: 0\n" +
			"      eot_threshold: 0.5\n" +
			"      eot_timeout_ms: 500\n" +
			"      interim_results: true\n" +
			"      keyterm: keyterm\n" +
			"      language_hints:\n" +
			"        - string\n" +
			"      max_endpoint_delay_ms: 500\n" +
			"      max_turn_silence: 100\n" +
			"      min_turn_silence: 100\n" +
			"      numerals: true\n" +
			"      prompt: prompt\n" +
			"      remove_disfluencies: true\n" +
			"      smart_format: true\n" +
			"  fallback_models:\n" +
			"    - model: deepgram/nova-3\n" +
			"      language: en\n" +
			"      settings:\n" +
			"        context: context\n" +
			"        eager_eot_threshold: 0.3\n" +
			"        enable_endpoint_detection: true\n" +
			"        end_of_turn_confidence_threshold: 0\n" +
			"        eot_threshold: 0.5\n" +
			"        eot_timeout_ms: 500\n" +
			"        interim_results: true\n" +
			"        keyterm: Telnyx,VoIP,SIP\n" +
			"        language_hints:\n" +
			"          - string\n" +
			"        max_endpoint_delay_ms: 500\n" +
			"        max_turn_silence: 100\n" +
			"        min_turn_silence: 100\n" +
			"        numerals: true\n" +
			"        prompt: prompt\n" +
			"        remove_disfluencies: true\n" +
			"        smart_format: true\n" +
			"    - model: soniox/stt-rt-v5\n" +
			"      language: en\n" +
			"      settings:\n" +
			"        context: Telnyx,VoIP,SIP\n" +
			"        eager_eot_threshold: 0.3\n" +
			"        enable_endpoint_detection: true\n" +
			"        end_of_turn_confidence_threshold: 0\n" +
			"        eot_threshold: 0.5\n" +
			"        eot_timeout_ms: 500\n" +
			"        interim_results: true\n" +
			"        keyterm: keyterm\n" +
			"        language_hints:\n" +
			"          - string\n" +
			"        max_endpoint_delay_ms: 500\n" +
			"        max_turn_silence: 100\n" +
			"        min_turn_silence: 100\n" +
			"        numerals: true\n" +
			"        prompt: prompt\n" +
			"        remove_disfluencies: true\n" +
			"        smart_format: true\n" +
			"  language: language\n" +
			"  model: deepgram/flux\n" +
			"  region: region\n" +
			"  settings:\n" +
			"    context: context\n" +
			"    eager_eot_threshold: 0.3\n" +
			"    enable_endpoint_detection: true\n" +
			"    end_of_turn_confidence_threshold: 0\n" +
			"    eot_threshold: 0.5\n" +
			"    eot_timeout_ms: 500\n" +
			"    interim_results: true\n" +
			"    keyterm: keyterm\n" +
			"    language_hints:\n" +
			"      - string\n" +
			"    max_endpoint_delay_ms: 500\n" +
			"    max_turn_silence: 100\n" +
			"    min_turn_silence: 100\n" +
			"    numerals: true\n" +
			"    prompt: prompt\n" +
			"    remove_disfluencies: true\n" +
			"    smart_format: true\n" +
			"version_name: version_name\n" +
			"voice_settings:\n" +
			"  voice: voice\n" +
			"  api_key_ref: api_key_ref\n" +
			"  background_audio:\n" +
			"    type: predefined_media\n" +
			"    value: silence\n" +
			"    volume: 0.1\n" +
			"  expressive_mode: true\n" +
			"  language: language\n" +
			"  language_boost: auto\n" +
			"  language_voices:\n" +
			"    - language: se\n" +
			"      voice: voice\n" +
			"      api_key_ref: api_key_ref\n" +
			"      expressive_mode: true\n" +
			"      language_boost: auto\n" +
			"      region: global\n" +
			"      repetition_penalty: 1\n" +
			"      similarity_boost: 0\n" +
			"      style: 0\n" +
			"      temperature: 0\n" +
			"      top_p: 1\n" +
			"      use_speaker_boost: true\n" +
			"      voice_speed: 1\n" +
			"  similarity_boost: 0\n" +
			"  style: 0\n" +
			"  temperature: 0\n" +
			"  tool_call_audio:\n" +
			"    type: predefined_media\n" +
			"    value: typing\n" +
			"    volume: 0.5\n" +
			"  use_speaker_boost: true\n" +
			"  voice_speed: 0\n" +
			"websocket_settings:\n" +
			"  auth_ref: auth_ref\n" +
			"  enabled: true\n" +
			"  url: url\n" +
			"widget_settings:\n" +
			"  agent_thinking_text: agent_thinking_text\n" +
			"  audio_visualizer_config:\n" +
			"    color: verdant\n" +
			"    preset: preset\n" +
			"  default_state: expanded\n" +
			"  give_feedback_url: give_feedback_url\n" +
			"  logo_icon_url: logo_icon_url\n" +
			"  position: fixed\n" +
			"  report_issue_url: report_issue_url\n" +
			"  speak_to_interrupt_text: speak_to_interrupt_text\n" +
			"  start_call_text: start_call_text\n" +
			"  theme: light\n" +
			"  view_history_url: view_history_url\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:assistants", "update",
			"--assistant-id", "assistant_id",
		)
	})
}

func TestAIAssistantsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "list",
		)
	})
}

func TestAIAssistantsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "delete",
			"--assistant-id", "assistant_id",
			"--hard-delete=true",
		)
	})
}

func TestAIAssistantsChat(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "chat",
			"--assistant-id", "assistant_id",
			"--content", "Tell me a joke about cats",
			"--conversation-id", "42b20469-1215-4a9a-8964-c36f66b406f4",
			"--name", "Charlie",
			"--stream=true",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"content: Tell me a joke about cats\n" +
			"conversation_id: 42b20469-1215-4a9a-8964-c36f66b406f4\n" +
			"name: Charlie\n" +
			"stream: true\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:assistants", "chat",
			"--assistant-id", "assistant_id",
		)
	})
}

func TestAIAssistantsClone(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "clone",
			"--assistant-id", "assistant_id",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})
}

func TestAIAssistantsGetTexml(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "get-texml",
			"--assistant-id", "assistant_id",
		)
	})
}

func TestAIAssistantsImports(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "imports",
			"--api-key-ref", "string",
			"--provider", "elevenlabs",
			"--import-id", "string",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"api_key_ref: string\n" +
			"provider: elevenlabs\n" +
			"import_ids:\n" +
			"  - string\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:assistants", "imports",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})
}

func TestAIAssistantsRestore(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "restore",
			"--assistant-id", "assistant_id",
		)
	})
}

func TestAIAssistantsSendSMS(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "send-sms",
			"--assistant-id", "assistant_id",
			"--from", "From",
			"--to", "To",
			"--conversation-metadata", "{foo: string}",
			"--should-create-conversation=false",
			"--text", "Text",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"from: From\n" +
			"to: To\n" +
			"conversation_metadata:\n" +
			"  foo: string\n" +
			"should_create_conversation: false\n" +
			"text: Text\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:assistants", "send-sms",
			"--assistant-id", "assistant_id",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})
}

func TestAIAssistantsWhatsapp(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"ai:assistants", "whatsapp",
			"--assistant-id", "assistant_id",
			"--content", "Send the login verification code 482913 to the customer.",
			"--from", "+13125550001",
			"--to", "+13125550002",
			"--conversation-metadata", "{order_id: A1}",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"content: Send the login verification code 482913 to the customer.\n" +
			"from: '+13125550001'\n" +
			"to: '+13125550002'\n" +
			"conversation_metadata:\n" +
			"  order_id: A1\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"ai:assistants", "whatsapp",
			"--assistant-id", "assistant_id",
			"--idempotency-key", "8e03978e-40d5-43e8-bc93-6894a57f9326",
		)
	})
}
