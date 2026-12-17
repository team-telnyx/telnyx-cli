// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/team-telnyx/telnyx-cli/internal/apiquery"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var texmlInitiateAICall = requestflag.WithInnerFlags(cli.Command{
	Name:        "initiate-ai-call",
	Usage:       "Initiate an outbound AI call with warm-up support: Telnyx attempts to warm up\nthe assistant identified by `AIAssistantId` before placing the call and starts\nit automatically when the called party answers. Validates parameters, builds an\ninternal TeXML with an AI Assistant configuration, encodes instructions into\nclient state, and calls the dial API. The Twiml, Texml, and Url parameters are\nnot allowed and will result in a 422 error.",
	Description: "Initiate an outbound AI call with warm-up support: Telnyx attempts to warm up\nthe assistant identified by `AIAssistantId` before placing the call and starts\nit automatically when the called party answers. Validates parameters, builds an\ninternal TeXML with an AI Assistant configuration, encodes instructions into\nclient state, and calls the dial API. The Twiml, Texml, and Url parameters are\nnot allowed and will result in a 422 error.\n\n**Expected callback events:**\n\nStatus callbacks: `initiated`, `ringing`, `answered`, one terminal status\n(`completed`, `no-answer`, `busy`, `canceled`, or `failed`), then `analyzed`\nafter post-call processing completes.\n\nConversation callbacks: `conversation_created` and `conversation_ended`.\n\nRecording, AMD, transcription, and deepfake detection callbacks are only sent\nwhen those features are enabled.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "connection-id",
			Required:  true,
			PathParam: "connection_id",
		},
		&requestflag.Flag[string]{
			Name:     "ai-assistant-id",
			Usage:    "The ID of the AI assistant to use for the call. Telnyx attempts to warm up this assistant before the call is placed and starts it automatically when the called party answers.",
			Required: true,
			BodyPath: "AIAssistantId",
		},
		&requestflag.Flag[string]{
			Name:     "from",
			Usage:    "The phone number of the party initiating the call. Phone numbers are formatted with a `+` and country code.",
			Required: true,
			BodyPath: "From",
		},
		&requestflag.Flag[string]{
			Name:     "to",
			Usage:    "The phone number of the called party. Phone numbers are formatted with a `+` and country code.",
			Required: true,
			BodyPath: "To",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "ai-assistant-dynamic-variables",
			Usage:    "Key-value map of dynamic variables to pass to the AI assistant.",
			BodyPath: "AIAssistantDynamicVariables",
		},
		&requestflag.Flag[string]{
			Name:     "ai-assistant-version",
			Usage:    "The version of the AI assistant to use.",
			BodyPath: "AIAssistantVersion",
		},
		&requestflag.Flag[bool]{
			Name:     "async-amd",
			Usage:    "Select whether to perform answering machine detection in the background. By default execution is blocked until Answering Machine Detection is completed.",
			Default:  false,
			BodyPath: "AsyncAmd",
		},
		&requestflag.Flag[string]{
			Name:     "async-amd-status-callback",
			Usage:    "URL destination for Telnyx to send AMD callback events to for the call.",
			BodyPath: "AsyncAmdStatusCallback",
		},
		&requestflag.Flag[string]{
			Name:     "async-amd-status-callback-method",
			Usage:    "HTTP request type used for `AsyncAmdStatusCallback`.",
			Default:  "POST",
			BodyPath: "AsyncAmdStatusCallbackMethod",
		},
		&requestflag.Flag[string]{
			Name:     "caller-id",
			Usage:    "To be used as the caller id name (SIP From Display Name) presented to the destination (`To` number). The string should have a maximum of 128 characters, containing only letters, numbers, spaces, and `-_~!.+` special characters. If omitted, the display name will be the same as the number in the `From` field.",
			BodyPath: "CallerId",
		},
		&requestflag.Flag[string]{
			Name:     "conversation-callback",
			Usage:    "URL destination for Telnyx to send AI conversation callback events for this call. Events include `conversation_created` and `conversation_ended`.",
			BodyPath: "ConversationCallback",
		},
		&requestflag.Flag[string]{
			Name:     "conversation-callback-method",
			Usage:    "HTTP request type used for `ConversationCallback` and `ConversationCallbacks`.",
			Default:  "POST",
			BodyPath: "ConversationCallbackMethod",
		},
		&requestflag.Flag[[]string]{
			Name:     "conversation-callback",
			Usage:    "Array of URL destinations for AI conversation callback events for this call. Events include `conversation_created` and `conversation_ended`.",
			BodyPath: "ConversationCallbacks",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "custom-header",
			Usage:    "Custom HTTP headers to be sent with the call. Each header should be an object with 'name' and 'value' properties.",
			BodyPath: "CustomHeaders",
		},
		&requestflag.Flag[string]{
			Name:     "detection-mode",
			Usage:    "Allows you to choose between Regular, Premium, and PremiumCallScreening detections. See https://developers.telnyx.com/docs/voice/programmable-voice/answering-machine-detection",
			Default:  "Regular",
			BodyPath: "DetectionMode",
		},
		&requestflag.Flag[string]{
			Name:     "machine-detection",
			Usage:    "Enables Answering Machine Detection.",
			Default:  "Disable",
			BodyPath: "MachineDetection",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-beep-max-frequency",
			Usage:    "Highest frequency, in Hz, that a tone can reach and still be treated as a beep. Only used when MachineDetection is enabled.",
			BodyPath: "MachineDetectionBeepMaxFrequency",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-beep-min-frequency",
			Usage:    "Lowest frequency, in Hz, that a tone must reach to be treated as a beep. Raising it above 480 excludes North American ringback (440 + 480 Hz), which can otherwise be reported as a beep when the `freq_only` profile is in use. Only used when MachineDetection is enabled.",
			BodyPath: "MachineDetectionBeepMinFrequency",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-beep-min-tone-duration",
			Usage:    "Shortest tone, in milliseconds, that can be treated as a beep. Raising it rejects brief tones such as call-progress blips. Only used when MachineDetection is enabled.",
			BodyPath: "MachineDetectionBeepMinToneDuration",
		},
		&requestflag.Flag[string]{
			Name:     "machine-detection-beep-profile",
			Usage:    "Selects which detectors must validate a beep. `both` requires the amplitude and frequency detectors to agree. `freq_only` uses the frequency detector alone, for beeps whose volume is too unsteady for the default profile. Only used when MachineDetection is enabled.",
			Default:  "both",
			BodyPath: "MachineDetectionBeepProfile",
		},
		&requestflag.Flag[bool]{
			Name:     "machine-detection-beep-spectral-confirmation",
			Usage:    "When enabled, a candidate beep must pass an additional spectral check before it is reported. Only used when MachineDetection is enabled.",
			BodyPath: "MachineDetectionBeepSpectralConfirmation",
		},
		&requestflag.Flag[float64]{
			Name:     "machine-detection-beep-spectral-min-purity",
			Usage:    "Minimum spectral purity, from 0 to 1, for a tone to be treated as a beep. Raising it rejects mixed tones such as ringback, which combines two frequencies. Only used when MachineDetection is enabled.",
			BodyPath: "MachineDetectionBeepSpectralMinPurity",
		},
		&requestflag.Flag[bool]{
			Name:     "machine-detection-beep-spectral-reject-fax-cng",
			Usage:    "When enabled, the fax CNG tone is rejected rather than reported as a beep. Only used when MachineDetection is enabled.",
			BodyPath: "MachineDetectionBeepSpectralRejectFaxCng",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-beep-spectral-window",
			Usage:    "Length of the spectral confirmation window, in milliseconds. Only used when MachineDetection is enabled.",
			BodyPath: "MachineDetectionBeepSpectralWindow",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-prompt-end-timeout",
			Usage:    "Silence duration threshold after a call screening prompt before ending prompt detection, in milliseconds. Used when `DetectionMode` is `PremiumCallScreening`.",
			BodyPath: "MachineDetectionPromptEndTimeout",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-silence-timeout",
			Usage:    "If initial silence duration is greater than this value, consider it a machine. Ignored when `premium` detection is used.",
			Default:  3500,
			BodyPath: "MachineDetectionSilenceTimeout",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-speech-end-threshold",
			Usage:    "Silence duration threshold after a greeting message or voice for it be considered human. Ignored when `premium` detection is used.",
			Default:  800,
			BodyPath: "MachineDetectionSpeechEndThreshold",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-speech-threshold",
			Usage:    "Maximum threshold of a human greeting. If greeting longer than this value, considered machine. Ignored when `premium` detection is used.",
			Default:  3500,
			BodyPath: "MachineDetectionSpeechThreshold",
		},
		&requestflag.Flag[int64]{
			Name:     "machine-detection-timeout",
			Usage:    "Maximum timeout threshold in milliseconds for overall detection.",
			Default:  30000,
			BodyPath: "MachineDetectionTimeout",
		},
		&requestflag.Flag[string]{
			Name:     "passports",
			Usage:    "A string of passport identifiers to associate with the call.",
			BodyPath: "Passports",
		},
		&requestflag.Flag[string]{
			Name:     "preferred-codecs",
			Usage:    "The list of comma-separated codecs to be offered on a call.",
			BodyPath: "PreferredCodecs",
		},
		&requestflag.Flag[bool]{
			Name:     "record",
			Usage:    "Whether to record the entire participant's call leg. Defaults to `false`.",
			BodyPath: "Record",
		},
		&requestflag.Flag[string]{
			Name:     "recording-channels",
			Usage:    "The number of channels in the final recording. Defaults to `mono`.",
			BodyPath: "RecordingChannels",
		},
		&requestflag.Flag[string]{
			Name:     "recording-status-callback",
			Usage:    "The URL the recording callbacks will be sent to.",
			BodyPath: "RecordingStatusCallback",
		},
		&requestflag.Flag[string]{
			Name:     "recording-status-callback-event",
			Usage:    "The changes to the recording's state that should generate a call to `RecordingStatusCallback`. Can be: `in-progress`, `completed` and `absent`. Separate multiple values with a space. Defaults to `completed`.",
			BodyPath: "RecordingStatusCallbackEvent",
		},
		&requestflag.Flag[string]{
			Name:     "recording-status-callback-method",
			Usage:    "HTTP request type used for `RecordingStatusCallback`. Defaults to `POST`.",
			BodyPath: "RecordingStatusCallbackMethod",
		},
		&requestflag.Flag[int64]{
			Name:     "recording-timeout",
			Usage:    "The number of seconds that Telnyx will wait for the recording to be stopped if silence is detected. The timer only starts when the speech is detected. The minimum value is 0. The default value is 0 (infinite).",
			Default:  0,
			BodyPath: "RecordingTimeout",
		},
		&requestflag.Flag[string]{
			Name:     "recording-track",
			Usage:    "The audio track to record for the call. The default is `both`.",
			BodyPath: "RecordingTrack",
		},
		&requestflag.Flag[bool]{
			Name:     "send-recording-url",
			Usage:    "Whether to send RecordingUrl in webhooks.",
			Default:  true,
			BodyPath: "SendRecordingUrl",
		},
		&requestflag.Flag[string]{
			Name:     "sip-auth-password",
			Usage:    "The password to use for SIP authentication.",
			BodyPath: "SipAuthPassword",
		},
		&requestflag.Flag[string]{
			Name:     "sip-auth-username",
			Usage:    "The username to use for SIP authentication.",
			BodyPath: "SipAuthUsername",
		},
		&requestflag.Flag[string]{
			Name:     "sip-region",
			Usage:    "Defines the SIP region to be used for the call.",
			Default:  "US",
			BodyPath: "SipRegion",
		},
		&requestflag.Flag[string]{
			Name:     "status-callback",
			Usage:    "URL destination for Telnyx to send status callback events for this AI call. When provided, this per-call value overrides the status callback URL configured on the TeXML application/connection.",
			BodyPath: "StatusCallback",
		},
		&requestflag.Flag[string]{
			Name:     "status-callback-event",
			Usage:    "The status callback events for which Telnyx should send a webhook for this AI call. Multiple events can be defined when separated by a space. Valid values: initiated, ringing, answered, completed, no-answer, busy, canceled, failed, analyzed. When provided, this per-call value overrides the status callback events configured on the TeXML application/connection.",
			Default:  "completed",
			BodyPath: "StatusCallbackEvent",
		},
		&requestflag.Flag[string]{
			Name:     "status-callback-method",
			Usage:    "HTTP request type used for `StatusCallback` and `StatusCallbacks` for this AI call. When provided, this per-call value overrides the status callback method configured on the TeXML application/connection.",
			Default:  "POST",
			BodyPath: "StatusCallbackMethod",
		},
		&requestflag.Flag[[]string]{
			Name:     "status-callback",
			Usage:    "Array of URL destinations for Telnyx to send status callback events for this AI call. When provided, these per-call values override the status callback URL configured on the TeXML application/connection.",
			BodyPath: "StatusCallbacks",
		},
		&requestflag.Flag[int64]{
			Name:     "time-limit",
			Usage:    "The maximum duration of the call in seconds. The minimum value is 30 and the maximum value is 14400 (4 hours). Default is 14400 seconds.",
			Default:  14400,
			BodyPath: "TimeLimit",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-seconds",
			Usage:    "The number of seconds to wait for the called party to answer the call before the call is canceled. The minimum value is 5 and the maximum value is 120. Default is 30 seconds.",
			Default:  30,
			BodyPath: "Timeout",
		},
		&requestflag.Flag[string]{
			Name:     "trim",
			Usage:    "Whether to trim any leading and trailing silence from the recording. Defaults to `trim-silence`.",
			BodyPath: "Trim",
		},
	},
	Action:          handleTexmlInitiateAICall,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"custom-header": {
		&requestflag.InnerFlag[string]{
			Name:       "custom-header.name",
			Usage:      "The name of the custom header",
			InnerField: "name",
		},
		&requestflag.InnerFlag[string]{
			Name:       "custom-header.value",
			Usage:      "The value of the custom header",
			InnerField: "value",
		},
	},
})

