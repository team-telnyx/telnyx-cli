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

var aiSandboxesCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a sandbox and returns it at once in state `queued`. It then starts in\nthe background (`queued` → `preparing`, when its GPUs need preparing →\n`scheduled` → `starting` → `running`); follow it with\n`GET /ai/sandboxes/{sandbox_id}`, or wait for it to end with\n`GET /ai/sandboxes/{sandbox_id}/wait`.",
	Description: "Creates a sandbox and returns it at once in state `queued`. It then starts in\nthe background (`queued` → `preparing`, when its GPUs need preparing →\n`scheduled` → `starting` → `running`); follow it with\n`GET /ai/sandboxes/{sandbox_id}`, or wait for it to end with\n`GET /ai/sandboxes/{sandbox_id}/wait`.\n\nSet `gpu` to a type and a count from its `allowed_counts`, as listed by\n`GET /ai/sandbox-gpu-types`. Currently each type lists one count, its node's GPU\ncount, so a sandbox rents a whole GPU node. Its CPU, memory and disk come from\nthe type.\n\nDefaults: `timeout` 300 s (send `null` for no limit), `queue_timeout` 600 s,\nnetwork mode `public`.\n\nWhen there's no capacity, the sandbox waits in the queue for up to\n`queue_timeout`; queued and preparing time isn't billed. A create that would\ntake your organization over its GPU limit for the type fails at once with\n`quota_exceeded`; contact support to raise the limit.\n\nSend an `Idempotency-Key`: if the response is lost, a retry with the same key\nreturns the same sandbox instead of starting (and billing) a second one.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "gpu",
			Usage:    "The GPU type and count to rent. Only types listed by `GET /ai/sandbox-gpu-types` are accepted, with a count from their `allowed_counts`; anything else fails with `resources_not_allowed`. Currently each type lists one count, so the sandbox gets a whole node of that type.",
			Required: true,
			BodyPath: "gpu",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "image",
			Usage:    "The container image to run. The image must be publicly pullable and have a `linux/amd64` variant.",
			Required: true,
			BodyPath: "image",
		},
		&requestflag.Flag[bool]{
			Name:     "block-network",
			Usage:    "No network at all, not even DNS (network mode `blocked`). Can't be combined with `cidr_allowlist`.",
			Default:  false,
			BodyPath: "block_network",
		},
		&requestflag.Flag[any]{
			Name:     "cidr-allowlist",
			Usage:    "Allow outbound traffic only to these CIDRs (network mode `allowlist`). Internal address ranges are always excluded; a CIDR entirely inside them fails with `cidr_not_allowed`. DNS isn't included: allow your resolver's addresses, or connect by IP. Can't be combined with `block_network`.",
			BodyPath: "cidr_allowlist",
		},
		&requestflag.Flag[any]{
			Name:     "command",
			Usage:    "Full argv to run, replacing the image's ENTRYPOINT and CMD. Omit it to run the image's own ENTRYPOINT + CMD; if the image has neither, the sandbox ends with `termination_reason: no_command`.",
			BodyPath: "command",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "env",
			Usage:    "Environment variables, on top of the image's. Names must be POSIX names and can't start with `TELNYX_SANDBOX_`; at most 256 variables, 32 KiB each and 256 KiB in total (else `invalid_env`).",
			BodyPath: "env",
		},
		&requestflag.Flag[*int64]{
			Name:     "idle-timeout",
			Usage:    "End the sandbox (reason `idle_timeout`) after this many seconds of no activity. Activity is an exec running, starting or finishing, and stdin written to an exec or to the main process. Reading output doesn't count, nor do file calls (reading, writing, listing or deleting files), nor does the main process's own work: a sandbox whose main process is a server, with nothing else going on, ends after `idle_timeout`. Must not exceed `timeout` when that is a number. Default: none.",
			BodyPath: "idle_timeout",
		},
		&requestflag.Flag[*string]{
			Name:     "log-bucket",
			Usage:    "Your own Cloud Storage bucket for this sandbox's logs. It must exist, belong to your organization, be in the Cloud Storage region this service keeps sandbox logs in, and be writable; otherwise the create fails with `log_bucket_not_allowed`. Omit it to use a bucket created for you in your account, with a 30-day lifecycle rule; the sandbox waits for that bucket before it waits for capacity.",
			BodyPath: "log_bucket",
		},
		&requestflag.Flag[*string]{
			Name:     "name",
			Usage:    "Optional name, unique among your non-terminated sandboxes (else `name_conflict`); reusable once the sandbox holding it is terminated. Look it up with `GET /ai/sandboxes?name=…`.",
			BodyPath: "name",
		},
		&requestflag.Flag[int64]{
			Name:     "queue-timeout",
			Usage:    "How long to wait before placement, in seconds: resolving the image, waiting for capacity and preparing GPUs all count. Then the sandbox ends with `queue_timeout`, so with `0` it always does. Queued and preparing time isn't billed.",
			Default:  600,
			BodyPath: "queue_timeout",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "readiness-probe",
			Usage:    "How to tell the sandbox is ready; drives the `ready` field. Set exactly one of `tcp_port` or `exec`; the other may be omitted or `null`.",
			BodyPath: "readiness_probe",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			Usage:    "Your own key/value labels, e.g. `{\"project\": \"llm-ft\"}`. At most 20 tags; keys 1–63 characters, values up to 255. Filter on them with `GET /ai/sandboxes?tag[<key>]=<value>`.",
			BodyPath: "tags",
		},
		&requestflag.Flag[*int64]{
			Name:     "timeout",
			Usage:    "Maximum lifetime in seconds. Omitted: 300 s. `null`: no limit; the sandbox runs until it's terminated. There's no maximum. Send an explicit `null` for no limit: a client that drops null fields gets the 300 s default.",
			Default:  requestflag.Ptr[int64](300),
			BodyPath: "timeout",
		},
		&requestflag.Flag[*string]{
			Name:     "workdir",
			Usage:    "Absolute working directory (else `invalid_workdir`). Defaults to the image's WorkingDir, then `/`. Execs default to it too.",
			BodyPath: "workdir",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"gpu": {
		&requestflag.InnerFlag[int64]{
			Name:       "gpu.count",
			Usage:      "A count from the type's `allowed_counts`. Currently that's the node's GPU count, so the sandbox rents a whole node.",
			InnerField: "count",
		},
		&requestflag.InnerFlag[string]{
			Name:       "gpu.type",
			Usage:      "GPU type, e.g. `B300`.",
			InnerField: "type",
		},
	},
	"image": {
		&requestflag.InnerFlag[string]{
			Name:       "image.ref",
			Usage:      "Image reference, e.g. `ghcr.io/acme/trainer:1.4`. The image must be publicly pullable and have a `linux/amd64` variant. The registry must be a public DNS name; IP literals, `localhost`, single-label hosts and internal registries fail with `registry_not_allowed`.",
			InnerField: "ref",
		},
	},
})

var aiSandboxesRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns one sandbox: its `state`, `termination_reason`, `exit_code` and `ready`,\nwhat was requested, and what was resolved. Poll it to follow a sandbox starting\nup (`state: running`, `ready: true`).",
	Description: "Returns one sandbox: its `state`, `termination_reason`, `exit_code` and `ready`,\nwhat was requested, and what was resolved. Poll it to follow a sandbox starting\nup (`state: running`, `ready: true`).\n\nTerminated sandboxes stay readable for at least 30 days.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
	},
	Action:          handleAISandboxesRetrieve,
	HideHelpCommand: true,
}

var aiSandboxesUpdate = cli.Command{
	Name:        "update",
	Usage:       "Replaces the sandbox's whole tag set; `{}` clears it. Tags are the only thing\nyou can change after create; any other field is rejected. Works on terminated\nsandboxes too.",
	Description: "Replaces the sandbox's whole tag set; `{}` clears it. Tags are the only thing\nyou can change after create; any other field is rejected. Works on terminated\nsandboxes too.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "tags",
			Usage:    "Replaces the whole tag set; `{}` clears it. Your own key/value labels, e.g. `{\"project\": \"llm-ft\"}`. At most 20 tags; keys 1–63 characters, values up to 255. Filter on them with `GET /ai/sandboxes?tag[<key>]=<value>`.",
			Required: true,
			BodyPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesUpdate,
	HideHelpCommand: true,
}

