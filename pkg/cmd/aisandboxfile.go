// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/team-telnyx/telnyx-cli/internal/apiquery"
	"github.com/team-telnyx/telnyx-cli/internal/binaryparam"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
	"github.com/team-telnyx/telnyx-go/v4"
	"github.com/team-telnyx/telnyx-go/v4/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var aiSandboxesFilesCreate = cli.Command{
	Name:        "create",
	Usage:       "Writes the raw request body to the file at `path`, whatever its `Content-Type`:\n`201` with the file's entry when it was created, `200` when it replaced one.\n**The file is replaced in one step:** readers see the whole old content or the\nwhole new content, and a write that fails or is cut off (the client leaves, the\nbody is too large, the time runs out) leaves the file exactly as it was. Missing\nparent directories are created (`0755`) once the whole body has arrived. A new\nfile gets `0644`; a replaced one keeps its permission bits. A write through a\nsymlink writes the file it points to and keeps the link, even when that file\ndoesn't exist yet.",
	Description: "Writes the raw request body to the file at `path`, whatever its `Content-Type`:\n`201` with the file's entry when it was created, `200` when it replaced one.\n**The file is replaced in one step:** readers see the whole old content or the\nwhole new content, and a write that fails or is cut off (the client leaves, the\nbody is too large, the time runs out) leaves the file exactly as it was. Missing\nparent directories are created (`0755`) once the whole body has arrived. A new\nfile gets `0644`; a replaced one keeps its permission bits. A write through a\nsymlink writes the file it points to and keeps the link, even when that file\ndoesn't exist yet.\n\n**Permissions:** a write needs permission to write both the file and its\ndirectory (`permission_denied` otherwise: a file you own in a directory you\ncan't write can still be changed with an exec), and a non-root writer becomes\nthe replaced file's owner; root keeps the old owner. **Costs:** an overwrite\nneeds room for both copies until the new one replaces the old; hard links to the\nold file keep the old content, and processes holding it open keep reading it.\nFiles the sandbox mounts itself (`/etc/hosts`, `/etc/resolv.conf`,\n`/etc/hostname`) can't be replaced this way (`file_operation_failed`; use an\nexec).\n\nA directory at `path`, or something that's neither a file nor a directory (a\ndevice, FIFO or socket, which is kept), is `path_type_mismatch`; so is a `path`\nending in `/`, or a parent that's a file. A `path` ending in `.` or `..`, or\nunder the reserved `/.telnyx` directory, is `invalid_path`.\n\n**Size and time:** up to 64 MiB. A declared `Content-Length` over it is\n`file_too_large` before anything is sent to the sandbox; a body without one is\nrefused as soon as it passes it. The body must be complete 2 s before the call's\ntime budget ends: a body still arriving then is `408` (code 10008), and the file\nis unchanged. **A `503` after the whole body was sent may have written the\nfile**; retrying writes the same content again, which is harmless.\n\n**With `directory=true`** and an empty body (else `400`): creates the directory\nat `path` with any missing parents, `201`, or `200` if a directory was already\nthere; trailing slashes are ignored, and a file in the way is\n`path_type_mismatch`.\n\nSend an `Idempotency-Key`: a retry with the same key, path, flags and body gets\nthe stored answer, and nothing is written again; a different request with it is\n`idempotency_key_reused`.\n\n`path` is absolute, at most 4096 bytes in UTF-8, and must be valid UTF-8 once\npercent-decoded; it's taken as the sandbox's kernel resolves it (`.`, `..` and\n`//` included). A path holding a NUL byte is `invalid_path`.\n\nThe sandbox must be running (else `sandbox_not_running`); file calls keep\nworking during the stop's grace period, so you can fetch results from a sandbox\nthat's ending. They run as the sandbox's own user, with its permissions: what\nthat user may not do, or a read-only file system, is `permission_denied`.\nAnother refusal by the sandbox's file system (no space, a name too long, a busy\nfile or mount point, a symlink loop, an I/O error) is `file_operation_failed`,\nwith a fixed text naming the reason. File calls don't count as activity for\n`idle_timeout`.\n\nEach call has a 64 MiB limit and a time budget of about 12 s for its whole\ntransfer, so a full-size file needs about 5.3 MiB/s between you and the API to\nread, and about 6.4 MiB/s to write (a write's body must arrive 2 s before the\nbudget ends). Move larger data through Cloud Storage from an exec.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[string]{
			Name:      "path",
			Usage:     "Absolute path inside the sandbox, e.g. `/app/out.txt`, at most 4096 bytes in UTF-8.",
			Required:  true,
			QueryPath: "path",
		},
		&requestflag.Flag[string]{
			Name:      "body",
			Required:  true,
			BodyRoot:  true,
			FileInput: true,
		},
		&requestflag.Flag[bool]{
			Name:      "directory",
			Usage:     "Create a directory at `path` (send an empty body).",
			Default:   false,
			QueryPath: "directory",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesFilesCreate,
	HideHelpCommand: true,
}