var texmlSecrets = cli.Command{
	Name:        "secrets",
	Usage:       "Create a TeXML secret which can be later used as a Dynamic Parameter for TeXML\nwhen using Mustache Templates in your TeXML. In your TeXML you will be able to\nuse your secret name, and this name will be replaced by the actual secret value\nwhen processing the TeXML on Telnyx side. The secrets are not visible in any\nlogs.",
	Description: "Create a TeXML secret which can be later used as a Dynamic Parameter for TeXML\nwhen using Mustache Templates in your TeXML. In your TeXML you will be able to\nuse your secret name, and this name will be replaced by the actual secret value\nwhen processing the TeXML on Telnyx side. The secrets are not visible in any\nlogs.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Name used as a reference for the secret, if the name already exists within the account its value will be replaced",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[string]{
			Name:     "value",
			Usage:    "Secret value which will be used when rendering the TeXML template",
			Required: true,
			BodyPath: "value",
		},
	},
	Action:          handleTexmlSecrets,
	HideHelpCommand: true,
}

func handleTexmlInitiateAICall(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("connection-id") && len(unusedArgs) > 0 {
		cmd.Set("connection-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.TexmlInitiateAICallParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Texml.InitiateAICall(
		ctx,
		cmd.Value("connection-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "texml initiate-ai-call",
		Transform:      transform,
	})
}

func handleTexmlSecrets(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.TexmlSecretsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Texml.Secrets(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "texml secrets",
		Transform:      transform,
	})
}
