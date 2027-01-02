// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestUacConnectionsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "create",
			"--connection-name", "my name",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=false",
			"--confirm-blind-transfer=false",
			"--default-on-hold-comfort-noise-enabled=false",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--external-uac-settings", "{auth_username: auth8492, expiration_sec: 600, from_user: '8492', outbound_proxy: outbound.sip-pbx.acme.example:5061, password: testtesttest, proxy: sip-pbx.acme.example, secure_media: auto, transport: TLS, user_agent: Telnyx-Usage-Voice-Trunk/1.0, username: ext8492}",
			"--inbound", "{ani_number_format: +E.164, channel_limit: 10, codecs: [G722], default_routing_method: sequential, dnis_number_format: +e164, generate_ringback_tone: true, isup_headers_enabled: true, prack_enabled: true, shaken_stir_enabled: true, simultaneous_ringing: disabled, sip_compact_headers_enabled: true, sip_region: US, timeout_1xx_secs: 10, timeout_2xx_secs: 20}",
			"--internal-uac-settings", "{destination_uri: 14155550123@acme.sip.telnyx.com}",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer", "{enable_jitter_buffer: true, jitterbuffer_msec_max: 200, jitterbuffer_msec_min: 60}",
			"--noise-suppression", "both",
			"--noise-suppression-details", "{attenuation_limit: 80, engine: deep_filter_net}",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound", "{ani_override: always, ani_override_type: always, call_parking_enabled: true, channel_limit: 10, generate_ringback_tone: true, instant_ringback_enabled: true, localization: US, outbound_voice_profile_id: '1293384261075731499', t38_reinvite_source: customer}",
			"--password", "my123secure456password789",
			"--rtcp-settings", "{capture_enabled: true, port: rtcp-mux, report_frequency_secs: 10}",
			"--sip-uri-calling-preference", "disabled",
			"--tag", "tag1",
			"--tag", "tag2",
			"--user-name", "myusername123",
			"--webhook-api-version", "1",
			"--webhook-event-failover-url", "https://failover.example.com",
			"--webhook-event-url", "https://example.com",
			"--webhook-timeout-secs", "25",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(uacConnectionsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "create",
			"--connection-name", "my name",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=false",
			"--confirm-blind-transfer=false",
			"--default-on-hold-comfort-noise-enabled=false",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--external-uac-settings.auth-username", "auth8492",
			"--external-uac-settings.expiration-sec", "600",
			"--external-uac-settings.from-user", "8492",
			"--external-uac-settings.outbound-proxy", "outbound.sip-pbx.acme.example:5061",
			"--external-uac-settings.password", "testtesttest",
			"--external-uac-settings.proxy", "sip-pbx.acme.example",
			"--external-uac-settings.secure-media", "auto",
			"--external-uac-settings.transport", "TLS",
			"--external-uac-settings.user-agent", "Telnyx-Usage-Voice-Trunk/1.0",
			"--external-uac-settings.username", "ext8492",
			"--inbound.ani-number-format", "+E.164",
			"--inbound.channel-limit", "10",
			"--inbound.codecs", "[G722]",
			"--inbound.default-routing-method", "sequential",
			"--inbound.dnis-number-format", "+e164",
			"--inbound.generate-ringback-tone=true",
			"--inbound.isup-headers-enabled=true",
			"--inbound.prack-enabled=true",
			"--inbound.shaken-stir-enabled=true",
			"--inbound.simultaneous-ringing", "disabled",
			"--inbound.sip-compact-headers-enabled=true",
			"--inbound.sip-region", "US",
			"--inbound.timeout-1xx-secs", "10",
			"--inbound.timeout-2xx-secs", "20",
			"--internal-uac-settings.destination-uri", "14155550123@acme.sip.telnyx.com",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer.enable-jitter-buffer=true",
			"--jitter-buffer.jitterbuffer-msec-max", "200",
			"--jitter-buffer.jitterbuffer-msec-min", "60",
			"--noise-suppression", "both",
			"--noise-suppression-details.attenuation-limit", "80",
			"--noise-suppression-details.engine", "deep_filter_net",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound.ani-override", "always",
			"--outbound.ani-override-type", "always",
			"--outbound.call-parking-enabled=true",
			"--outbound.channel-limit", "10",
			"--outbound.generate-ringback-tone=true",
			"--outbound.instant-ringback-enabled=true",
			"--outbound.localization", "US",
			"--outbound.outbound-voice-profile-id", "1293384261075731499",
			"--outbound.t38-reinvite-source", "customer",
			"--password", "my123secure456password789",
			"--rtcp-settings.capture-enabled=true",
			"--rtcp-settings.port", "rtcp-mux",
			"--rtcp-settings.report-frequency-secs", "10",
			"--sip-uri-calling-preference", "disabled",
			"--tag", "tag1",
			"--tag", "tag2",
			"--user-name", "myusername123",
			"--webhook-api-version", "1",
			"--webhook-event-failover-url", "https://failover.example.com",
			"--webhook-event-url", "https://example.com",
			"--webhook-timeout-secs", "25",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"connection_name: my name\n" +
			"active: true\n" +
			"anchorsite_override: Latency\n" +
			"android_push_credential_id: 06b09dfd-7154-4980-8b75-cebf7a9d4f8e\n" +
			"bridge_generate_comfort_noise_on_cn: false\n" +
			"call_cost_in_webhooks: false\n" +
			"confirm_blind_transfer: false\n" +
			"default_on_hold_comfort_noise_enabled: false\n" +
			"dtmf_type: RFC 2833\n" +
			"encode_contact_header_enabled: true\n" +
			"encrypted_media: SRTP\n" +
			"external_uac_settings:\n" +
			"  auth_username: auth8492\n" +
			"  expiration_sec: 600\n" +
			"  from_user: '8492'\n" +
			"  outbound_proxy: outbound.sip-pbx.acme.example:5061\n" +
			"  password: testtesttest\n" +
			"  proxy: sip-pbx.acme.example\n" +
			"  secure_media: auto\n" +
			"  transport: TLS\n" +
			"  user_agent: Telnyx-Usage-Voice-Trunk/1.0\n" +
			"  username: ext8492\n" +
			"inbound:\n" +
			"  ani_number_format: +E.164\n" +
			"  channel_limit: 10\n" +
			"  codecs:\n" +
			"    - G722\n" +
			"  default_routing_method: sequential\n" +
			"  dnis_number_format: +e164\n" +
			"  generate_ringback_tone: true\n" +
			"  isup_headers_enabled: true\n" +
			"  prack_enabled: true\n" +
			"  shaken_stir_enabled: true\n" +
			"  simultaneous_ringing: disabled\n" +
			"  sip_compact_headers_enabled: true\n" +
			"  sip_region: US\n" +
			"  timeout_1xx_secs: 10\n" +
			"  timeout_2xx_secs: 20\n" +
			"internal_uac_settings:\n" +
			"  destination_uri: 14155550123@acme.sip.telnyx.com\n" +
			"ios_push_credential_id: ec0c8e5d-439e-4620-a0c1-9d9c8d02a836\n" +
			"jitter_buffer:\n" +
			"  enable_jitter_buffer: true\n" +
			"  jitterbuffer_msec_max: 200\n" +
			"  jitterbuffer_msec_min: 60\n" +
			"noise_suppression: both\n" +
			"noise_suppression_details:\n" +
			"  attenuation_limit: 80\n" +
			"  engine: deep_filter_net\n" +
			"onnet_t38_passthrough_enabled: true\n" +
			"outbound:\n" +
			"  ani_override: always\n" +
			"  ani_override_type: always\n" +
			"  call_parking_enabled: true\n" +
			"  channel_limit: 10\n" +
			"  generate_ringback_tone: true\n" +
			"  instant_ringback_enabled: true\n" +
			"  localization: US\n" +
			"  outbound_voice_profile_id: '1293384261075731499'\n" +
			"  t38_reinvite_source: customer\n" +
			"password: my123secure456password789\n" +
			"rtcp_settings:\n" +
			"  capture_enabled: true\n" +
			"  port: rtcp-mux\n" +
			"  report_frequency_secs: 10\n" +
			"sip_uri_calling_preference: disabled\n" +
			"tags:\n" +
			"  - tag1\n" +
			"  - tag2\n" +
			"user_name: myusername123\n" +
			"webhook_api_version: '1'\n" +
			"webhook_event_failover_url: https://failover.example.com\n" +
			"webhook_event_url: https://example.com\n" +
			"webhook_timeout_secs: 25\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"uac-connections", "create",
		)
	})
}

func TestUacConnectionsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "retrieve",
			"--id", "id",
		)
	})
}

func TestUacConnectionsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "update",
			"--id", "id",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=false",
			"--confirm-blind-transfer=false",
			"--connection-name", "my name",
			"--default-on-hold-comfort-noise-enabled=false",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--external-uac-settings", "{auth_username: auth8492, expiration_sec: 600, from_user: '8492', outbound_proxy: outbound.sip-pbx.acme.example:5061, password: testtesttest, proxy: sip-pbx.acme.example, secure_media: auto, transport: TLS, user_agent: null, username: ext8492}",
			"--inbound", "{ani_number_format: +E.164, channel_limit: 10, codecs: [G722], default_routing_method: sequential, dnis_number_format: +e164, generate_ringback_tone: true, isup_headers_enabled: true, prack_enabled: true, shaken_stir_enabled: true, simultaneous_ringing: disabled, sip_compact_headers_enabled: true, sip_region: US, timeout_1xx_secs: 10, timeout_2xx_secs: 20}",
			"--internal-uac-settings", "{destination_uri: 14155550123@acme.sip.telnyx.com}",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer", "{enable_jitter_buffer: true, jitterbuffer_msec_max: 200, jitterbuffer_msec_min: 60}",
			"--noise-suppression", "both",
			"--noise-suppression-details", "{attenuation_limit: 80, engine: deep_filter_net}",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound", "{ani_override: always, ani_override_type: always, call_parking_enabled: true, channel_limit: 10, generate_ringback_tone: true, instant_ringback_enabled: true, localization: US, outbound_voice_profile_id: '1293384261075731499', t38_reinvite_source: customer}",
			"--password", "my123secure456password789",
			"--rtcp-settings", "{capture_enabled: true, port: rtcp-mux, report_frequency_secs: 10}",
			"--sip-uri-calling-preference", "disabled",
			"--tag", "tag1",
			"--tag", "tag2",
			"--user-name", "myusername123",
			"--webhook-api-version", "1",
			"--webhook-event-failover-url", "https://failover.example.com",
			"--webhook-event-url", "https://example.com",
			"--webhook-timeout-secs", "25",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(uacConnectionsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "update",
			"--id", "id",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=false",
			"--confirm-blind-transfer=false",
			"--connection-name", "my name",
			"--default-on-hold-comfort-noise-enabled=false",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--external-uac-settings.auth-username", "auth8492",
			"--external-uac-settings.expiration-sec", "600",
			"--external-uac-settings.from-user", "8492",
			"--external-uac-settings.outbound-proxy", "outbound.sip-pbx.acme.example:5061",
			"--external-uac-settings.password", "testtesttest",
			"--external-uac-settings.proxy", "sip-pbx.acme.example",
			"--external-uac-settings.secure-media", "auto",
			"--external-uac-settings.transport", "TLS",
			"--external-uac-settings.user-agent", "null",
			"--external-uac-settings.username", "ext8492",
			"--inbound.ani-number-format", "+E.164",
			"--inbound.channel-limit", "10",
			"--inbound.codecs", "[G722]",
			"--inbound.default-routing-method", "sequential",
			"--inbound.dnis-number-format", "+e164",
			"--inbound.generate-ringback-tone=true",
			"--inbound.isup-headers-enabled=true",
			"--inbound.prack-enabled=true",
			"--inbound.shaken-stir-enabled=true",
			"--inbound.simultaneous-ringing", "disabled",
			"--inbound.sip-compact-headers-enabled=true",
			"--inbound.sip-region", "US",
			"--inbound.timeout-1xx-secs", "10",
			"--inbound.timeout-2xx-secs", "20",
			"--internal-uac-settings.destination-uri", "14155550123@acme.sip.telnyx.com",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer.enable-jitter-buffer=true",
			"--jitter-buffer.jitterbuffer-msec-max", "200",
			"--jitter-buffer.jitterbuffer-msec-min", "60",
			"--noise-suppression", "both",
			"--noise-suppression-details.attenuation-limit", "80",
			"--noise-suppression-details.engine", "deep_filter_net",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound.ani-override", "always",
			"--outbound.ani-override-type", "always",
			"--outbound.call-parking-enabled=true",
			"--outbound.channel-limit", "10",
			"--outbound.generate-ringback-tone=true",
			"--outbound.instant-ringback-enabled=true",
			"--outbound.localization", "US",
			"--outbound.outbound-voice-profile-id", "1293384261075731499",
			"--outbound.t38-reinvite-source", "customer",
			"--password", "my123secure456password789",
			"--rtcp-settings.capture-enabled=true",
			"--rtcp-settings.port", "rtcp-mux",
			"--rtcp-settings.report-frequency-secs", "10",
			"--sip-uri-calling-preference", "disabled",
			"--tag", "tag1",
			"--tag", "tag2",
			"--user-name", "myusername123",
			"--webhook-api-version", "1",
			"--webhook-event-failover-url", "https://failover.example.com",
			"--webhook-event-url", "https://example.com",
			"--webhook-timeout-secs", "25",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"active: true\n" +
			"anchorsite_override: Latency\n" +
			"android_push_credential_id: 06b09dfd-7154-4980-8b75-cebf7a9d4f8e\n" +
			"bridge_generate_comfort_noise_on_cn: false\n" +
			"call_cost_in_webhooks: false\n" +
			"confirm_blind_transfer: false\n" +
			"connection_name: my name\n" +
			"default_on_hold_comfort_noise_enabled: false\n" +
			"dtmf_type: RFC 2833\n" +
			"encode_contact_header_enabled: true\n" +
			"encrypted_media: SRTP\n" +
			"external_uac_settings:\n" +
			"  auth_username: auth8492\n" +
			"  expiration_sec: 600\n" +
			"  from_user: '8492'\n" +
			"  outbound_proxy: outbound.sip-pbx.acme.example:5061\n" +
			"  password: testtesttest\n" +
			"  proxy: sip-pbx.acme.example\n" +
			"  secure_media: auto\n" +
			"  transport: TLS\n" +
			"  user_agent: null\n" +
			"  username: ext8492\n" +
			"inbound:\n" +
			"  ani_number_format: +E.164\n" +
			"  channel_limit: 10\n" +
			"  codecs:\n" +
			"    - G722\n" +
			"  default_routing_method: sequential\n" +
			"  dnis_number_format: +e164\n" +
			"  generate_ringback_tone: true\n" +
			"  isup_headers_enabled: true\n" +
			"  prack_enabled: true\n" +
			"  shaken_stir_enabled: true\n" +
			"  simultaneous_ringing: disabled\n" +
			"  sip_compact_headers_enabled: true\n" +
			"  sip_region: US\n" +
			"  timeout_1xx_secs: 10\n" +
			"  timeout_2xx_secs: 20\n" +
			"internal_uac_settings:\n" +
			"  destination_uri: 14155550123@acme.sip.telnyx.com\n" +
			"ios_push_credential_id: ec0c8e5d-439e-4620-a0c1-9d9c8d02a836\n" +
			"jitter_buffer:\n" +
			"  enable_jitter_buffer: true\n" +
			"  jitterbuffer_msec_max: 200\n" +
			"  jitterbuffer_msec_min: 60\n" +
			"noise_suppression: both\n" +
			"noise_suppression_details:\n" +
			"  attenuation_limit: 80\n" +
			"  engine: deep_filter_net\n" +
			"onnet_t38_passthrough_enabled: true\n" +
			"outbound:\n" +
			"  ani_override: always\n" +
			"  ani_override_type: always\n" +
			"  call_parking_enabled: true\n" +
			"  channel_limit: 10\n" +
			"  generate_ringback_tone: true\n" +
			"  instant_ringback_enabled: true\n" +
			"  localization: US\n" +
			"  outbound_voice_profile_id: '1293384261075731499'\n" +
			"  t38_reinvite_source: customer\n" +
			"password: my123secure456password789\n" +
			"rtcp_settings:\n" +
			"  capture_enabled: true\n" +
			"  port: rtcp-mux\n" +
			"  report_frequency_secs: 10\n" +
			"sip_uri_calling_preference: disabled\n" +
			"tags:\n" +
			"  - tag1\n" +
			"  - tag2\n" +
			"user_name: myusername123\n" +
			"webhook_api_version: '1'\n" +
			"webhook_event_failover_url: https://failover.example.com\n" +
			"webhook_event_url: https://example.com\n" +
			"webhook_timeout_secs: 25\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"uac-connections", "update",
			"--id", "id",
		)
	})
}

func TestUacConnectionsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "list",
			"--max-items", "10",
			"--filter", "{connection_name: {contains: contains}, fqdn: fqdn, outbound_voice_profile_id: '1293384261075731499'}",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "connection_name",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(uacConnectionsList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "list",
			"--max-items", "10",
			"--filter.connection-name", "{contains: contains}",
			"--filter.fqdn", "fqdn",
			"--filter.outbound-voice-profile-id", "1293384261075731499",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "connection_name",
		)
	})
}

func TestUacConnectionsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"uac-connections", "delete",
			"--id", "id",
		)
	})
}