var aiSandboxesFilesList = cli.Command{
	Name:        "list",
	Usage:       "**Without `list`:** downloads the file at `path` as raw bytes\n(`application/octet-stream`), following a symlink. Its length is declared in\n`Content-Length` before the content: **a response shorter than its\n`Content-Length` was cut** (the sandbox stopped answering, the file shrank while\nit was read, or the time budget ran out); retry. A file over 64 MiB is\n`file_too_large`, sent before any content. A directory is `path_type_mismatch`\n(list it with `list=true`), and so is anything that's neither a file nor a\ndirectory (a device, FIFO or socket). Files of at most 1 MiB, pseudo-files\nincluded (`/proc`, `/sys`), are read whole inside the sandbox first, so their\nreal length is declared; reading a pseudo-file can use up to 64 MiB of the\nsandbox's own memory.",
	Description: "**Without `list`:** downloads the file at `path` as raw bytes\n(`application/octet-stream`), following a symlink. Its length is declared in\n`Content-Length` before the content: **a response shorter than its\n`Content-Length` was cut** (the sandbox stopped answering, the file shrank while\nit was read, or the time budget ran out); retry. A file over 64 MiB is\n`file_too_large`, sent before any content. A directory is `path_type_mismatch`\n(list it with `list=true`), and so is anything that's neither a file nor a\ndirectory (a device, FIFO or socket). Files of at most 1 MiB, pseudo-files\nincluded (`/proc`, `/sys`), are read whole inside the sandbox first, so their\nreal length is declared; reading a pseudo-file can use up to 64 MiB of the\nsandbox's own memory.\n\n**With `list=true`:** lists the directory at `path` (a symlink there is\nfollowed) as JSON, sorted by name in byte order and paged with `page[number]`\nand `page[size]`. `.` and `..` aren't listed; hidden entries are. Symlinks\ninside are listed as `symlink`, with their own size and time, never followed;\ndevices, FIFOs and sockets are `other`. A directory with more than 100000\nentries is `directory_too_large`. Each page is a fresh listing, so entries can\nmove between pages while the directory changes. Names that aren't valid UTF-8\nare shown with each invalid byte replaced by U+FFFD, so they can't be addressed\nthrough these endpoints (use an exec). Listing a file is `path_type_mismatch`.\n\n`path` is absolute, at most 4096 bytes in UTF-8, and must be valid UTF-8 once\npercent-decoded; it's taken as the sandbox's kernel resolves it (`.`, `..` and\n`//` included). A path holding a NUL byte is `invalid_path`.\n\nThe sandbox must be running (else `sandbox_not_running`); file calls keep\nworking during the stop's grace period, so you can fetch results from a sandbox\nthat's ending. They run as the sandbox's own user, with its permissions: what\nthat user may not do, or a read-only file system, is `permission_denied`.\nAnother refusal by the sandbox's file system (no space, a name too long, a busy\nfile or mount point, a symlink loop, an I/O error) is `file_operation_failed`,\nwith a fixed text naming the reason. File calls don't count as activity for\n`idle_timeout`.\n\nEach call has a 64 MiB limit and a time budget of about 12 s for its whole\ntransfer, so a full-size file needs about 5.3 MiB/s between you and the API to\nread, and about 6.4 MiB/s to write (a write's body must arrive 2 s before the\nbudget ends). Move larger data through Cloud Storage from an exec.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[string]{
			Name:      "path",
			Usage:     "Absolute path inside the sandbox, e.g. `/app/out.txt`, at most 4096 bytes in UTF-8.",
			Required:  true,
			QueryPath: "path",
		},
		&requestflag.Flag[bool]{
			Name:      "list",
			Usage:     "List the directory at `path` instead.",
			Default:   false,
			QueryPath: "list",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			Usage:     "Page number (1-based).",
			Default:   1,
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Number of items per page (max 100).",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAISandboxesFilesList,
	HideHelpCommand: true,
}

