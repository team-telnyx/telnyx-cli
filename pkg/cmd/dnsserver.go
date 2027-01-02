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

var dnsServersCreate = requestflag.WithInnerFlags(cli.Command{
	Name:        "create",
	Usage:       "Creates a DNS server on a Network and queues deployment. Every server serves\n`private.telnyxcompute.com` plus its additional zones. Names outside served and\nforwarded zones go to the configured forwarders, or to public resolvers when\nforwarders are empty. Poll the server until its status is `provisioned` before\nuse.",
	Description: "Creates a DNS server on a Network and queues deployment. Every server serves\n`private.telnyxcompute.com` plus its additional zones. Names outside served and\nforwarded zones go to the configured forwarders, or to public resolvers when\nforwarders are empty. Poll the server until its status is `provisioned` before\nuse.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "A name for the DNS server. The name cannot contain only whitespace.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[string]{
			Name:     "network-id",
			Usage:    "The ID of the Network that owns the DNS server.",
			Required: true,
			BodyPath: "network_id",
		},
		&requestflag.Flag[string]{
			Name:     "region-code",
			Usage:    "The region in which to create the DNS server. The region must support DNS servers and be available to the account.",
			Required: true,
			BodyPath: "region_code",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "forward-zone",
			Usage:    "Zones whose queries go to resolvers on the Network. These zones cannot overlap each other, served zones, or `private.telnyxcompute.com`. Zones and forward zones together can contain at most 19 names. Forward-zone resolvers must accept DNS over TCP port 53.",
			Default:  []map[string]any{},
			BodyPath: "forward_zones",
		},
		&requestflag.Flag[[]string]{
			Name:     "forwarder",
			Usage:    "Up to three IPv4 resolvers reachable through the Network for names outside the served and forwarded zones. An omitted or empty list uses public upstream resolvers instead. Loopback, unspecified, multicast, link-local, and DNS server addresses in `172.27.240.0/21` are not allowed.",
			Default:  []string{},
			BodyPath: "forwarders",
		},
		&requestflag.Flag[[]string]{
			Name:     "zone",
			Usage:    "Additional zones besides `private.telnyxcompute.com`, which every server serves. Names are lowercased without a trailing dot. Zones cannot repeat, nest, or overlap the built-in zone or a forward zone. Zones and forward zones together can contain at most 19 names.",
			Default:  []string{},
			BodyPath: "zones",
		},
	},
	Action:          handleDNSServersCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"forward-zone": {
		&requestflag.InnerFlag[[]string]{
			Name:       "forward-zone.forwarders",
			Usage:      "One to three IPv4 resolvers reachable through the Network. Public addresses are not allowed.",
			InnerField: "forwarders",
		},
		&requestflag.InnerFlag[string]{
			Name:       "forward-zone.zone",
			Usage:      "The domain to forward, normalized to lowercase without a trailing dot.",
			InnerField: "zone",
		},
	},
})

var dnsServersRetrieve = cli.Command{
	Name:        "retrieve",
	Usage:       "Returns the DNS server configuration, address, and deployment status. A server\noutside the account returns HTTP 404.",
	Description: "Returns the DNS server configuration, address, and deployment status. A server\noutside the account returns HTTP 404.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleDNSServersRetrieve,
	HideHelpCommand: true,
}

var dnsServersUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:        "update",
	Usage:       "Updates the name, zones, forwarders, or forward zones and queues deployment.\nEach supplied list replaces the stored list. Send an empty object `{}` to retry\na failed deployment with the stored configuration. Updates require status\n`provisioned` or `failed`. The Network and region cannot change.",
	Description: "Updates the name, zones, forwarders, or forward zones and queues deployment.\nEach supplied list replaces the stored list. Send an empty object `{}` to retry\na failed deployment with the stored configuration. Updates require status\n`provisioned` or `failed`. The Network and region cannot change.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]map[string]any]{
			Name:     "forward-zone",
			Usage:    "Zones whose queries go to resolvers on the Network. These zones cannot overlap each other, served zones, or `private.telnyxcompute.com`. Zones and forward zones together can contain at most 19 names. Forward-zone resolvers must accept DNS over TCP port 53.",
			BodyPath: "forward_zones",
		},
		&requestflag.Flag[[]string]{
			Name:     "forwarder",
			Usage:    "Up to three IPv4 resolvers reachable through the Network for names outside the served and forwarded zones. An omitted or empty list uses public upstream resolvers instead. Loopback, unspecified, multicast, link-local, and DNS server addresses in `172.27.240.0/21` are not allowed.",
			BodyPath: "forwarders",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "A name for the DNS server. The name cannot contain only whitespace.",
			BodyPath: "name",
		},
		&requestflag.Flag[[]string]{
			Name:     "zone",
			Usage:    "Additional zones besides `private.telnyxcompute.com`, which every server serves. Names are lowercased without a trailing dot. Zones cannot repeat, nest, or overlap the built-in zone or a forward zone. Zones and forward zones together can contain at most 19 names.",
			BodyPath: "zones",
		},
	},
	Action:          handleDNSServersUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"forward-zone": {
		&requestflag.InnerFlag[[]string]{
			Name:       "forward-zone.forwarders",
			Usage:      "One to three IPv4 resolvers reachable through the Network. Public addresses are not allowed.",
			InnerField: "forwarders",
		},
		&requestflag.InnerFlag[string]{
			Name:       "forward-zone.zone",
			Usage:      "The domain to forward, normalized to lowercase without a trailing dot.",
			InnerField: "zone",
		},
	},
})

