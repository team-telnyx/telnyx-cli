// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestCallsDial(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"calls", "dial",
			"--connection-id", "7267xxxxxxxxxxxxxx",
			"--from", "+18005550101",
			"--to", "+18005550100 or sip:username@sip.telnyx.com;secure=srtp",
			"--answering-machine-detection", "detect",
			"--answering-machine-detection-config", "{after_greeting_silence_millis: 1000, beep_detection_profile: freq_only, beep_max_frequency_hz: 2000, beep_min_frequency_hz: 550, beep_min_tone_duration_millis: 300, beep_spectral_confirmation: true, beep_spectral_min_purity: 0.8, beep_spectral_reject_fax_cng: true, beep_spectral_window_millis: 100, between_words_silence_millis: 1000, greeting_duration_millis: 1000, greeting_silence_duration_millis: 2000, greeting_total_analysis_time_millis: 50000, initial_silence_millis: 1000, maximum_number_of_words: 1000, maximum_word_length_millis: 2000, prompt_end_timeout_millis: 30000, silence_threshold: 512, total_analysis_time_millis: 5000}",
			"--assistant", "{id: id, dynamic_variables: {customer_name: John, account_id: ACC-12345}, external_llm: {authentication_method: token, base_url: base_url, certificate_ref: certificate_ref, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, model: model, token_retrieval_url: token_retrieval_url}, fallback_config: {external_llm: {authentication_method: token, base_url: base_url, certificate_ref: certificate_ref, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, model: model, token_retrieval_url: token_retrieval_url}, llm_api_key_ref: llm_api_key_ref, model: model}, greeting: greeting, instructions: You are a friendly voice assistant., llm_api_key_ref: my_llm_api_key, mcp_servers: [{foo: bar}], model: gpt-4o, name: name, observability_settings: {foo: bar}, openai_api_key_ref: my_openai_api_key, tools: [{book_appointment: {api_key_ref: my_calcom_api_key, event_type_id: 0, attendee_name: attendee_name, attendee_timezone: attendee_timezone}, type: book_appointment}], transcription: {api_key_ref: api_key_ref, language: language, model: distil-whisper/distil-large-v2}, voice_settings: {voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language_boost: auto, similarity_boost: 0, speed: 0, style: 0, temperature: 0, use_speaker_boost: true, voice_speed: 0}}",
			"--audio-url", "http://www.example.com/sounds/greeting.wav",
			"--billing-group-id", "f5586561-8ff0-4291-a0ac-84fe544797bd",
			"--bridge-intent=true",
			"--bridge-on-answer=true",
			"--client-state", "aGF2ZSBhIG5pY2UgZGF5ID1d",
			"--command-id", "891510ac-f3e4-11e8-af5b-de00688a4901",
			"--conference-config", "{id: 0ccc7b54-4df3-4bca-a65a-3da1ecc777f0, beep_enabled: on_exit, conference_name: telnyx-conference, early_media: false, end_conference_on_exit: true, hold: true, hold_audio_url: http://example.com/message.wav, hold_media_name: my_media_uploaded_to_media_storage_api, mute: true, soft_end_conference_on_exit: true, start_conference_on_create: false, start_conference_on_enter: true, supervisor_role: whisper, whisper_call_control_ids: [v2:Sg1xxxQ_U3ixxxyXT_VDNI3xxxazZdg6Vxxxs4-GNYxxxVaJPOhFMRQ, v2:qqpb0mmvd-ovhhBr0BUQQn0fld5jIboaaX3-De0DkqXHzbf8d75xkw]}",
			"--conversation-relay-config", "{url: wss://example.com/conversation-relay, custom_parameters: {customer_id: bar}, dtmf_detection: true, events: [speaker-events, tokens-played], greeting: Hi! Ask me anything!, interruptible: speech, interruptible_greeting: dtmf, interruption_settings: {enable: true, interruptible: speech, interruptible_greeting: speech, welcome_greeting_interruptible: speech}, language: en-US, languages: [{language: en-US, speech_model: nova-3, transcription_engine: Deepgram, transcription_engine_config: {eager_eot_threshold: 0.5, eot_threshold: 0.5, interim_results: true}, transcription_provider: Deepgram, tts_provider: telnyx, voice: Telnyx.Ultra.alloy, voice_settings: {type: elevenlabs, api_key_ref: my_elevenlabs_api_key}}], provider: elevenlabs, structured_provider: {voice_id: bar, model_id: bar}, transcription_engine: Google, transcription_engine_config: {eager_eot_threshold: 0.5, eot_threshold: 0.5, interim_results: true}, tts_provider: telnyx, voice: Telnyx.KokoroTTS.af, voice_settings: {type: telnyx, voice_speed: 1}}",
			"--custom-header", "{name: head_1, value: val_1}",
			"--custom-header", "{name: head_2, value: val_2}",
			"--deepfake-detection", "{enabled: true, rtp_timeout: 30, timeout: 15}",
			"--dialogflow-config", "{analyze_sentiment: false, partial_automated_agent_reply: false}",
			"--diversion", "+18005550101",
			"--enable-dialogflow=false",
			"--enable-reconnect=true",
			"--from-display-name", "Company Name",
			"--link-to", "ilditnZK_eVysupV21KzmzN_sM29ygfauQojpm4BgFtfX5hXAcjotg==",
			"--media-encryption", "SRTP",
			"--media-name", "my_media_uploaded_to_media_storage_api",
			"--park-after-unbridge", "self",
			"--preferred-codecs", "G722,PCMU,PCMA,G729,OPUS,VP8,H264",
			"--prevent-double-bridge=true",
			"--privacy", "id",
			"--record", "record-from-answer",
			"--record-channels", "single",
			"--record-custom-file-name", "my_recording_file_name",
			"--record-format", "wav",
			"--record-max-length", "1000",
			"--record-redaction", "pci",
			"--record-redaction", "pii",
			"--record-timeout-secs", "100",
			"--record-track", "outbound",
			"--record-trim", "trim-silence",
			"--retry-on-timeout=true",
			"--route-to-mobile=true",
			"--send-digits-on-answer", "wwww200",
			"--send-silence-when-idle=true",
			"--sip-auth-password", "password",
			"--sip-auth-username", "username",
			"--sip-header", "{name: User-to-User, value: '12345'}",
			"--sip-region", "Canada",
			"--sip-transport-protocol", "TLS",
			"--sound-modifications", "{octaves: 0.1, pitch: 0.8, semitone: -2, track: both}",
			"--stream-auth-token", "your-auth-token",
			"--stream-bidirectional-codec", "G722",
			"--stream-bidirectional-mode", "rtp",
			"--stream-bidirectional-sampling-rate", "16000",
			"--stream-bidirectional-target-legs", "both",
			"--stream-codec", "PCMA",
			"--stream-establish-before-call-originate=true",
			"--stream-track", "both_tracks",
			"--stream-url", "wss://www.example.com/websocket",
			"--supervise-call-control-id", "v3:MdI91X4lWFEs7IgbBEOT9M4AigoY08M0WWZFISt1Yw2axZ_IiE4pqg",
			"--supervisor-role", "barge",
			"--time-limit-secs", "60",
			"--timeout-secs", "60",
			"--transcription=true",
			"--transcription-config", "{client_state: aGF2ZSBhIG5pY2UgZGF5ID1d, command_id: 891510ac-f3e4-11e8-af5b-de00688a4901, transcription_engine: Google, transcription_engine_config: {enable_speaker_diarization: true, hints: [string], interim_results: true, language: en, max_speaker_count: 4, min_speaker_count: 4, model: latest_long, profanity_filter: true, speech_context: [{boost: 1, phrases: [string]}], transcription_engine: Google, use_enhanced: true}, transcription_tracks: both}",
			"--webhook-retries-policies", "{call.hangup: {retries_ms: [1000, 2000, 5000]}}",
			"--webhook-url", "https://www.example.com/server-b/",
			"--webhook-url-method", "POST",
			"--webhook-urls", "{call.hangup: [https://www.example.com/webhooks/hangup], call.bridge: [https://www.example.com/webhooks/bridge]}",
			"--webhook-urls-method", "POST",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(callsDial)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"calls", "dial",
			"--connection-id", "7267xxxxxxxxxxxxxx",
			"--from", "+18005550101",
			"--to", "+18005550100 or sip:username@sip.telnyx.com;secure=srtp",
			"--answering-machine-detection", "detect",
			"--answering-machine-detection-config.after-greeting-silence-millis", "1000",
			"--answering-machine-detection-config.beep-detection-profile", "freq_only",
			"--answering-machine-detection-config.beep-max-frequency-hz", "2000",
			"--answering-machine-detection-config.beep-min-frequency-hz", "550",
			"--answering-machine-detection-config.beep-min-tone-duration-millis", "300",
			"--answering-machine-detection-config.beep-spectral-confirmation=true",
			"--answering-machine-detection-config.beep-spectral-min-purity", "0.8",
			"--answering-machine-detection-config.beep-spectral-reject-fax-cng=true",
			"--answering-machine-detection-config.beep-spectral-window-millis", "100",
			"--answering-machine-detection-config.between-words-silence-millis", "1000",
			"--answering-machine-detection-config.greeting-duration-millis", "1000",
			"--answering-machine-detection-config.greeting-silence-duration-millis", "2000",
			"--answering-machine-detection-config.greeting-total-analysis-time-millis", "50000",
			"--answering-machine-detection-config.initial-silence-millis", "1000",
			"--answering-machine-detection-config.maximum-number-of-words", "1000",
			"--answering-machine-detection-config.maximum-word-length-millis", "2000",
			"--answering-machine-detection-config.prompt-end-timeout-millis", "30000",
			"--answering-machine-detection-config.silence-threshold", "512",
			"--answering-machine-detection-config.total-analysis-time-millis", "5000",
			"--assistant.id", "id",
			"--assistant.dynamic-variables", "{customer_name: John, account_id: ACC-12345}",
			"--assistant.external-llm", "{authentication_method: token, base_url: base_url, certificate_ref: certificate_ref, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, model: model, token_retrieval_url: token_retrieval_url}",
			"--assistant.fallback-config", "{external_llm: {authentication_method: token, base_url: base_url, certificate_ref: certificate_ref, forward_metadata: true, llm_api_key_ref: llm_api_key_ref, model: model, token_retrieval_url: token_retrieval_url}, llm_api_key_ref: llm_api_key_ref, model: model}",
			"--assistant.greeting", "greeting",
			"--assistant.instructions", "You are a friendly voice assistant.",
			"--assistant.llm-api-key-ref", "my_llm_api_key",
			"--assistant.mcp-servers", "[{foo: bar}]",
			"--assistant.model", "gpt-4o",
			"--assistant.name", "name",
			"--assistant.observability-settings", "{foo: bar}",
			"--assistant.openai-api-key-ref", "my_openai_api_key",
			"--assistant.tools", "[{book_appointment: {api_key_ref: my_calcom_api_key, event_type_id: 0, attendee_name: attendee_name, attendee_timezone: attendee_timezone}, type: book_appointment}]",
			"--assistant.transcription", "{api_key_ref: api_key_ref, language: language, model: distil-whisper/distil-large-v2}",
			"--assistant.voice-settings", "{voice: voice, api_key_ref: api_key_ref, background_audio: {type: predefined_media, value: silence, volume: 0.1}, expressive_mode: true, language_boost: auto, similarity_boost: 0, speed: 0, style: 0, temperature: 0, use_speaker_boost: true, voice_speed: 0}",
			"--audio-url", "http://www.example.com/sounds/greeting.wav",
			"--billing-group-id", "f5586561-8ff0-4291-a0ac-84fe544797bd",
			"--bridge-intent=true",
			"--bridge-on-answer=true",
			"--client-state", "aGF2ZSBhIG5pY2UgZGF5ID1d",
			"--command-id", "891510ac-f3e4-11e8-af5b-de00688a4901",
			"--conference-config.id", "0ccc7b54-4df3-4bca-a65a-3da1ecc777f0",
			"--conference-config.beep-enabled", "on_exit",
			"--conference-config.conference-name", "telnyx-conference",
			"--conference-config.early-media=false",
			"--conference-config.end-conference-on-exit=true",
			"--conference-config.hold=true",
			"--conference-config.hold-audio-url", "http://example.com/message.wav",
			"--conference-config.hold-media-name", "my_media_uploaded_to_media_storage_api",
			"--conference-config.mute=true",
			"--conference-config.soft-end-conference-on-exit=true",
			"--conference-config.start-conference-on-create=false",
			"--conference-config.start-conference-on-enter=true",
			"--conference-config.supervisor-role", "whisper",
			"--conference-config.whisper-call-control-ids", "[v2:Sg1xxxQ_U3ixxxyXT_VDNI3xxxazZdg6Vxxxs4-GNYxxxVaJPOhFMRQ, v2:qqpb0mmvd-ovhhBr0BUQQn0fld5jIboaaX3-De0DkqXHzbf8d75xkw]",
			"--conversation-relay-config.url", "wss://example.com/conversation-relay",
			"--conversation-relay-config.custom-parameters", "{customer_id: bar}",
			"--conversation-relay-config.dtmf-detection=true",
			"--conversation-relay-config.events", "[speaker-events, tokens-played]",
			"--conversation-relay-config.greeting", "Hi! Ask me anything!",
			"--conversation-relay-config.interruptible", "speech",
			"--conversation-relay-config.interruptible-greeting", "dtmf",
			"--conversation-relay-config.interruption-settings", "{enable: true, interruptible: speech, interruptible_greeting: speech, welcome_greeting_interruptible: speech}",
			"--conversation-relay-config.language", "en-US",
			"--conversation-relay-config.languages", "[{language: en-US, speech_model: nova-3, transcription_engine: Deepgram, transcription_engine_config: {eager_eot_threshold: 0.5, eot_threshold: 0.5, interim_results: true}, transcription_provider: Deepgram, tts_provider: telnyx, voice: Telnyx.Ultra.alloy, voice_settings: {type: elevenlabs, api_key_ref: my_elevenlabs_api_key}}]",
			"--conversation-relay-config.provider", "elevenlabs",
			"--conversation-relay-config.structured-provider", "{voice_id: bar, model_id: bar}",
			"--conversation-relay-config.transcription-engine", "Google",
			"--conversation-relay-config.transcription-engine-config", "{eager_eot_threshold: 0.5, eot_threshold: 0.5, interim_results: true}",
			"--conversation-relay-config.tts-provider", "telnyx",
			"--conversation-relay-config.voice", "Telnyx.KokoroTTS.af",
			"--conversation-relay-config.voice-settings", "{type: telnyx, voice_speed: 1}",
			"--custom-header.name", "head_1",
			"--custom-header.value", "val_1",
			"--custom-header.name", "head_2",
			"--custom-header.value", "val_2",
			"--deepfake-detection.enabled=true",
			"--deepfake-detection.rtp-timeout", "30",
			"--deepfake-detection.timeout", "15",
			"--dialogflow-config.analyze-sentiment=false",
			"--dialogflow-config.partial-automated-agent-reply=false",
			"--diversion", "+18005550101",
			"--enable-dialogflow=false",
			"--enable-reconnect=true",
			"--from-display-name", "Company Name",
			"--link-to", "ilditnZK_eVysupV21KzmzN_sM29ygfauQojpm4BgFtfX5hXAcjotg==",
			"--media-encryption", "SRTP",
			"--media-name", "my_media_uploaded_to_media_storage_api",
			"--park-after-unbridge", "self",
			"--preferred-codecs", "G722,PCMU,PCMA,G729,OPUS,VP8,H264",
			"--prevent-double-bridge=true",
			"--privacy", "id",
			"--record", "record-from-answer",
			"--record-channels", "single",
			"--record-custom-file-name", "my_recording_file_name",
			"--record-format", "wav",
			"--record-max-length", "1000",
			"--record-redaction", "pci",
			"--record-redaction", "pii",
			"--record-timeout-secs", "100",
			"--record-track", "outbound",
			"--record-trim", "trim-silence",
			"--retry-on-timeout=true",
			"--route-to-mobile=true",
			"--send-digits-on-answer", "wwww200",
			"--send-silence-when-idle=true",
			"--sip-auth-password", "password",
			"--sip-auth-username", "username",
			"--sip-header.name", "User-to-User",
			"--sip-header.value", "12345",
			"--sip-region", "Canada",
			"--sip-transport-protocol", "TLS",
			"--sound-modifications.octaves", "0.1",
			"--sound-modifications.pitch", "0.8",
			"--sound-modifications.semitone", "-2",
			"--sound-modifications.track", "both",
			"--stream-auth-token", "your-auth-token",
			"--stream-bidirectional-codec", "G722",
			"--stream-bidirectional-mode", "rtp",
			"--stream-bidirectional-sampling-rate", "16000",
			"--stream-bidirectional-target-legs", "both",
			"--stream-codec", "PCMA",
			"--stream-establish-before-call-originate=true",
			"--stream-track", "both_tracks",
			"--stream-url", "wss://www.example.com/websocket",
			"--supervise-call-control-id", "v3:MdI91X4lWFEs7IgbBEOT9M4AigoY08M0WWZFISt1Yw2axZ_IiE4pqg",
			"--supervisor-role", "barge",
			"--time-limit-secs", "60",
			"--timeout-secs", "60",
			"--transcription=true",
			"--transcription-config.client-state", "aGF2ZSBhIG5pY2UgZGF5ID1d",
			"--transcription-config.command-id", "891510ac-f3e4-11e8-af5b-de00688a4901",
			"--transcription-config.transcription-engine", "Google",
			"--transcription-config.transcription-engine-config", "{enable_speaker_diarization: true, hints: [string], interim_results: true, language: en, max_speaker_count: 4, min_speaker_count: 4, model: latest_long, profanity_filter: true, speech_context: [{boost: 1, phrases: [string]}], transcription_engine: Google, use_enhanced: true}",
			"--transcription-config.transcription-tracks", "both",
			"--webhook-retries-policies", "{call.hangup: {retries_ms: [1000, 2000, 5000]}}",
			"--webhook-url", "https://www.example.com/server-b/",
			"--webhook-url-method", "POST",
			"--webhook-urls", "{call.hangup: [https://www.example.com/webhooks/hangup], call.bridge: [https://www.example.com/webhooks/bridge]}",
			"--webhook-urls-method", "POST",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"connection_id: 7267xxxxxxxxxxxxxx\n" +
			"from: '+18005550101'\n" +
			"to: +18005550100 or sip:username@sip.telnyx.com;secure=srtp\n" +
			"answering_machine_detection: detect\n" +
			"answering_machine_detection_config:\n" +
			"  after_greeting_silence_millis: 1000\n" +
			"  beep_detection_profile: freq_only\n" +
			"  beep_max_frequency_hz: 2000\n" +
			"  beep_min_frequency_hz: 550\n" +
			"  beep_min_tone_duration_millis: 300\n" +
			"  beep_spectral_confirmation: true\n" +
			"  beep_spectral_min_purity: 0.8\n" +
			"  beep_spectral_reject_fax_cng: true\n" +
			"  beep_spectral_window_millis: 100\n" +
			"  between_words_silence_millis: 1000\n" +
			"  greeting_duration_millis: 1000\n" +
			"  greeting_silence_duration_millis: 2000\n" +
			"  greeting_total_analysis_time_millis: 50000\n" +
			"  initial_silence_millis: 1000\n" +
			"  maximum_number_of_words: 1000\n" +
			"  maximum_word_length_millis: 2000\n" +
			"  prompt_end_timeout_millis: 30000\n" +
			"  silence_threshold: 512\n" +
			"  total_analysis_time_millis: 5000\n" +
			"assistant:\n" +
			"  id: id\n" +
			"  dynamic_variables:\n" +
			"    customer_name: John\n" +
			"    account_id: ACC-12345\n" +
			"  external_llm:\n" +
			"    authentication_method: token\n" +
			"    base_url: base_url\n" +
			"    certificate_ref: certificate_ref\n" +
			"    forward_metadata: true\n" +
			"    llm_api_key_ref: llm_api_key_ref\n" +
			"    model: model\n" +
			"    token_retrieval_url: token_retrieval_url\n" +
			"  fallback_config:\n" +
			"    external_llm:\n" +
			"      authentication_method: token\n" +
			"      base_url: base_url\n" +
			"      certificate_ref: certificate_ref\n" +
			"      forward_metadata: true\n" +
			"      llm_api_key_ref: llm_api_key_ref\n" +
			"      model: model\n" +
			"      token_retrieval_url: token_retrieval_url\n" +
			"    llm_api_key_ref: llm_api_key_ref\n" +
			"    model: model\n" +
			"  greeting: greeting\n" +
			"  instructions: You are a friendly voice assistant.\n" +
			"  llm_api_key_ref: my_llm_api_key\n" +
			"  mcp_servers:\n" +
			"    - foo: bar\n" +
			"  model: gpt-4o\n" +
			"  name: name\n" +
			"  observability_settings:\n" +
			"    foo: bar\n" +
			"  openai_api_key_ref: my_openai_api_key\n" +
			"  tools:\n" +
			"    - book_appointment:\n" +
			"        api_key_ref: my_calcom_api_key\n" +
			"        event_type_id: 0\n" +
			"        attendee_name: attendee_name\n" +
			"        attendee_timezone: attendee_timezone\n" +
			"      type: book_appointment\n" +
			"  transcription:\n" +
			"    api_key_ref: api_key_ref\n" +
			"    language: language\n" +
			"    model: distil-whisper/distil-large-v2\n" +
			"  voice_settings:\n" +
			"    voice: voice\n" +
			"    api_key_ref: api_key_ref\n" +
			"    background_audio:\n" +
			"      type: predefined_media\n" +
			"      value: silence\n" +
			"      volume: 0.1\n" +
			"    expressive_mode: true\n" +
			"    language_boost: auto\n" +
			"    similarity_boost: 0\n" +
			"    speed: 0\n" +
			"    style: 0\n" +
			"    temperature: 0\n" +
			"    use_speaker_boost: true\n" +
			"    voice_speed: 0\n" +
			"audio_url: http://www.example.com/sounds/greeting.wav\n" +
			"billing_group_id: f5586561-8ff0-4291-a0ac-84fe544797bd\n" +
			"bridge_intent: true\n" +
			"bridge_on_answer: true\n" +
			"client_state: aGF2ZSBhIG5pY2UgZGF5ID1d\n" +
			"command_id: 891510ac-f3e4-11e8-af5b-de00688a4901\n" +
			"conference_config:\n" +
			"  id: 0ccc7b54-4df3-4bca-a65a-3da1ecc777f0\n" +
			"  beep_enabled: on_exit\n" +
			"  conference_name: telnyx-conference\n" +
			"  early_media: false\n" +
			"  end_conference_on_exit: true\n" +
			"  hold: true\n" +
			"  hold_audio_url: http://example.com/message.wav\n" +
			"  hold_media_name: my_media_uploaded_to_media_storage_api\n" +
			"  mute: true\n" +
			"  soft_end_conference_on_exit: true\n" +
			"  start_conference_on_create: false\n" +
			"  start_conference_on_enter: true\n" +
			"  supervisor_role: whisper\n" +
			"  whisper_call_control_ids:\n" +
			"    - v2:Sg1xxxQ_U3ixxxyXT_VDNI3xxxazZdg6Vxxxs4-GNYxxxVaJPOhFMRQ\n" +
			"    - v2:qqpb0mmvd-ovhhBr0BUQQn0fld5jIboaaX3-De0DkqXHzbf8d75xkw\n" +
			"conversation_relay_config:\n" +
			"  url: wss://example.com/conversation-relay\n" +
			"  custom_parameters:\n" +
			"    customer_id: bar\n" +
			"  dtmf_detection: true\n" +
			"  events:\n" +
			"    - speaker-events\n" +
			"    - tokens-played\n" +
			"  greeting: Hi! Ask me anything!\n" +
			"  interruptible: speech\n" +
			"  interruptible_greeting: dtmf\n" +
			"  interruption_settings:\n" +
			"    enable: true\n" +
			"    interruptible: speech\n" +
			"    interruptible_greeting: speech\n" +
			"    welcome_greeting_interruptible: speech\n" +
			"  language: en-US\n" +
			"  languages:\n" +
			"    - language: en-US\n" +
			"      speech_model: nova-3\n" +
			"      transcription_engine: Deepgram\n" +
			"      transcription_engine_config:\n" +
			"        eager_eot_threshold: 0.5\n" +
			"        eot_threshold: 0.5\n" +
			"        interim_results: true\n" +
			"      transcription_provider: Deepgram\n" +
			"      tts_provider: telnyx\n" +
			"      voice: Telnyx.Ultra.alloy\n" +
			"      voice_settings:\n" +
			"        type: elevenlabs\n" +
			"        api_key_ref: my_elevenlabs_api_key\n" +
			"  provider: elevenlabs\n" +
			"  structured_provider:\n" +
			"    voice_id: bar\n" +
			"    model_id: bar\n" +
			"  transcription_engine: Google\n" +
			"  transcription_engine_config:\n" +
			"    eager_eot_threshold: 0.5\n" +
			"    eot_threshold: 0.5\n" +
			"    interim_results: true\n" +
			"  tts_provider: telnyx\n" +
			"  voice: Telnyx.KokoroTTS.af\n" +
			"  voice_settings:\n" +
			"    type: telnyx\n" +
			"    voice_speed: 1\n" +
			"custom_headers:\n" +
			"  - name: head_1\n" +
			"    value: val_1\n" +
			"  - name: head_2\n" +
			"    value: val_2\n" +
			"deepfake_detection:\n" +
			"  enabled: true\n" +
			"  rtp_timeout: 30\n" +
			"  timeout: 15\n" +
			"dialogflow_config:\n" +
			"  analyze_sentiment: false\n" +
			"  partial_automated_agent_reply: false\n" +
			"diversion: '+18005550101'\n" +
			"enable_dialogflow: false\n" +
			"enable_reconnect: true\n" +
			"from_display_name: Company Name\n" +
			"link_to: ilditnZK_eVysupV21KzmzN_sM29ygfauQojpm4BgFtfX5hXAcjotg==\n" +
			"media_encryption: SRTP\n" +
			"media_name: my_media_uploaded_to_media_storage_api\n" +
			"park_after_unbridge: self\n" +
			"preferred_codecs: G722,PCMU,PCMA,G729,OPUS,VP8,H264\n" +
			"prevent_double_bridge: true\n" +
			"privacy: id\n" +
			"record: record-from-answer\n" +
			"record_channels: single\n" +
			"record_custom_file_name: my_recording_file_name\n" +
			"record_format: wav\n" +
			"record_max_length: 1000\n" +
			"record_redaction:\n" +
			"  - pci\n" +
			"  - pii\n" +
			"record_timeout_secs: 100\n" +
			"record_track: outbound\n" +
			"record_trim: trim-silence\n" +
			"retry_on_timeout: true\n" +
			"route_to_mobile: true\n" +
			"send_digits_on_answer: wwww200\n" +
			"send_silence_when_idle: true\n" +
			"sip_auth_password: password\n" +
			"sip_auth_username: username\n" +
			"sip_headers:\n" +
			"  - name: User-to-User\n" +
			"    value: '12345'\n" +
			"sip_region: Canada\n" +
			"sip_transport_protocol: TLS\n" +
			"sound_modifications:\n" +
			"  octaves: 0.1\n" +
			"  pitch: 0.8\n" +
			"  semitone: -2\n" +
			"  track: both\n" +
			"stream_auth_token: your-auth-token\n" +
			"stream_bidirectional_codec: G722\n" +
			"stream_bidirectional_mode: rtp\n" +
			"stream_bidirectional_sampling_rate: 16000\n" +
			"stream_bidirectional_target_legs: both\n" +
			"stream_codec: PCMA\n" +
			"stream_establish_before_call_originate: true\n" +
			"stream_track: both_tracks\n" +
			"stream_url: wss://www.example.com/websocket\n" +
			"supervise_call_control_id: v3:MdI91X4lWFEs7IgbBEOT9M4AigoY08M0WWZFISt1Yw2axZ_IiE4pqg\n" +
			"supervisor_role: barge\n" +
			"time_limit_secs: 60\n" +
			"timeout_secs: 60\n" +
			"transcription: true\n" +
			"transcription_config:\n" +
			"  client_state: aGF2ZSBhIG5pY2UgZGF5ID1d\n" +
			"  command_id: 891510ac-f3e4-11e8-af5b-de00688a4901\n" +
			"  transcription_engine: Google\n" +
			"  transcription_engine_config:\n" +
			"    enable_speaker_diarization: true\n" +
			"    hints:\n" +
			"      - string\n" +
			"    interim_results: true\n" +
			"    language: en\n" +
			"    max_speaker_count: 4\n" +
			"    min_speaker_count: 4\n" +
			"    model: latest_long\n" +
			"    profanity_filter: true\n" +
			"    speech_context:\n" +
			"      - boost: 1\n" +
			"        phrases:\n" +
			"          - string\n" +
			"    transcription_engine: Google\n" +
			"    use_enhanced: true\n" +
			"  transcription_tracks: both\n" +
			"webhook_retries_policies:\n" +
			"  call.hangup:\n" +
			"    retries_ms:\n" +
			"      - 1000\n" +
			"      - 2000\n" +
			"      - 5000\n" +
			"webhook_url: https://www.example.com/server-b/\n" +
			"webhook_url_method: POST\n" +
			"webhook_urls:\n" +
			"  call.hangup:\n" +
			"    - https://www.example.com/webhooks/hangup\n" +
			"  call.bridge:\n" +
			"    - https://www.example.com/webhooks/bridge\n" +
			"webhook_urls_method: POST\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"calls", "dial",
		)
	})
}

func TestCallsRetrieveStatus(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"calls", "retrieve-status",
			"--call-control-id", "call_control_id",
		)
	})
}
