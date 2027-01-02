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

var textToSpeechGenerateSpeech = requestflag.WithInnerFlags(cli.Command{
	Name:        "generate-speech",
	Usage:       "Generate synthesized speech audio from text input. Returns audio in the\nrequested format (binary audio stream, base64-encoded JSON, or an audio URL for\nlater retrieval).",
	Description: "Generate synthesized speech audio from text input. Returns audio in the\nrequested format (binary audio stream, base64-encoded JSON, or an audio URL for\nlater retrieval).\n\nAuthentication is provided via the standard `Authorization: Bearer <API_KEY>`\nheader.\n\nThe `voice` parameter provides a convenient shorthand to specify provider,\nmodel, and voice in a single string (e.g. `Telnyx.Ultra.<voice_id>`).\nAlternatively, specify `provider` explicitly along with provider-specific\nparameters.\n\nSupported providers: `aws`, `telnyx`, `azure`, `elevenlabs`, `minimax`,\n`resemble`, `xai`, `humain`, `soniox`.\n\nThe Telnyx `Ultra` model supports 44 languages with emotion control, speed\nadjustment, and volume control. Use the `telnyx` provider-specific parameters to\nconfigure these features.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "aws",
			Usage:    "AWS Polly provider-specific parameters.",
			BodyPath: "aws",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "azure",
			Usage:    "Azure Cognitive Services provider-specific parameters.",
			BodyPath: "azure",
		},
		&requestflag.Flag[bool]{
			Name:     "disable-cache",
			Usage:    "When `true`, bypass the audio cache and generate fresh audio.",
			Default:  false,
			BodyPath: "disable_cache",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "elevenlabs",
			Usage:    "ElevenLabs provider-specific parameters.",
			BodyPath: "elevenlabs",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "humain",
			Usage:    "Humain provider-specific parameters. Unlike other providers, Humain has no format/sample-rate negotiation (output is always PCM16 24kHz mono) and no language parameter — language is fixed per voice.",
			BodyPath: "humain",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "Language code (e.g. `en-US`). Usage varies by provider.",
			BodyPath: "language",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "minimax",
			Usage:    "Minimax provider-specific parameters.",
			BodyPath: "minimax",
		},
		&requestflag.Flag[string]{
			Name:     "output-type",
			Usage:    "Determines the response format. `binary_output` returns raw audio bytes, `base64_output` returns base64-encoded audio in JSON.",
			Default:  "binary_output",
			BodyPath: "output_type",
		},
		&requestflag.Flag[string]{
			Name:     "provider",
			Usage:    "TTS provider. Required unless `voice` is provided.",
			BodyPath: "provider",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "resemble",
			Usage:    "Resemble AI provider-specific parameters.",
			BodyPath: "resemble",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "soniox",
			Usage:    "Soniox provider-specific parameters. Every voice speaks all supported languages; set `language` to the language of the text.",
			BodyPath: "soniox",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "telnyx",
			Usage:    "Telnyx provider-specific parameters. For the `Ultra` model, use `voice_speed`, `volume`, and `emotion`. `Bayan` and `Sukhan` don't use `temperature`, `volume`, or `emotion`. `Bayan` accepts `voice_speed` from 0.5 to 2.0; `Sukhan` doesn't support it. `Bayan` synthesizes at a native 16 kHz: `sampling_rate` `8000`, `22050`, or `24000` is resampled, needs `response_format: pcm`, and isn't available with `output_type: audio_id`. `Sukhan`'s `response_format` is restricted to `mp3` or `pcm` (no `wav`).",
			BodyPath: "telnyx",
		},
		&requestflag.Flag[string]{
			Name:     "text",
			Usage:    "The text to convert to speech.",
			BodyPath: "text",
		},
		&requestflag.Flag[string]{
			Name:     "text-type",
			Usage:    "Text type. Use `ssml` for SSML-formatted input (supported by AWS and Azure).",
			BodyPath: "text_type",
		},
		&requestflag.Flag[string]{
			Name:     "voice",
			Usage:    "Voice identifier in the format `provider.model_id.voice_id` or `provider.voice_id`. Examples: `Telnyx.Ultra.<voice_id>`, `Telnyx.Bayan.Ahmed`, `Telnyx.Sukhan.urdu-professor`, `azure.en-US-AvaMultilingualNeural`, `aws.Polly.Generative.Lucia`. When provided, `provider`, `model_id`, and `voice_id` are extracted automatically and take precedence over individual parameters.",
			BodyPath: "voice",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			Usage:    "Provider-specific voice settings. Contents vary by provider — see provider-specific parameter objects below.",
			BodyPath: "voice_settings",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "xai",
			Usage:    "xAI provider-specific parameters.",
			BodyPath: "xai",
		},
	},
	Action:          handleTextToSpeechGenerateSpeech,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"aws": {
		&requestflag.InnerFlag[string]{
			Name:       "aws.language-code",
			Usage:      "Language code (e.g. `en-US`, `es-ES`).",
			InnerField: "language_code",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "aws.lexicon-names",
			Usage:      "List of lexicon names to apply.",
			InnerField: "lexicon_names",
		},
		&requestflag.InnerFlag[string]{
			Name:       "aws.output-format",
			Usage:      "Audio output format.",
			InnerField: "output_format",
		},
		&requestflag.InnerFlag[string]{
			Name:       "aws.sample-rate",
			Usage:      "Audio sample rate.",
			InnerField: "sample_rate",
		},
		&requestflag.InnerFlag[string]{
			Name:       "aws.text-type",
			Usage:      "Input text type.",
			InnerField: "text_type",
		},
	},
	"azure": {
		&requestflag.InnerFlag[string]{
			Name:       "azure.api-key",
			Usage:      "Custom Azure API key. If not provided, the default Telnyx key is used.",
			InnerField: "api_key",
		},
		&requestflag.InnerFlag[string]{
			Name:       "azure.deployment-id",
			Usage:      "Custom Azure deployment ID.",
			InnerField: "deployment_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "azure.effect",
			Usage:      "Azure audio effect to apply.",
			InnerField: "effect",
		},
		&requestflag.InnerFlag[string]{
			Name:       "azure.gender",
			Usage:      "Voice gender preference.",
			InnerField: "gender",
		},
		&requestflag.InnerFlag[string]{
			Name:       "azure.language-code",
			Usage:      "Language code (e.g. `en-US`).",
			InnerField: "language_code",
		},
		&requestflag.InnerFlag[string]{
			Name:       "azure.output-format",
			Usage:      "Azure audio output format.",
			InnerField: "output_format",
		},
		&requestflag.InnerFlag[string]{
			Name:       "azure.region",
			Usage:      "Azure region (e.g. `eastus`, `westeurope`).",
			InnerField: "region",
		},
		&requestflag.InnerFlag[string]{
			Name:       "azure.text-type",
			Usage:      "Input text type. Use `ssml` for SSML-formatted input.",
			InnerField: "text_type",
		},
	},
	"elevenlabs": {
		&requestflag.InnerFlag[string]{
			Name:       "elevenlabs.api-key",
			Usage:      "Custom ElevenLabs API key. If not provided, the default Telnyx key is used.",
			InnerField: "api_key",
		},
		&requestflag.InnerFlag[string]{
			Name:       "elevenlabs.language-code",
			Usage:      "Language code.",
			InnerField: "language_code",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "elevenlabs.voice-settings",
			Usage:      "ElevenLabs voice settings (stability, similarity_boost, etc.).",
			InnerField: "voice_settings",
		},
	},
	"humain": {
		&requestflag.InnerFlag[string]{
			Name:       "humain.voice-id",
			Usage:      "Humain voice identifier.",
			InnerField: "voice_id",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "humain.ttfb-eagerness",
			Usage:      "Time-to-first-byte eagerness, trading synthesis latency for quality.",
			InnerField: "ttfb_eagerness",
		},
	},
	"minimax": {
		&requestflag.InnerFlag[string]{
			Name:       "minimax.language-boost",
			Usage:      "Language code to boost pronunciation for.",
			InnerField: "language_boost",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "minimax.pitch",
			Usage:      "Pitch adjustment.",
			InnerField: "pitch",
		},
		&requestflag.InnerFlag[string]{
			Name:       "minimax.response-format",
			Usage:      "Audio output format.",
			InnerField: "response_format",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "minimax.speed",
			Usage:      "Speech speed multiplier.",
			InnerField: "speed",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "minimax.vol",
			Usage:      "Volume level.",
			InnerField: "vol",
		},
	},
	"resemble": {
		&requestflag.InnerFlag[string]{
			Name:       "resemble.format",
			Usage:      "Audio output format.",
			InnerField: "format",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resemble.precision",
			Usage:      "Synthesis precision.",
			InnerField: "precision",
		},
		&requestflag.InnerFlag[string]{
			Name:       "resemble.sample-rate",
			Usage:      "Audio sample rate.",
			InnerField: "sample_rate",
		},
	},
	"soniox": {
		&requestflag.InnerFlag[string]{
			Name:       "soniox.voice-id",
			Usage:      "Soniox voice name from the [voices listing](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices), for example `Emma`.",
			InnerField: "voice_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "soniox.audio-format",
			Usage:      "Audio output format.",
			InnerField: "audio_format",
		},
		&requestflag.InnerFlag[string]{
			Name:       "soniox.language",
			Usage:      "Two-letter ISO 639-1 code of the text.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "soniox.model-id",
			Usage:      "Soniox model.",
			InnerField: "model_id",
		},
		&requestflag.InnerFlag[bool]{
			Name:       "soniox.reduce-silence",
			Usage:      "Shortens the pauses between words.",
			InnerField: "reduce_silence",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "soniox.sample-rate",
			Usage:      "Audio sample rate in Hz. `pcm_mulaw` and `pcm_alaw` accept 8000 only; `mp3` does not accept 8000. Defaults to 24000, or 8000 for `pcm_mulaw` and `pcm_alaw`.",
			InnerField: "sample_rate",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "soniox.speed",
			Usage:      "Speaking rate. 1.0 is normal speed.",
			InnerField: "speed",
		},
	},
	"telnyx": {
		&requestflag.InnerFlag[string]{
			Name:       "telnyx.emotion",
			Usage:      "Emotion control for the Ultra model. Adjusts the emotional tone of the synthesized speech.",
			InnerField: "emotion",
		},
		&requestflag.InnerFlag[string]{
			Name:       "telnyx.response-format",
			Usage:      "Audio response format.",
			InnerField: "response_format",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "telnyx.sampling-rate",
			Usage:      "Audio sampling rate in Hz. `Bayan` ignores the default and synthesizes at its native 16 kHz unless `8000`, `22050`, or `24000` is set explicitly with `response_format: pcm`. Resampled rates aren't available with `output_type: audio_id`.",
			InnerField: "sampling_rate",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "telnyx.voice-speed",
			Usage:      "Voice speed multiplier. Telnyx `Ultra` voices accept values from 0.6 to 1.5 — requests outside that range are rejected by the synthesis engine. `Bayan` accepts values from 0.5 to 2.0. `KokoroTTS` and `Qwen3TTS` accept the field but do not apply it. `Sukhan` doesn't support it.",
			InnerField: "voice_speed",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "telnyx.volume",
			Usage:      "Volume level for the Ultra model. Telnyx `Ultra` voices accept values from 0.5 to 2.0 — requests outside that range are rejected by the synthesis engine. `KokoroTTS`, `Qwen3TTS`, `Bayan`, and `Sukhan` voices accept the field but do not apply it.",
			InnerField: "volume",
		},
	},
	"xai": {
		&requestflag.InnerFlag[string]{
			Name:       "xai.voice-id",
			Usage:      "xAI voice identifier.",
			InnerField: "voice_id",
		},
		&requestflag.InnerFlag[string]{
			Name:       "xai.language",
			Usage:      "Language code, or `auto` to detect.",
			InnerField: "language",
		},
		&requestflag.InnerFlag[string]{
			Name:       "xai.output-format",
			Usage:      "Audio output format.",
			InnerField: "output_format",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "xai.sample-rate",
			Usage:      "Audio sample rate in Hz.",
			InnerField: "sample_rate",
		},
	},
})

