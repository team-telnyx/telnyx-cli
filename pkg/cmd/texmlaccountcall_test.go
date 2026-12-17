// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"testing"

	"github.com/team-telnyx/telnyx-cli/internal/mocktest"
)

func TestTexmlAccountsCallsRetrieve(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"texml:accounts:calls", "retrieve",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--call-sid", "call_sid",
		)
	})
}

func TestTexmlAccountsCallsUpdate(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"texml:accounts:calls", "update",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--call-sid", "call_sid",
			"--fallback-method", "GET",
			"--fallback-url", "https://www.example.com/intruction-c.xml",
			"--method", "GET",
			"--status", "completed",
			"--status-callback", "https://www.example.com/callback",
			"--status-callback-method", "GET",
			"--texml", `<?xml version="1.0" encoding="UTF-8"?><Response><Say>Hello</Say></Response>`,
			"--url", "https://www.example.com/intruction-b.xml",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"FallbackMethod: GET\n" +
			"FallbackUrl: https://www.example.com/intruction-c.xml\n" +
			"Method: GET\n" +
			"Status: completed\n" +
			"StatusCallback: https://www.example.com/callback\n" +
			"StatusCallbackMethod: GET\n" +
			"Texml: <?xml version=\"1.0\" encoding=\"UTF-8\"?><Response><Say>Hello</Say></Response>\n" +
			"Url: https://www.example.com/intruction-b.xml\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"texml:accounts:calls", "update",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--call-sid", "call_sid",
		)
	})
}

func TestTexmlAccountsCallsCalls(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"texml:accounts:calls", "calls",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--body", "{Url: https://www.example.com/texml.xml, ApplicationSid: '1293384261075731499', AsyncAmd: true, AsyncAmdStatusCallback: https://www.example.com/callback, AsyncAmdStatusCallbackMethod: GET, CallerId: Info, CancelPlaybackOnDetectMessageEnd: false, CancelPlaybackOnMachineDetection: false, CustomHeaders: [{name: X-Custom-Header, value: custom-value}], DeepfakeDetection: Enable, DeepfakeDetectionCallbackMethod: GET, DeepfakeDetectionCallbackUrl: https://www.example.com/deepfake-callback, DetectionMode: Premium, FallbackUrl: https://www.example.com/instructions-fallback.xml, From: '+13120001234', MachineDetection: Enable, MachineDetectionBeepMaxFrequency: 2000, MachineDetectionBeepMinFrequency: 550, MachineDetectionBeepMinToneDuration: 300, MachineDetectionBeepProfile: freq_only, MachineDetectionBeepSpectralConfirmation: true, MachineDetectionBeepSpectralMinPurity: 0.8, MachineDetectionBeepSpectralRejectFaxCng: true, MachineDetectionBeepSpectralWindow: 100, MachineDetectionPromptEndTimeout: 30000, MachineDetectionSilenceTimeout: 2000, MachineDetectionSpeechEndThreshold: 2000, MachineDetectionSpeechThreshold: 2000, MachineDetectionTimeout: 5000, MediaEncryption: disabled, PreferredCodecs: 'PCMA,PCMU', Record: false, RecordingChannels: dual, RecordingRedaction: 'pci,pii', RecordingStatusCallback: https://example.com/recording_status_callback, RecordingStatusCallbackEvent: in-progress completed absent, RecordingStatusCallbackMethod: GET, RecordingTimeout: 5, RecordingTrack: inbound, SendDigits: wwww1234#, SendRecordingUrl: false, SipAuthPassword: '1234', SipAuthUsername: user, SipRegion: Canada, StatusCallback: https://www.example.com/statuscallback-listener, StatusCallbackEvent: initiated answered, StatusCallbackMethod: GET, StreamAuthToken: your-auth-token, StreamBidirectionalCodec: G722, StreamBidirectionalMode: rtp, StreamBidirectionalSamplingRate: 16000, StreamCodec: PCMA, StreamEstablishBeforeCallOriginate: true, StreamTrack: both_tracks, StreamUrl: wss://www.example.com/websocket, SuperviseCallSid: v3:MdI91X4lWFEs7IgbBEOT9M4AigoY08M0WWZFISt1Yw2axZ_IiE4pqg, SupervisingRole: monitor, Texml: Texml, TimeLimit: 3600, Timeout: 60, To: '+13121230000', Trim: trim-silence, UrlMethod: GET}",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"Url: https://www.example.com/texml.xml\n" +
			"ApplicationSid: '1293384261075731499'\n" +
			"AsyncAmd: true\n" +
			"AsyncAmdStatusCallback: https://www.example.com/callback\n" +
			"AsyncAmdStatusCallbackMethod: GET\n" +
			"CallerId: Info\n" +
			"CancelPlaybackOnDetectMessageEnd: false\n" +
			"CancelPlaybackOnMachineDetection: false\n" +
			"CustomHeaders:\n" +
			"  - name: X-Custom-Header\n" +
			"    value: custom-value\n" +
			"DeepfakeDetection: Enable\n" +
			"DeepfakeDetectionCallbackMethod: GET\n" +
			"DeepfakeDetectionCallbackUrl: https://www.example.com/deepfake-callback\n" +
			"DetectionMode: Premium\n" +
			"FallbackUrl: https://www.example.com/instructions-fallback.xml\n" +
			"From: '+13120001234'\n" +
			"MachineDetection: Enable\n" +
			"MachineDetectionBeepMaxFrequency: 2000\n" +
			"MachineDetectionBeepMinFrequency: 550\n" +
			"MachineDetectionBeepMinToneDuration: 300\n" +
			"MachineDetectionBeepProfile: freq_only\n" +
			"MachineDetectionBeepSpectralConfirmation: true\n" +
			"MachineDetectionBeepSpectralMinPurity: 0.8\n" +
			"MachineDetectionBeepSpectralRejectFaxCng: true\n" +
			"MachineDetectionBeepSpectralWindow: 100\n" +
			"MachineDetectionPromptEndTimeout: 30000\n" +
			"MachineDetectionSilenceTimeout: 2000\n" +
			"MachineDetectionSpeechEndThreshold: 2000\n" +
			"MachineDetectionSpeechThreshold: 2000\n" +
			"MachineDetectionTimeout: 5000\n" +
			"MediaEncryption: disabled\n" +
			"PreferredCodecs: PCMA,PCMU\n" +
			"Record: false\n" +
			"RecordingChannels: dual\n" +
			"RecordingRedaction: pci,pii\n" +
			"RecordingStatusCallback: https://example.com/recording_status_callback\n" +
			"RecordingStatusCallbackEvent: in-progress completed absent\n" +
			"RecordingStatusCallbackMethod: GET\n" +
			"RecordingTimeout: 5\n" +
			"RecordingTrack: inbound\n" +
			"SendDigits: wwww1234#\n" +
			"SendRecordingUrl: false\n" +
			"SipAuthPassword: '1234'\n" +
			"SipAuthUsername: user\n" +
			"SipRegion: Canada\n" +
			"StatusCallback: https://www.example.com/statuscallback-listener\n" +
			"StatusCallbackEvent: initiated answered\n" +
			"StatusCallbackMethod: GET\n" +
			"StreamAuthToken: your-auth-token\n" +
			"StreamBidirectionalCodec: G722\n" +
			"StreamBidirectionalMode: rtp\n" +
			"StreamBidirectionalSamplingRate: 16000\n" +
			"StreamCodec: PCMA\n" +
			"StreamEstablishBeforeCallOriginate: true\n" +
			"StreamTrack: both_tracks\n" +
			"StreamUrl: wss://www.example.com/websocket\n" +
			"SuperviseCallSid: v3:MdI91X4lWFEs7IgbBEOT9M4AigoY08M0WWZFISt1Yw2axZ_IiE4pqg\n" +
			"SupervisingRole: monitor\n" +
			"Texml: Texml\n" +
			"TimeLimit: 3600\n" +
			"Timeout: 60\n" +
			"To: '+13121230000'\n" +
			"Trim: trim-silence\n" +
			"UrlMethod: GET\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"texml:accounts:calls", "calls",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
		)
	})
}