var dnsServersList = requestflag.WithInnerFlags(cli.Command{
	Name:        "list",
	Usage:       "Returns a paginated list of DNS servers on the account. Filter by Network to\nfind its resolvers.",
	Description: "Returns a paginated list of DNS servers on the account. Filter by Network to\nfind its resolvers.\n\nIn non-interactive iterator output modes: Automatically fetches subsequent pages. Page size controls the size of each request; some pagination schemes also use an explicitly set size as the iteration limit, as noted below.\n\nUse --max-items to limit the total number of items in non-interactive iterator output modes.\n\n--format raw performs one request and ignores --max-items; it returns the response envelope.\n\nInteractive explore mode does not enforce these iteration limits.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:      "filter",
			Usage:     "Consolidated filter parameter (deepObject style). Originally: filter[network_id]",
			QueryPath: "filter",
		},
		&requestflag.Flag[int64]{
			Name:      "page-number",
			QueryPath: "page[number]",
		},
		&requestflag.Flag[int64]{
			Name:      "page-size",
			QueryPath: "page[size]",
		},
		&requestflag.Flag[int64]{
			Name:  "max-items",
			Usage: "The maximum number of items to return (use -1 for unlimited).",
		},
	},
	Action:          handleDNSServersList,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"filter": {
		&requestflag.InnerFlag[string]{
			Name:       "filter.network-id",
			Usage:      "The id of the Network to filter on.",
			InnerField: "network_id",
		},
	},
})

var dnsServersDelete = cli.Command{
	Name:        "delete",
	Usage:       "Queues removal and returns the server with status `deleting`. The record\ndisappears after removal completes. Deletion returns HTTP 409 if the server\naddress is a Tailscale router's only advertised route. Add another route or\ndelete that router first.",
	Description: "Queues removal and returns the server with status `deleting`. The record\ndisappears after removal completes. Deletion returns HTTP 409 if the server\naddress is a Tailscale router's only advertised route. Add another route or\ndelete that router first.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
	},
	Action:          handleDNSServersDelete,
	HideHelpCommand: true,
}

func handleDNSServersCreate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.DNSServerNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.DNSServers.New(ctx, params, options...)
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
		Title:          "dns-servers create",
		Transform:      transform,
	})
}

func handleDNSServersRetrieve(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.DNSServers.Get(ctx, cmd.Value("id").(string), options...)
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
		Title:          "dns-servers retrieve",
		Transform:      transform,
	})
}

func handleDNSServersUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.DNSServerUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.DNSServers.Update(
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
		Title:          "dns-servers update",
		Transform:      transform,
	})
}

func handleDNSServersList(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.DNSServerListParams{}

	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	if format == "raw" {
		var res []byte
		options = append(options, option.WithResponseBodyInto(&res))
		_, err = client.DNSServers.List(ctx, params, options...)
		if err != nil {
			return err
		}
		obj := gjson.ParseBytes(res)
		return ShowJSON(obj, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "dns-servers list",
			Transform:      transform,
		})
	} else {
		iter := client.DNSServers.ListAutoPaging(ctx, params, options...)
		maxItems := int64(-1)
		if cmd.IsSet("max-items") {
			maxItems = cmd.Value("max-items").(int64)
		}
		return ShowJSONIterator(iter, maxItems, ShowJSONOpts{
			ExplicitFormat: explicitFormat,
			Format:         format,
			RawOutput:      cmd.Root().Bool("raw-output"),
			Title:          "dns-servers list",
			Transform:      transform,
		})
	}
}

func handleDNSServersDelete(ctx context.Context, cmd *cli.Command) error {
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
	_, err = client.DNSServers.Delete(ctx, cmd.Value("id").(string), options...)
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
		Title:          "dns-servers delete",
		Transform:      transform,
	})
}
