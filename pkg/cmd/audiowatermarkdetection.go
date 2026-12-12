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

var audioWatermarkDetectionsCreate = cli.Command{
	Name:        "create",
	Usage:       "Upload an audio file and check whether it contains the watermark that Telnyx\ntext-to-speech embeds in synthesized speech. The request is synchronous: the\nresponse carries the result. Every channel is read on its own, so in a call\nrecorded with one channel per leg, the result shows which leg carries Telnyx TTS\naudio.",
	Description: "Upload an audio file and check whether it contains the watermark that Telnyx\ntext-to-speech embeds in synthesized speech. The request is synchronous: the\nresponse carries the result. Every channel is read on its own, so in a call\nrecorded with one channel per leg, the result shows which leg carries Telnyx TTS\naudio.\n\nSupported formats: WAV (PCM, µ-law, A-law, float), MP3, FLAC, OGG (Vorbis or\nOpus) and AIFF, with up to 8 channels. Audio from 8 kHz to 48 kHz is read at its\nown rate; other rates are resampled to 24 kHz first. The file can be up to 100\nMB and 60 minutes per channel. AAC/M4A and video containers are not supported;\nconvert them first.\n\nThe audio is held in memory for the read only and is not stored. The response\nnever contains the watermark payload or the organization the audio was\nsynthesized for.\n\nFor audio that is still coming in, use the WebSocket endpoint\n`wss://api.telnyx.com/v2/audio_watermark_detections/stream`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "file",
			Usage:     "The audio file: WAV (PCM, µ-law, A-law, float), MP3, FLAC, OGG (Vorbis or Opus) or AIFF, up to 8 channels, 100 MB and 60 minutes per channel. Send each call leg on its own channel when you have them: a mono mix of both parties reads less reliably.",
			Required:  true,
			BodyPath:  "file",
			FileInput: true,
		},
	},
	Action:          handleAudioWatermarkDetectionsCreate,
	HideHelpCommand: true,
}

func handleAudioWatermarkDetectionsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AudioWatermarkDetectionNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AudioWatermarkDetections.New(ctx, params, options...)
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
		Title:          "audio-watermark-detections create",
		Transform:      transform,
	})
}
