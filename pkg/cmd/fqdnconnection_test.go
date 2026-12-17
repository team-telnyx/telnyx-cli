// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
)

func TestFqdnConnectionsCreate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "create",
			"--connection-name", "string",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=false",
			"--confirm-blind-transfer=false",
			"--default-on-hold-comfort-noise-enabled=true",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--inbound", "{ani_number_format: +E.164, channel_limit: 10, codecs: [G722], default_primary_fqdn_id: '1293384261075731497', default_routing_method: sequential, default_secondary_fqdn_id: '1293384261075731498', default_tertiary_fqdn_id: '1293384261075731499', dnis_number_format: +e164, generate_ringback_tone: true, isup_headers_enabled: true, prack_enabled: true, shaken_stir_enabled: true, sip_compact_headers_enabled: true, sip_region: US, sip_subdomain: string, sip_subdomain_receive_settings: only_my_connections, timeout_1xx_secs: 10, timeout_2xx_secs: 10}",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer", "{enable_jitter_buffer: true, jitterbuffer_msec_max: 200, jitterbuffer_msec_min: 60}",
			"--microsoft-teams-sbc=true",
			"--noise-suppression", "both",
			"--noise-suppression-details", "{attenuation_limit: 80, engine: deep_filter_net}",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound", "{ani_override: '+1234567890', ani_override_type: always, call_parking_enabled: true, channel_limit: 10, encrypted_media: SRTP, generate_ringback_tone: true, instant_ringback_enabled: true, ip_authentication_method: credential-authentication, ip_authentication_token: aBcD1234, localization: string, outbound_voice_profile_id: '1293384261075731499', t38_reinvite_source: customer, tech_prefix: '0123', timeout_1xx_secs: 10, timeout_2xx_secs: 10}",
			"--rtcp-settings", "{capture_enabled: true, port: rtcp-mux, report_frequency_secs: 10}",
			"--tag", "tag1",
			"--tag", "tag2",
			"--transfer-caller-id", "from-transferee",
			"--transport-protocol", "TLS",
			"--webhook-api-version", "1",
			"--webhook-event-failover-url", "https://failover.example.com",
			"--webhook-event-url", "https://example.com",
			"--webhook-timeout-secs", "25",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(fqdnConnectionsCreate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "create",
			"--connection-name", "string",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=false",
			"--confirm-blind-transfer=false",
			"--default-on-hold-comfort-noise-enabled=true",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--inbound.ani-number-format", "+E.164",
			"--inbound.channel-limit", "10",
			"--inbound.codecs", "[G722]",
			"--inbound.default-primary-fqdn-id", "1293384261075731497",
			"--inbound.default-routing-method", "sequential",
			"--inbound.default-secondary-fqdn-id", "1293384261075731498",
			"--inbound.default-tertiary-fqdn-id", "1293384261075731499",
			"--inbound.dnis-number-format", "+e164",
			"--inbound.generate-ringback-tone=true",
			"--inbound.isup-headers-enabled=true",
			"--inbound.prack-enabled=true",
			"--inbound.shaken-stir-enabled=true",
			"--inbound.sip-compact-headers-enabled=true",
			"--inbound.sip-region", "US",
			"--inbound.sip-subdomain", "string",
			"--inbound.sip-subdomain-receive-settings", "only_my_connections",
			"--inbound.timeout-1xx-secs", "10",
			"--inbound.timeout-2xx-secs", "10",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer.enable-jitter-buffer=true",
			"--jitter-buffer.jitterbuffer-msec-max", "200",
			"--jitter-buffer.jitterbuffer-msec-min", "60",
			"--microsoft-teams-sbc=true",
			"--noise-suppression", "both",
			"--noise-suppression-details.attenuation-limit", "80",
			"--noise-suppression-details.engine", "deep_filter_net",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound.ani-override", "+1234567890",
			"--outbound.ani-override-type", "always",
			"--outbound.call-parking-enabled=true",
			"--outbound.channel-limit", "10",
			"--outbound.encrypted-media", "SRTP",
			"--outbound.generate-ringback-tone=true",
			"--outbound.instant-ringback-enabled=true",
			"--outbound.ip-authentication-method", "credential-authentication",
			"--outbound.ip-authentication-token", "aBcD1234",
			"--outbound.localization", "string",
			"--outbound.outbound-voice-profile-id", "1293384261075731499",
			"--outbound.t38-reinvite-source", "customer",
			"--outbound.tech-prefix", "0123",
			"--outbound.timeout-1xx-secs", "10",
			"--outbound.timeout-2xx-secs", "10",
			"--rtcp-settings.capture-enabled=true",
			"--rtcp-settings.port", "rtcp-mux",
			"--rtcp-settings.report-frequency-secs", "10",
			"--tag", "tag1",
			"--tag", "tag2",
			"--transfer-caller-id", "from-transferee",
			"--transport-protocol", "TLS",
			"--webhook-api-version", "1",
			"--webhook-event-failover-url", "https://failover.example.com",
			"--webhook-event-url", "https://example.com",
			"--webhook-timeout-secs", "25",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"connection_name: string\n" +
			"active: true\n" +
			"anchorsite_override: Latency\n" +
			"android_push_credential_id: 06b09dfd-7154-4980-8b75-cebf7a9d4f8e\n" +
			"bridge_generate_comfort_noise_on_cn: false\n" +
			"call_cost_in_webhooks: false\n" +
			"confirm_blind_transfer: false\n" +
			"default_on_hold_comfort_noise_enabled: true\n" +
			"dtmf_type: RFC 2833\n" +
			"encode_contact_header_enabled: true\n" +
			"encrypted_media: SRTP\n" +
			"inbound:\n" +
			"  ani_number_format: +E.164\n" +
			"  channel_limit: 10\n" +
			"  codecs:\n" +
			"    - G722\n" +
			"  default_primary_fqdn_id: '1293384261075731497'\n" +
			"  default_routing_method: sequential\n" +
			"  default_secondary_fqdn_id: '1293384261075731498'\n" +
			"  default_tertiary_fqdn_id: '1293384261075731499'\n" +
			"  dnis_number_format: +e164\n" +
			"  generate_ringback_tone: true\n" +
			"  isup_headers_enabled: true\n" +
			"  prack_enabled: true\n" +
			"  shaken_stir_enabled: true\n" +
			"  sip_compact_headers_enabled: true\n" +
			"  sip_region: US\n" +
			"  sip_subdomain: string\n" +
			"  sip_subdomain_receive_settings: only_my_connections\n" +
			"  timeout_1xx_secs: 10\n" +
			"  timeout_2xx_secs: 10\n" +
			"ios_push_credential_id: ec0c8e5d-439e-4620-a0c1-9d9c8d02a836\n" +
			"jitter_buffer:\n" +
			"  enable_jitter_buffer: true\n" +
			"  jitterbuffer_msec_max: 200\n" +
			"  jitterbuffer_msec_min: 60\n" +
			"microsoft_teams_sbc: true\n" +
			"noise_suppression: both\n" +
			"noise_suppression_details:\n" +
			"  attenuation_limit: 80\n" +
			"  engine: deep_filter_net\n" +
			"onnet_t38_passthrough_enabled: true\n" +
			"outbound:\n" +
			"  ani_override: '+1234567890'\n" +
			"  ani_override_type: always\n" +
			"  call_parking_enabled: true\n" +
			"  channel_limit: 10\n" +
			"  encrypted_media: SRTP\n" +
			"  generate_ringback_tone: true\n" +
			"  instant_ringback_enabled: true\n" +
			"  ip_authentication_method: credential-authentication\n" +
			"  ip_authentication_token: aBcD1234\n" +
			"  localization: string\n" +
			"  outbound_voice_profile_id: '1293384261075731499'\n" +
			"  t38_reinvite_source: customer\n" +
			"  tech_prefix: '0123'\n" +
			"  timeout_1xx_secs: 10\n" +
			"  timeout_2xx_secs: 10\n" +
			"rtcp_settings:\n" +
			"  capture_enabled: true\n" +
			"  port: rtcp-mux\n" +
			"  report_frequency_secs: 10\n" +
			"tags:\n" +
			"  - tag1\n" +
			"  - tag2\n" +
			"transfer_caller_id: from-transferee\n" +
			"transport_protocol: TLS\n" +
			"webhook_api_version: '1'\n" +
			"webhook_event_failover_url: https://failover.example.com\n" +
			"webhook_event_url: https://example.com\n" +
			"webhook_timeout_secs: 25\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"fqdn-connections", "create",
		)
	})
}

func TestFqdnConnectionsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "retrieve",
			"--id", "1293384261075731499",
		)
	})
}

func TestFqdnConnectionsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "update",
			"--id", "1293384261075731499",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=true",
			"--confirm-blind-transfer=false",
			"--connection-name", "string",
			"--conversation-persistence=true",
			"--default-on-hold-comfort-noise-enabled=true",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--inbound", "{ani_number_format: +E.164, channel_limit: 10, codecs: [G722], default_primary_fqdn_id: '1293384261075731497', default_routing_method: sequential, default_secondary_fqdn_id: '1293384261075731498', default_tertiary_fqdn_id: '1293384261075731499', dnis_number_format: +e164, generate_ringback_tone: true, isup_headers_enabled: true, prack_enabled: true, shaken_stir_enabled: true, sip_compact_headers_enabled: true, sip_region: US, sip_subdomain: string, sip_subdomain_receive_settings: only_my_connections, timeout_1xx_secs: 10, timeout_2xx_secs: 10}",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer", "{enable_jitter_buffer: true, jitterbuffer_msec_max: 200, jitterbuffer_msec_min: 60}",
			"--noise-suppression", "both",
			"--noise-suppression-details", "{attenuation_limit: 80, engine: deep_filter_net}",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound", "{ani_override: ani_override, ani_override_type: normal, call_parking_enabled: true, channel_limit: 0, encrypted_media: SRTP, generate_ringback_tone: true, instant_ringback_enabled: true, ip_authentication_method: credential-authentication, ip_authentication_token: ip_authentication_token, localization: US, outbound_voice_profile_id: '1293384261075731499', t38_reinvite_source: telnyx, tech_prefix: tech_prefix, timeout_1xx_secs: 1, timeout_2xx_secs: 1}",
			"--rtcp-settings", "{capture_enabled: true, port: rtcp-mux, report_frequency_secs: 10}",
			"--tag", "tag1",
			"--tag", "tag2",
			"--transfer-caller-id", "from-transferee",
			"--transport-protocol", "TLS",
			"--webhook-api-version", "1",
			"--webhook-event-failover-url", "https://failover.example.com",
			"--webhook-event-url", "https://example.com",
			"--webhook-timeout-secs", "25",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(fqdnConnectionsUpdate)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "update",
			"--id", "1293384261075731499",
			"--active=true",
			"--anchorsite-override", "Latency",
			"--android-push-credential-id", "06b09dfd-7154-4980-8b75-cebf7a9d4f8e",
			"--bridge-generate-comfort-noise-on-cn=false",
			"--call-cost-in-webhooks=true",
			"--confirm-blind-transfer=false",
			"--connection-name", "string",
			"--conversation-persistence=true",
			"--default-on-hold-comfort-noise-enabled=true",
			"--dtmf-type", "RFC 2833",
			"--encode-contact-header-enabled=true",
			"--encrypted-media", "SRTP",
			"--inbound.ani-number-format", "+E.164",
			"--inbound.channel-limit", "10",
			"--inbound.codecs", "[G722]",
			"--inbound.default-primary-fqdn-id", "1293384261075731497",
			"--inbound.default-routing-method", "sequential",
			"--inbound.default-secondary-fqdn-id", "1293384261075731498",
			"--inbound.default-tertiary-fqdn-id", "1293384261075731499",
			"--inbound.dnis-number-format", "+e164",
			"--inbound.generate-ringback-tone=true",
			"--inbound.isup-headers-enabled=true",
			"--inbound.prack-enabled=true",
			"--inbound.shaken-stir-enabled=true",
			"--inbound.sip-compact-headers-enabled=true",
			"--inbound.sip-region", "US",
			"--inbound.sip-subdomain", "string",
			"--inbound.sip-subdomain-receive-settings", "only_my_connections",
			"--inbound.timeout-1xx-secs", "10",
			"--inbound.timeout-2xx-secs", "10",
			"--ios-push-credential-id", "ec0c8e5d-439e-4620-a0c1-9d9c8d02a836",
			"--jitter-buffer.enable-jitter-buffer=true",
			"--jitter-buffer.jitterbuffer-msec-max", "200",
			"--jitter-buffer.jitterbuffer-msec-min", "60",
			"--noise-suppression", "both",
			"--noise-suppression-details.attenuation-limit", "80",
			"--noise-suppression-details.engine", "deep_filter_net",
			"--onnet-t38-passthrough-enabled=true",
			"--outbound.ani-override", "ani_override",
			"--outbound.ani-override-type", "normal",
			"--outbound.call-parking-enabled=true",
			"--outbound.channel-limit", "0",
			"--outbound.encrypted-media", "SRTP",
			"--outbound.generate-ringback-tone=true",
			"--outbound.instant-ringback-enabled=true",
			"--outbound.ip-authentication-method", "credential-authentication",
			"--outbound.ip-authentication-token", "ip_authentication_token",
			"--outbound.localization", "US",
			"--outbound.outbound-voice-profile-id", "1293384261075731499",
			"--outbound.t38-reinvite-source", "telnyx",
			"--outbound.tech-prefix", "tech_prefix",
			"--outbound.timeout-1xx-secs", "1",
			"--outbound.timeout-2xx-secs", "1",
			"--rtcp-settings.capture-enabled=true",
			"--rtcp-settings.port", "rtcp-mux",
			"--rtcp-settings.report-frequency-secs", "10",
			"--tag", "tag1",
			"--tag", "tag2",
			"--transfer-caller-id", "from-transferee",
			"--transport-protocol", "TLS",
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
			"call_cost_in_webhooks: true\n" +
			"confirm_blind_transfer: false\n" +
			"connection_name: string\n" +
			"conversation_persistence: true\n" +
			"default_on_hold_comfort_noise_enabled: true\n" +
			"dtmf_type: RFC 2833\n" +
			"encode_contact_header_enabled: true\n" +
			"encrypted_media: SRTP\n" +
			"inbound:\n" +
			"  ani_number_format: +E.164\n" +
			"  channel_limit: 10\n" +
			"  codecs:\n" +
			"    - G722\n" +
			"  default_primary_fqdn_id: '1293384261075731497'\n" +
			"  default_routing_method: sequential\n" +
			"  default_secondary_fqdn_id: '1293384261075731498'\n" +
			"  default_tertiary_fqdn_id: '1293384261075731499'\n" +
			"  dnis_number_format: +e164\n" +
			"  generate_ringback_tone: true\n" +
			"  isup_headers_enabled: true\n" +
			"  prack_enabled: true\n" +
			"  shaken_stir_enabled: true\n" +
			"  sip_compact_headers_enabled: true\n" +
			"  sip_region: US\n" +
			"  sip_subdomain: string\n" +
			"  sip_subdomain_receive_settings: only_my_connections\n" +
			"  timeout_1xx_secs: 10\n" +
			"  timeout_2xx_secs: 10\n" +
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
			"  ani_override: ani_override\n" +
			"  ani_override_type: normal\n" +
			"  call_parking_enabled: true\n" +
			"  channel_limit: 0\n" +
			"  encrypted_media: SRTP\n" +
			"  generate_ringback_tone: true\n" +
			"  instant_ringback_enabled: true\n" +
			"  ip_authentication_method: credential-authentication\n" +
			"  ip_authentication_token: ip_authentication_token\n" +
			"  localization: US\n" +
			"  outbound_voice_profile_id: '1293384261075731499'\n" +
			"  t38_reinvite_source: telnyx\n" +
			"  tech_prefix: tech_prefix\n" +
			"  timeout_1xx_secs: 1\n" +
			"  timeout_2xx_secs: 1\n" +
			"rtcp_settings:\n" +
			"  capture_enabled: true\n" +
			"  port: rtcp-mux\n" +
			"  report_frequency_secs: 10\n" +
			"tags:\n" +
			"  - tag1\n" +
			"  - tag2\n" +
			"transfer_caller_id: from-transferee\n" +
			"transport_protocol: TLS\n" +
			"webhook_api_version: '1'\n" +
			"webhook_event_failover_url: https://failover.example.com\n" +
			"webhook_event_url: https://example.com\n" +
			"webhook_timeout_secs: 25\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"fqdn-connections", "update",
			"--id", "1293384261075731499",
		)
	})
}

func TestFqdnConnectionsList(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "list",
			"--max-items", "10",
			"--filter", "{connection_name: {contains: contains}, fqdn: fqdn, outbound_voice_profile_id: '1293384261075731499'}",
			"--page-number", "0",
			"--page-size", "0",
			"--sort", "connection_name",
		)
	})

	t.Run("inner flags", func(t *testing.T) {
		// Check that inner flags have been set up correctly
		requestflag.CheckInnerFlags(fqdnConnectionsList)

		// Alternative argument passing style using inner flags
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "list",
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

func TestFqdnConnectionsDelete(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"fqdn-connections", "delete",
			"--id", "1293384261075731499",
		)
	})
}
