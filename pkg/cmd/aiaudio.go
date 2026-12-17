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

var aiAudioTranscribe = cli.Command{
	Name:        "transcribe",
	Usage:       "Transcribe speech to text. This endpoint is consistent with the\n[OpenAI Transcription API](https://platform.openai.com/docs/api-reference/audio/createTranscription)\nand may be used with the OpenAI JS or Python SDK.",
	Description: "Transcribe speech to text. This endpoint is consistent with the\n[OpenAI Transcription API](https://platform.openai.com/docs/api-reference/audio/createTranscription)\nand may be used with the OpenAI JS or Python SDK.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "model",
			Usage:    "ID of the model to use. `distil-whisper/distil-large-v2` is lower latency but English-only. `openai/whisper-large-v3-turbo` is multi-lingual but slightly higher latency. The `deepgram/*` models only accept mp3, wav, and webm files: `deepgram/nova-3` covers ~49 languages plus `multi` and `deepgram/nova-2` covers ~33, while the `-medical` variants are tuned for clinical vocabulary and accept English only (`en` and its regional variants, e.g. `en-US`, `en-GB`). `nvidia/parakeet-v3` is multilingual with automatic language detection; `omi-health/omi-med-stt-v1` is a medical model, English only. `reson8/prerecorded` covers 10 languages, returns word timestamps, and labels speakers via `model_config`. `fish/transcribe-2-pro` (Fish Audio) covers 29 languages with automatic language detection, takes recordings up to 60 minutes long (not raw `pcm` files), returns word timestamps, and labels speakers via `model_config`.",
			Default:  "distil-whisper/distil-large-v2",
			Required: true,
			BodyPath: "model",
		},
		&requestflag.Flag[string]{
			Name:      "file",
			Usage:     "The audio file object to transcribe, in one of these formats: flac, mp3, mp4, mpeg, mpga, m4a, oga, ogg, wav, or webm. File uploads are limited to 100 MB. Cannot be used together with `file_url`. Note: the `deepgram/*` models only support mp3, wav, and webm formats.",
			BodyPath:  "file",
			FileInput: true,
		},
		&requestflag.Flag[string]{
			Name:     "file-url",
			Usage:    "Link to audio file in one of these formats: flac, mp3, mp4, mpeg, mpga, m4a, oga, ogg, wav, or webm. Support for hosted files is limited to 100MB. Cannot be used together with `file`. Note: the `deepgram/*` models only support mp3, wav, and webm formats.",
			BodyPath: "file_url",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "The language of the audio to be transcribed. `deepgram/nova-3` supports ~49 languages plus `multi`, and `deepgram/nova-2` supports ~33 plus `multi`; the `-medical` variants are English only (`en` and its regional variants, e.g. `en-US`, `en-GB`). Deepgram models validate on the base language and forward the full tag, so regional variants such as `de-CH` and `pt-BR` are accepted where the base language is supported; an unsupported language returns a 400. For `openai/whisper-large-v3-turbo`, supports multiple languages. `distil-whisper/distil-large-v2` does not support language parameter. `nvidia/parakeet-v3` detects the language automatically; `omi-health/omi-med-stt-v1` is English only. `reson8/prerecorded` accepts `nl`, `en`, `fr`, `fy`, `de`, `it`, `pl`, `pt`, `es` and `sv` (regional variants are transcribed as the base language) and detects the language when it is omitted. `fish/transcribe-2-pro` accepts `ar`, `cs`, `da`, `de`, `el`, `en`, `es`, `fa`, `fi`, `fr`, `hi`, `hu`, `id`, `it`, `ja`, `ko`, `mk`, `ms`, `nl`, `pl`, `pt`, `ro`, `ru`, `sv`, `th`, `tl`, `tr`, `vi`, `zh` (regional variants are sent as the base language) and detects the language when it is omitted or `auto`.",
			BodyPath: "language",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "model-config",
			Usage:    "Additional model-specific configuration parameters. Only allowed with the `deepgram/*` models, `reson8/prerecorded`, `fish/transcribe-2-pro`, and the Parakeet models (`nvidia/parakeet-v3`, `omi-health/omi-med-stt-v1`). Sent as a JSON string in multipart requests; for the `deepgram/*` models it is passed through to Deepgram as query parameters, while `reson8/prerecorded` accepts only `diarize` (speaker labels) and `max_speakers` (1 to 8), the Parakeet models take the same two options, and `fish/transcribe-2-pro` accepts only `diarize` (speaker labels, default `false`) and `max_speakers` (1 or more, requires `diarize`). Any other model with `model_config` returns 400. Can include Deepgram-specific options such as `smart_format`, `punctuate`, `diarize` (speaker labels), `multichannel` (transcribe each channel independently; billed duration is file duration multiplied by the number of channels), `utterances`, `numerals`, and `language`. If `language` is provided both as a top-level parameter and in `model_config`, the top-level parameter takes precedence.",
			BodyPath: "model_config",
		},
		&requestflag.Flag[string]{
			Name:     "response-format",
			Usage:    "The format of the transcript output. Use `verbose_json` to take advantage of timestamps.",
			Default:  "json",
			BodyPath: "response_format",
		},
		&requestflag.Flag[string]{
			Name:     "timestamp-granularities",
			Usage:    "The timestamp granularities to populate for this transcription. `response_format` must be set verbose_json to use timestamp granularities. Currently `segment` is supported.",
			BodyPath: "timestamp_granularities[]",
		},
	},
	Action:          handleAIAudioTranscribe,
	HideHelpCommand: true,
}

func handleAIAudioTranscribe(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		MultipartFormEncoded,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.AIAudioTranscribeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Audio.Transcribe(ctx, params, options...)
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
		Title:          "ai:audio transcribe",
		Transform:      transform,
	})
}
