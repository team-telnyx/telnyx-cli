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

var pronunciationDictsCreate = cli.Command{
	Name:        "create",
	Usage:       "Create a new pronunciation dictionary for the authenticated organization. Each\ndictionary contains a list of items that control how specific words are spoken.\nItems can be alias type (text replacement) or phoneme type (IPA pronunciation\nnotation).",
	Description: "Create a new pronunciation dictionary for the authenticated organization. Each\ndictionary contains a list of items that control how specific words are spoken.\nItems can be alias type (text replacement) or phoneme type (IPA pronunciation\nnotation).\n\nAs an alternative to providing items directly as JSON, you can upload a\ndictionary file (PLS/XML or plain text format, max 20 MiB) using\nmultipart/form-data. PLS files use the standard W3C Pronunciation Lexicon\nSpecification XML format. Text files use a line-based format: `word=alias` for\naliases, `word:/phoneme/` for IPA phonemes.\n\nPLS import rules:\n\n- A `<lexeme>` with several `<grapheme>` elements becomes one item per grapheme,\n  each with the lexeme's alias or phoneme. Graphemes in one lexeme that differ\n  only by case become one item.\n- The item limit counts items after this expansion.\n- The same grapheme (ignoring case) in two lexemes returns 422.\n- A lexeme with more than one `<alias>`, more than one `<phoneme>`, or both an\n  alias and a phoneme returns 422.\n- An element nested inside `<grapheme>`, `<alias>` or `<phoneme>` returns 422.\n- A file with a `DOCTYPE` declaration returns 422.\n\nLimits:\n\n- Maximum 5,000 dictionaries per organization\n- Maximum 2,000 items per dictionary\n- Text: 1-200 characters and at most 1,600 bytes (UTF-8)\n- Alias/phoneme value: 1-500 characters and at most 4,000 bytes (UTF-8)\n- File upload: max 20 MiB (20,971,520 bytes)",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]map[string]any]{
			Name:     "item",
			Usage:    "List of pronunciation items (alias or phoneme type). 1-2,000 items. Each `text` must be unique, ignoring case.",
			Required: true,
			BodyPath: "items",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Human-readable name. Must be unique within the organization.",
			Required: true,
			BodyPath: "name",
		},
	},
	Action:          handlePronunciationDictsCreate,
	HideHelpCommand: true,
}

var pronunciationDictsRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Retrieve a single pronunciation dictionary by ID.",
	Description: "Retrieve a single pronunciation dictionary by ID.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handlePronunciationDictsRetrieve,
	HideHelpCommand: true,
}

var pronunciationDictsUpdate = cli.Command{
	Name:        "update",
	Usage:       "Update the name and/or items of an existing pronunciation dictionary. The item\nlimits are the same as for create (maximum 2,000 items). Uses optimistic locking\n— if the dictionary was modified concurrently, the request returns 409 Conflict.",
	Description: "Update the name and/or items of an existing pronunciation dictionary. The item\nlimits are the same as for create (maximum 2,000 items). Uses optimistic locking\n— if the dictionary was modified concurrently, the request returns 409 Conflict.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "item",
			Usage:    "Updated list of pronunciation items (alias or phoneme type). 1-2,000 items. Each `text` must be unique, ignoring case.",
			BodyPath: "items",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Updated dictionary name.",
			BodyPath: "name",
		},
	},
	Action:          handlePronunciationDictsUpdate,
	HideHelpCommand: true,
}

var pronunciationDictsList = cli.Command{
	Name:        "list",
	Usage:       "List all pronunciation dictionaries for the authenticated organization. Results\nare paginated using offset-based pagination.",
	Description: "List all pronunciation dictionaries for the authenticated organization. Results\nare paginated using offset-based pagination.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number (1-based). Defaults to 1.",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of results per page. Defaults to 20, maximum 250.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handlePronunciationDictsList,
	HideHelpCommand: true,
}

var pronunciationDictsDelete = cli.Command{
	Name:        "delete",
	Usage:       "Permanently delete a pronunciation dictionary.",
	Description: "Permanently delete a pronunciation dictionary.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handlePronunciationDictsDelete,
	HideHelpCommand: true,
}

func handlePronunciationDictsCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PronunciationDictNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PronunciationDicts.New(ctx, params, options...)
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
		Title:          "pronunciation-dicts create",
		Transform:      transform,
	})
}

func handlePronunciationDictsRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PronunciationDicts.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "pronunciation-dicts retrieve",
		Transform:      transform,
	})
}

func handlePronunciationDictsUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PronunciationDictUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.PronunciationDicts.Update(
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
		Title:          "pronunciation-dicts update",
		Transform:      transform,
	})
}

func handlePronunciationDictsList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.PronunciationDictListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.PronunciationDicts.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "pronunciation-dicts list",
			Transform:      transform,
		})
	} else {
		iter := client.PronunciationDicts.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "pronunciation-dicts list",
			Transform:      transform,
		})
	}
}

func handlePronunciationDictsDelete(ctx context.Context, cmd *cli.Command) error {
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

	return client.PronunciationDicts.Delete(ctx, cmd.Value("id").(string), options...)
}
