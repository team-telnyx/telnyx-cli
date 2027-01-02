// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/team-telnyx/telnyx-cli/internal/apiquery"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var voiceClonesCreate = cli.Command{
	Name:        "create",
	Usage:       "Creates a new voice clone by capturing the voice identity of an existing voice\ndesign. The clone can then be used for text-to-speech synthesis.",
	Description: "Creates a new voice clone by capturing the voice identity of an existing voice\ndesign. The clone can then be used for text-to-speech synthesis.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "voice-clone-request",
			Usage:    "Request body for creating a voice clone from an existing voice design.",
			Required: true,
			BodyRoot: true,
		},
	},
	Action:          handleVoiceClonesCreate,
	HideHelpCommand: true,
}

var voiceClonesUpdate = cli.Command{
	Name:        "update",
	Usage:       "Updates the name, language, or gender of a voice clone.",
	Description: "Updates the name, language, or gender of a voice clone.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "New name for the voice clone.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[string]{
			Name:     "gender",
			Usage:    "Updated gender for the voice clone.",
			BodyPath: "gender",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "Updated ISO 639-1 language code or `auto`.",
			BodyPath: "language",
		},
	},
	Action:          handleVoiceClonesUpdate,
	HideHelpCommand: true,
}

var voiceClonesList = cli.Command{
	Name:        "list",
	Usage:       "Returns a paginated list of voice clones belonging to the authenticated account.",
	Description: "Returns a paginated list of voice clones belonging to the authenticated account.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "filter-model-id",
			Usage:     "Filter by TTS model. Case-insensitive.",
			QueryPath: "filter[model_id]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-name",
			Usage:     "Case-insensitive substring filter on the name field.",
			QueryPath: "filter[name]",
		},
		&requestflag.Flag[string]{
			Name:      "filter-provider",
			Usage:     "Filter by voice synthesis provider. Case-insensitive.",
			QueryPath: "filter[provider]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number for pagination (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of results per page.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[string]{
			Name:      "sort",
			Usage:     "Sort order. Prefix with `-` for descending. Defaults to `-created_at`.",
			Default:   "-created_at",
			QueryPath: "sort",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleVoiceClonesList,
	HideHelpCommand: true,
}

var voiceClonesDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently deletes a voice clone. This action cannot be undone.",
	Description: "Permanently deletes a voice clone. This action cannot be undone.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleVoiceClonesDelete,
	HideHelpCommand: true,
}

var voiceClonesCreateFromUpload = cli.Command{
	Name:        "create-from-upload",
	Usage:       "Creates a new voice clone by uploading an audio file directly. Supported\nformats: WAV, MP3, FLAC, OGG, M4A. Maximum file size: 20MB. Reference audio is\ntrimmed per model: Qwen3TTS, Bayan, and Resemble use the first 10 seconds, Ultra\nuses up to 60 seconds, and Minimax accepts 10 seconds to 5 minutes. Ultra clones\nreturn `202` with status `pending`; all other models return `201` with status\n`active`. Bayan clones require `ref_text` (the exact transcript of the reference\naudio) and support `ar` (default) and `en` only. Resemble clones\n(`provider: resemble`) take `model_id` `Pro`, `Turbo`, or `Urdu`.",
	Description: "Creates a new voice clone by uploading an audio file directly. Supported\nformats: WAV, MP3, FLAC, OGG, M4A. Maximum file size: 20MB. Reference audio is\ntrimmed per model: Qwen3TTS, Bayan, and Resemble use the first 10 seconds, Ultra\nuses up to 60 seconds, and Minimax accepts 10 seconds to 5 minutes. Ultra clones\nreturn `202` with status `pending`; all other models return `201` with status\n`active`. Bayan clones require `ref_text` (the exact transcript of the reference\naudio) and support `ar` (default) and `en` only. Resemble clones\n(`provider: resemble`) take `model_id` `Pro`, `Turbo`, or `Urdu`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "voice-clone-upload-request",
			Usage:    "Multipart form data for creating a voice clone from a direct audio upload. Maximum file size: 20MB.",
			Required: true,
			BodyRoot: true,
		},
	},
	Action:          handleVoiceClonesCreateFromUpload,
	HideHelpCommand: true,
}

var voiceClonesDownloadSample = cli.Command{
	Name:        "download-sample",
	Usage:       "Downloads the WAV audio sample that was used to create the voice clone.",
	Description: "Downloads the WAV audio sample that was used to create the voice clone.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:    "output",
			Aliases: []string{"o"},
			Usage:   "The file where the response contents will be stored. Use the value '-' to force output to stdout.",
		},
	},
	Action:          handleVoiceClonesDownloadSample,
	HideHelpCommand: true,
}

func handleVoiceClonesCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.VoiceCloneNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.VoiceClones.New(ctx, params, options...)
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
		Title:          "voice-clones create",
		Transform:      transform,
	})
}

func handleVoiceClonesUpdate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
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

	params := telnyx.VoiceCloneUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.VoiceClones.Update(
		ctx,
		cmd.Value("id").(string),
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
		Title:          "voice-clones update",
		Transform:      transform,
	})
}

func handleVoiceClonesList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.VoiceCloneListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.VoiceClones.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "voice-clones list",
			Transform:      transform,
		})
	} else {
		iter := client.VoiceClones.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "voice-clones list",
			Transform:      transform,
		})
	}
}

func handleVoiceClonesDelete(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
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

	return client.VoiceClones.Delete(ctx, cmd.Value("id").(string), options...)
}

func handleVoiceClonesCreateFromUpload(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.VoiceCloneNewFromUploadParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.VoiceClones.NewFromUpload(ctx, params, options...)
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
		Title:          "voice-clones create-from-upload",
		Transform:      transform,
	})
}

func handleVoiceClonesDownloadSample(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("id") && len(unusedArgs) > 0 {
		cmd.Set("id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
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

	response, err := client.VoiceClones.DownloadSample(ctx, cmd.Value("id").(string), options...)
	if err != nil {
		return err
	}
	message, err := writeBinaryResponse(response, os.Stdout, cmd.String("output"))
	if message != "" {
		fmt.Println(message)
	}
	return err
}