var textToSpeechListVoices = cli.Command{
	Name:        "list-voices",
	Usage:       "Retrieve a list of available voices from one or all TTS providers. When\n`provider` is specified, returns voices for that provider only. Otherwise,\nreturns voices from all providers.",
	Description: "Retrieve a list of available voices from one or all TTS providers. When\n`provider` is specified, returns voices for that provider only. Otherwise,\nreturns voices from all providers.\n\nSome providers (ElevenLabs) require an API key to list voices.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "api-key",
			Usage:     "API key for providers that require one to list voices (e.g. ElevenLabs).",
			QueryPath: "api_key",
		},
		&requestflag.Flag[string]{
			Name:      "provider",
			Usage:     "Filter voices by provider. If omitted, voices from all providers are returned.",
			QueryPath: "provider",
		},
	},
	Action:          handleTextToSpeechListVoices,
	HideHelpCommand: true,
}

var textToSpeechRetrieveSpeech = cli.Command{
	Name:        "retrieve-speech",
	Usage:       "Open a WebSocket connection to stream text and receive synthesized audio in real\ntime. Authentication is provided via the standard\n`Authorization: Bearer <API_KEY>` header. Send JSON frames with text to\nsynthesize; receive JSON frames containing base64-encoded audio chunks.",
	Description: "Open a WebSocket connection to stream text and receive synthesized audio in real\ntime. Authentication is provided via the standard\n`Authorization: Bearer <API_KEY>` header. Send JSON frames with text to\nsynthesize; receive JSON frames containing base64-encoded audio chunks.\n\nSupported providers: `aws`, `telnyx`, `azure`, `minimax`, `resemble`,\n`elevenlabs`, `xai`, `humain`, `soniox`.\n\n**Connection flow:**\n\n1. Open WebSocket with query parameters specifying provider, voice, and model.\n2. Send an initial handshake message `{\"text\": \" \"}` (single space) with\n   optional `voice_settings` to initialize the session.\n3. Send text messages as `{\"text\": \"Hello world\"}`.\n4. Receive audio chunks as JSON frames with base64-encoded audio.\n5. A final frame with `isFinal: true` indicates the end of audio for the current\n   text.\n\nTo interrupt and restart synthesis mid-stream, send `{\"force\": true}` — the\ncurrent worker is stopped and a new one is started.\n\n**Note:** The Telnyx `Ultra` model is not available over WebSocket. Use the HTTP\nPOST `/text-to-speech/speech` endpoint instead.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "audio-format",
			Usage:     "Audio output format override. Supported for Telnyx models. The `Ultra` model outputs PCM at 24kHz s16le or MP3 at 128kbps 24kHz.",
			QueryPath: "audio_format",
		},
		&requestflag.Flag[bool]{
			Name:      "disable-cache",
			Usage:     "When `true`, bypass the audio cache and generate fresh audio.",
			Default:   false,
			QueryPath: "disable_cache",
		},
		&requestflag.Flag[string]{
			Name:      "model-id",
			Usage:     "Model identifier for the chosen provider. Examples: `Ultra`, `KokoroTTS` (Telnyx); `Polly.Generative` (AWS).",
			QueryPath: "model_id",
		},
		&requestflag.Flag[string]{
			Name:      "provider",
			Usage:     "TTS provider. Defaults to `telnyx` if not specified. Ignored when `voice` is provided.",
			Default:   "telnyx",
			QueryPath: "provider",
		},
		&requestflag.Flag[string]{
			Name:      "socket-id",
			Usage:     "Client-provided socket identifier for tracking. If not provided, one is generated server-side.",
			QueryPath: "socket_id",
		},
		&requestflag.Flag[string]{
			Name:      "voice",
			Usage:     "Voice identifier in the format `provider.model_id.voice_id` or `provider.voice_id` (e.g. `Telnyx.Ultra.<voice_id>`, `Telnyx.Bayan.Ahmed`, `Telnyx.Sukhan.urdu-professor`, or `azure.en-US-AvaMultilingualNeural`). When provided, the `provider`, `model_id`, and `voice_id` are extracted automatically. Takes precedence over individual `provider`/`model_id`/`voice_id` parameters.",
			QueryPath: "voice",
		},
		&requestflag.Flag[string]{
			Name:      "voice-id",
			Usage:     "Voice identifier for the chosen provider.",
			QueryPath: "voice_id",
		},
	},
	Action:          handleTextToSpeechRetrieveSpeech,
	HideHelpCommand: true,
}

func handleTextToSpeechGenerateSpeech(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.TextToSpeechGenerateSpeechParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.TextToSpeech.GenerateSpeech(ctx, params, options...)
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
		Title:          "text-to-speech generate-speech",
		Transform:      transform,
	})
}

func handleTextToSpeechListVoices(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.TextToSpeechListVoicesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.TextToSpeech.ListVoices(ctx, params, options...)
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
		Title:          "text-to-speech list-voices",
		Transform:      transform,
	})
}

func handleTextToSpeechRetrieveSpeech(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.TextToSpeechGetSpeechParams{}

	return client.TextToSpeech.GetSpeech(ctx, params, options...)
}