func TestTexmlAccountsCallsRetrieveCalls(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"texml:accounts:calls", "retrieve-calls",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--end-time", "EndTime",
			"--end-time-lt", "EndTime<",
			"--end-time-gt", "EndTime>",
			"--from", "From",
			"--page", "0",
			"--page-size", "0",
			"--page-token", "PageToken",
			"--start-time", "StartTime",
			"--start-time-lt", "StartTime<",
			"--start-time-gt", "StartTime>",
			"--status", "canceled",
			"--to", "To",
		)
	})
}

func TestTexmlAccountsCallsSiprecJson(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"texml:accounts:calls", "siprec-json",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--call-sid", "call_sid",
			"--connector-name", "my_connector",
			"--include-metadata-custom-headers=true",
			"--name", "my_siprec_session",
			"--secure=true",
			"--session-timeout-secs", "900",
			"--sip-transport", "tcp",
			"--status-callback", "https://www.example.com/callback",
			"--status-callback-method", "GET",
			"--track", "both_tracks",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"ConnectorName: my_connector\n" +
			"IncludeMetadataCustomHeaders: true\n" +
			"Name: my_siprec_session\n" +
			"Secure: true\n" +
			"SessionTimeoutSecs: 900\n" +
			"SipTransport: tcp\n" +
			"StatusCallback: https://www.example.com/callback\n" +
			"StatusCallbackMethod: GET\n" +
			"Track: both_tracks\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"texml:accounts:calls", "siprec-json",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--call-sid", "call_sid",
		)
	})
}

func TestTexmlAccountsCallsStreamsJson(t *testing.T) {
	t.Skip("Mock server tests are disabled")
	t.Run("regular flags", func(t *testing.T) {
		mocktest.TestRunMockTestWithFlags(
			t,
			"--api-key", "string",
			"texml:accounts:calls", "streams-json",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--call-sid", "call_sid",
			"--bidirectional-codec", "G722",
			"--bidirectional-mode", "rtp",
			"--name", "My stream",
			"--status-callback", "http://webhook.com/callback",
			"--status-callback-method", "GET",
			"--track", "both_tracks",
			"--url", "wss://www.example.com/websocket",
		)
	})

	t.Run("piping data", func(t *testing.T) {
		// Test piping YAML data over stdin
		pipeData := []byte("" +
			"BidirectionalCodec: G722\n" +
			"BidirectionalMode: rtp\n" +
			"Name: My stream\n" +
			"StatusCallback: http://webhook.com/callback\n" +
			"StatusCallbackMethod: GET\n" +
			"Track: both_tracks\n" +
			"Url: wss://www.example.com/websocket\n")
		mocktest.TestRunMockTestWithPipeAndFlags(
			t, pipeData,
			"--api-key", "string",
			"texml:accounts:calls", "streams-json",
			"--account-sid", "f5586561-8ff0-4291-a51b-c7dfe4139ff9",
			"--call-sid", "call_sid",
		)
	})
}