var aiSandboxesList = cli.Command{
	Name:        "list",
	Usage:       "Lists your organization's sandboxes, newest first. Without `state`, only\nnon-terminated sandboxes are listed; add `state=terminated` for finished ones.\nFilter by exact `name`, or by tags with `tag[<key>]=<value>`; every given tag\nmust match.",
	Description: "Lists your organization's sandboxes, newest first. Without `state`, only\nnon-terminated sandboxes are listed; add `state=terminated` for finished ones.\nFilter by exact `name`, or by tags with `tag[<key>]=<value>`; every given tag\nmust match.\n\nTerminated sandboxes stay readable for at least 30 days.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "name",
			Usage:     "Exact sandbox name.",
			QueryPath: "name",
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
		&requestflag.Flag[[]string]{
			Name:      "state",
			Usage:     "One or more states (repeat the parameter). Without it, only non-terminated sandboxes are listed.",
			QueryPath: "state",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "tag",
			Usage:     "Filter by tags: `tag[<key>]=<value>`, repeatable; every given tag must match.",
			QueryPath: "tag",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleAISandboxesList,
	HideHelpCommand: true,
}

var aiSandboxesRetrieveLogs = cli.Command{
	Name:        "retrieve-logs",
	Usage:       "The output (stdout and stderr) of the sandbox's main process. Exec output isn't\nincluded; read it through the exec attach WebSocket.",
	Description: "The output (stdout and stderr) of the sandbox's main process. Exec output isn't\nincluded; read it through the exec attach WebSocket.\n\n- **`follow=false` (default):** one page of stored output as JSON, in order.\n  Paging uses a cursor, not page numbers, because the log keeps growing: pass\n  `meta.next_page_after` as `page[after]` for the next page.\n  `meta.next_page_after` is `null` once you've reached the end of what's stored\n  so far; keep your last position to poll a running sandbox.\n- **`follow=true`:** a Server-Sent Events stream (`text/event-stream`): the\n  output stored so far, then new output a few seconds after the sandbox prints\n  it. Every `log` and `gap` event's `id` is a position: after a cut connection\n  (e.g. the edge proxy's ~600 s connection limit), reconnect with\n  `Last-Event-ID` (or `page[after]`) to continue without gaps or duplicates. A\n  heartbeat comment arrives every 30 s. Once the sandbox has ended and every\n  stored line was sent, an `end` event says how its log ended: `complete`,\n  `incomplete` (with `reason`), or `settling` (a later read may return more);\n  then the stream closes. A sandbox that hasn't ended, queued ones included,\n  never gets `end`.\n\nEvery line names its stream, and `stream=stdout|stderr` keeps only that stream's\nlines (and the gaps that touch it), with either value of `follow`. Lines are in\nthe order they were stored, which closely follows the order the sandbox printed\nthem (lines a few seconds apart can interleave); each carries the time it was\nwritten, to the nanosecond. Lines are cut at 256 KiB, and bytes that weren't\nvalid UTF-8 appear as U+FFFD.\n\nOutput that isn't available is shown in place as a `gap` entry, never skipped,\nwith its reason: `expired` (past its retention, or removed or changed in your\nbucket), `log_bucket_unavailable` (your bucket couldn't be written) or\n`size_cap_reached`. A position that isn't one this API returned is a `422`.\n\nThe logs are stored in your own Cloud Storage bucket (the sandbox's\n`log_bucket`), where you can also read them with any S3 tool: under\n`sandboxes/{sandbox_id}/`, zstd-compressed NDJSON objects, one record per line,\n`{\"ts\": …, \"stream\": \"stdout\"|\"stderr\", \"line\": …}`: chunk objects\n(`chunks/<sha256>.ndjson.zst`) while the sandbox runs, then the whole log as\n`logs-<id>-<nnnn>.ndjson.zst`.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[bool]{
			Name:      "follow",
			Usage:     "`false`: one page of stored output as JSON. `true`: a Server-Sent Events stream of the stored output, then new output as it's stored, until the sandbox ends.",
			Default:   false,
			QueryPath: "follow",
		},
		&requestflag.Flag[string]{
			Name:      "page-after",
			Usage:     "Continue after this position (`meta.next_page_after`, or an event `id`). Omit it to start at the beginning of the retained log.",
			QueryPath: "page[after]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			Usage:     "Entries per page (max 100); `follow=false` only.",
			Default:   20,
			QueryPath: "page[size]",
		},
		&requestflag.Flag[string]{
			Name:      "stream",
			Usage:     "Which output stream a line came from.",
			QueryPath: "stream",
		},
		&requestflag.Flag[string]{
			Name:       "last-event-id",
			HeaderPath: "Last-Event-ID",
		},
	},
	Action:          handleAISandboxesRetrieveLogs,
	HideHelpCommand: true,
}

var aiSandboxesRetrieveMetrics = cli.Command{
	Name:        "retrieve-metrics",
	Usage:       "The latest values plus a per-minute series for a time range: CPU, memory, disk,\nnetwork, and each GPU's utilization and memory. The range defaults to the last\n60 minutes of the sandbox's life (up to now, or to its end) and spans at most 24\nh; the series has one point per 60 s, is empty where nothing is stored, and is\nkept 30 days.",
	Description: "The latest values plus a per-minute series for a time range: CPU, memory, disk,\nnetwork, and each GPU's utilization and memory. The range defaults to the last\n60 minutes of the sandbox's life (up to now, or to its end) and spans at most 24\nh; the series has one point per 60 s, is empty where nothing is stored, and is\nkept 30 days.\n\nCPU, network and disk are measured on the host, outside the sandbox; disk is the\nbytes used on `/data`, the sandbox's disk, refreshed every one to two minutes,\nand doesn't include the root filesystem. Memory and GPU numbers are reported\nfrom inside the sandbox. Memory, disk and GPU numbers are for display only. GPU\nnumbers are read inside the sandbox with `nvidia-smi` about every 15 s, so they\nneed an image with glibc. A sandbox's last few seconds, and a sandbox that lives\nless than about 15 s, may not be measured.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[any]{
			Name:      "from",
			Usage:     "Start of the range (RFC 3339, with a UTC offset). Default: 60 minutes before `to`, clipped to the sandbox's lifetime.",
			QueryPath: "from",
		},
		&requestflag.Flag[any]{
			Name:      "to",
			Usage:     "End of the range (RFC 3339, with a UTC offset). Default: now, or the sandbox's end if it has ended.",
			QueryPath: "to",
		},
	},
	Action:          handleAISandboxesRetrieveMetrics,
	HideHelpCommand: true,
}