var aiSandboxesFilesDeleteAll = cli.Command{
	Name:        "delete-all",
	Usage:       "Deletes the file, symlink or empty directory at `path`, `204`. A symlink is\nremoved itself, never what it points to. A non-empty directory needs\n`recursive=true` (else `directory_not_empty`, and nothing is removed), which\ndeletes it with everything under it without following symlinks. Trailing slashes\nare ignored. A missing path is `404`, a parent that's a file\n`path_type_mismatch`, and `/`, anything under the reserved `/.telnyx` directory,\nor a `path` ending in `.` or `..` is `invalid_path`.",
	Description: "Deletes the file, symlink or empty directory at `path`, `204`. A symlink is\nremoved itself, never what it points to. A non-empty directory needs\n`recursive=true` (else `directory_not_empty`, and nothing is removed), which\ndeletes it with everything under it without following symlinks. Trailing slashes\nare ignored. A missing path is `404`, a parent that's a file\n`path_type_mismatch`, and `/`, anything under the reserved `/.telnyx` directory,\nor a `path` ending in `.` or `..` is `invalid_path`.\n\n**A recursive delete that runs out of time** answers `503`, with part of the\ntree possibly removed; it goes on in the sandbox. A retry continues it, or, if\nit has finished meanwhile, answers `404`, even with the same `Idempotency-Key`:\na `404` there means the delete is done.\n\nWith an `Idempotency-Key`, a retry after the call completed gets the stored\n`204`, and nothing is deleted again. A retry that overlaps the first call may\nanswer `404` for a path the first one deleted.\n\n`path` is absolute, at most 4096 bytes in UTF-8, and must be valid UTF-8 once\npercent-decoded; it's taken as the sandbox's kernel resolves it (`.`, `..` and\n`//` included). A path holding a NUL byte is `invalid_path`.\n\nThe sandbox must be running (else `sandbox_not_running`); file calls keep\nworking during the stop's grace period, so you can fetch results from a sandbox\nthat's ending. They run as the sandbox's own user, with its permissions: what\nthat user may not do, or a read-only file system, is `permission_denied`.\nAnother refusal by the sandbox's file system (no space, a name too long, a busy\nfile or mount point, a symlink loop, an I/O error) is `file_operation_failed`,\nwith a fixed text naming the reason. File calls don't count as activity for\n`idle_timeout`.\n\nEach call has a 64 MiB limit and a time budget of about 12 s for its whole\ntransfer, so a full-size file needs about 5.3 MiB/s between you and the API to\nread, and about 6.4 MiB/s to write (a write's body must arrive 2 s before the\nbudget ends). Move larger data through Cloud Storage from an exec.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[string]{
			Name:      "path",
			Usage:     "Absolute path inside the sandbox, e.g. `/app/out.txt`, at most 4096 bytes in UTF-8.",
			Required:  true,
			QueryPath: "path",
		},
		&requestflag.Flag[bool]{
			Name:      "recursive",
			Usage:     "Also delete a non-empty directory's contents.",
			Default:   false,
			QueryPath: "recursive",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesFilesDeleteAll,
	HideHelpCommand: true,
}

func handleAISandboxesFilesCreate(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("sandbox-id") && len(unusedArgs) > 0 {
		cmd.Set("sandbox-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if !cmd.IsSet("body") && len(unusedArgs) > 0 {
		cmd.Set("body", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	bodyReader, stdinInUse, err := binaryparam.FileOrStdin(os.Stdin, cmd.Value("body").(string))
	if err != nil {
		return fmt.Errorf("Failed on param '%s': %w", "body", err)
	}
	defer bodyReader.Close()

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationOctetStream,
		stdinInUse,
	)
	if err != nil {
		return err
	}

	params := telnyx.AISandboxFileNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Files.New(
		ctx,
		cmd.Value("sandbox-id").(string),
		bodyReader,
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
		Title:          "ai:sandboxes:files create",
		Transform:      transform,
	})
}

func handleAISandboxesFilesList(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("sandbox-id") && len(unusedArgs) > 0 {
		cmd.Set("sandbox-id", unusedArgs[0])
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

	params := telnyx.AISandboxFileListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Sandboxes.Files.List(
			ctx,
			cmd.Value("sandbox-id").(string),
			params,
			options...,
		)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:sandboxes:files list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Sandboxes.Files.ListAutoPaging(
			ctx,
			cmd.Value("sandbox-id").(string),
			params,
			options...,
		)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:sandboxes:files list",
			Transform:      transform,
		})
	}
}

func handleAISandboxesFilesDeleteAll(ctx context.Context, cmd *cli.Command) error {
	client := telnyx.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("sandbox-id") && len(unusedArgs) > 0 {
		cmd.Set("sandbox-id", unusedArgs[0])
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

	params := telnyx.AISandboxFileDeleteAllParams{}

	return client.AI.Sandboxes.Files.DeleteAll(
		ctx,
		cmd.Value("sandbox-id").(string),
		params,
		options...,
	)
}