var aiSandboxesRetrieveWait = cli.Command{
	Name:        "retrieve-wait",
	Usage:       "Long-poll: returns as soon as the sandbox is `terminated`, or after at most 10\ns, whichever comes first, always with `200` and the sandbox as it is then. If\n`state` isn't `terminated` yet, call again. This is how you wait for a\nlong-running sandbox without holding one connection open.",
	Description: "Long-poll: returns as soon as the sandbox is `terminated`, or after at most 10\ns, whichever comes first, always with `200` and the sandbox as it is then. If\n`state` isn't `terminated` yet, call again. This is how you wait for a\nlong-running sandbox without holding one connection open.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[int64]{
			Name:      "timeout",
			Usage:     "Seconds to wait. The server waits at most 10 s; larger values are clamped. `0` returns at once.",
			Default:   10,
			QueryPath: "timeout",
		},
	},
	Action:          handleAISandboxesRetrieveWait,
	HideHelpCommand: true,
}

var aiSandboxesTerminate = cli.Command{
	Name:        "terminate",
	Usage:       "Stops the sandbox. A queued or preparing sandbox is cancelled at once. A sandbox\nthat has been placed is stopped asynchronously: its processes get `SIGTERM`,\nthen `SIGKILL` if they're still running after a grace period, and it reaches\n`terminated` with `termination_reason: terminated_by_user` and the main\nprocess's `exit_code` if it ran. The response shows the sandbox as it is now;\nuse `GET /ai/sandboxes/{sandbox_id}/wait` to see it end.",
	Description: "Stops the sandbox. A queued or preparing sandbox is cancelled at once. A sandbox\nthat has been placed is stopped asynchronously: its processes get `SIGTERM`,\nthen `SIGKILL` if they're still running after a grace period, and it reaches\n`terminated` with `termination_reason: terminated_by_user` and the main\nprocess's `exit_code` if it ran. The response shows the sandbox as it is now;\nuse `GET /ai/sandboxes/{sandbox_id}/wait` to see it end.\n\nIf the sandbox already ended on its own, its own reason stays. Terminating a\nterminated sandbox succeeds and changes nothing.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "sandbox-id",
			Required:  true,
			PathParam: "sandbox_id",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleAISandboxesTerminate,
	HideHelpCommand: true,
}

func handleAISandboxesCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.New(ctx, params, options...)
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
		Title:          "ai:sandboxes create",
		Transform:      transform,
	})
}

func handleAISandboxesRetrieve(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Get(ctx, cmd.Value("sandbox-id").(string), options...)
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
		Title:          "ai:sandboxes retrieve",
		Transform:      transform,
	})
}

func handleAISandboxesUpdate(ctx context.Context, cmd *cli.Command) error {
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
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := telnyx.AISandboxUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Update(
		ctx,
		cmd.Value("sandbox-id").(string),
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
		Title:          "ai:sandboxes update",
		Transform:      transform,
	})
}

func handleAISandboxesList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.AI.Sandboxes.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:sandboxes list",
			Transform:      transform,
		})
	} else {
		iter := client.AI.Sandboxes.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "ai:sandboxes list",
			Transform:      transform,
		})
	}
}

func handleAISandboxesRetrieveLogs(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxGetLogsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.GetLogs(
		ctx,
		cmd.Value("sandbox-id").(string),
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
		Title:          "ai:sandboxes retrieve-logs",
		Transform:      transform,
	})
}

func handleAISandboxesRetrieveMetrics(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxGetMetricsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.GetMetrics(
		ctx,
		cmd.Value("sandbox-id").(string),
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
		Title:          "ai:sandboxes retrieve-metrics",
		Transform:      transform,
	})
}

func handleAISandboxesRetrieveWait(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxGetWaitParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.GetWait(
		ctx,
		cmd.Value("sandbox-id").(string),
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
		Title:          "ai:sandboxes retrieve-wait",
		Transform:      transform,
	})
}

func handleAISandboxesTerminate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.AISandboxTerminateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.AI.Sandboxes.Terminate(
		ctx,
		cmd.Value("sandbox-id").(string),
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
		Title:          "ai:sandboxes terminate",
		Transform:      transform,
	})
}
