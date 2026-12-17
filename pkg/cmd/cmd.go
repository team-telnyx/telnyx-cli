// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/team-telnyx/telnyx-cli/internal/autocomplete"
	"github.com/team-telnyx/telnyx-cli/internal/requestflag"
	docs "github.com/urfave/cli-docs/v3"
	"github.com/urfave/cli/v3"
)

var (
	Command            *cli.Command
	CommandErrorBuffer bytes.Buffer
)

func init() {
	Command = &cli.Command{
		Name:      "telnyx",
		Usage:     "CLI for the telnyx API",
		Suggest:   true,
		Version:   Version,
		ErrWriter: &CommandErrorBuffer,
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "debug",
				Usage: "Enable debug logging",
			},
			&cli.StringFlag{
				Name:        "base-url",
				DefaultText: "url",
				Usage:       "Override the base URL for API requests",
				Validator: func(baseURL string) error {
					return ValidateBaseURL(baseURL, "--base-url")
				},
			},
			&cli.StringFlag{
				Name:  "format",
				Usage: "The format for displaying response data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "format-error",
				Usage: "The format for displaying error data (one of: " + strings.Join(OutputFormats, ", ") + ")",
				Value: "auto",
				Validator: func(format string) error {
					if !slices.Contains(OutputFormats, strings.ToLower(format)) {
						return fmt.Errorf("format must be one of: %s", strings.Join(OutputFormats, ", "))
					}
					return nil
				},
			},
			&cli.StringFlag{
				Name:  "transform",
				Usage: "The GJSON transformation for data output.",
			},
			&cli.StringFlag{
				Name:  "transform-error",
				Usage: "The GJSON transformation for errors.",
			},
			&cli.BoolFlag{
				Name:    "raw-output",
				Aliases: []string{"r"},
				Usage:   "If the result is a string, print it without JSON quotes. This can be useful for making output transforms talk to non-JSON-based systems.",
			},
			&requestflag.Flag[string]{
				Name:    "api-key",
				Sources: cli.EnvVars("TELNYX_API_KEY"),
			},
			&requestflag.Flag[string]{
				Name:    "public-key",
				Sources: cli.EnvVars("TELNYX_PUBLIC_KEY"),
			},
			&requestflag.Flag[string]{
				Name:    "client-id",
				Sources: cli.EnvVars("TELNYX_CLIENT_ID"),
			},
			&requestflag.Flag[string]{
				Name:    "client-secret",
				Sources: cli.EnvVars("TELNYX_CLIENT_SECRET"),
			},
		},
		Commands: []*cli.Command{
			{
				Name:     "browser-sessions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&browserSessionsCreate,
					&browserSessionsRetrieve,
					&browserSessionsList,
					&browserSessionsDelete,
					&browserSessionsRetrieveArtifact,
				},
			},
			{
				Name:     "browser-sessions:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&browserSessionsActionsCreate,
					&browserSessionsActionsRetrieve,
				},
			},
			{
				Name:     "legacy:reporting:batch-detail-records:messaging",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legacyReportingBatchDetailRecordsMessagingCreate,
					&legacyReportingBatchDetailRecordsMessagingRetrieve,
					&legacyReportingBatchDetailRecordsMessagingList,
					&legacyReportingBatchDetailRecordsMessagingDelete,
				},
			},
			{
				Name:     "legacy:reporting:batch-detail-records:speech-to-text",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legacyReportingBatchDetailRecordsSpeechToTextCreate,
					&legacyReportingBatchDetailRecordsSpeechToTextRetrieve,
					&legacyReportingBatchDetailRecordsSpeechToTextList,
					&legacyReportingBatchDetailRecordsSpeechToTextDelete,
				},
			},
			{
				Name:     "legacy:reporting:batch-detail-records:voice",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legacyReportingBatchDetailRecordsVoiceCreate,
					&legacyReportingBatchDetailRecordsVoiceRetrieve,
					&legacyReportingBatchDetailRecordsVoiceList,
					&legacyReportingBatchDetailRecordsVoiceDelete,
					&legacyReportingBatchDetailRecordsVoiceRetrieveFields,
				},
			},
			{
				Name:     "legacy:reporting:usage-reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legacyReportingUsageReportsRetrieveSpeechToText,
				},
			},
			{
				Name:     "legacy:reporting:usage-reports:messaging",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legacyReportingUsageReportsMessagingCreate,
					&legacyReportingUsageReportsMessagingRetrieve,
					&legacyReportingUsageReportsMessagingList,
					&legacyReportingUsageReportsMessagingDelete,
				},
			},
			{
				Name:     "legacy:reporting:usage-reports:number-lookup",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legacyReportingUsageReportsNumberLookupCreate,
					&legacyReportingUsageReportsNumberLookupRetrieve,
					&legacyReportingUsageReportsNumberLookupList,
					&legacyReportingUsageReportsNumberLookupDelete,
				},
			},
			{
				Name:     "legacy:reporting:usage-reports:voice",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&legacyReportingUsageReportsVoiceCreate,
					&legacyReportingUsageReportsVoiceRetrieve,
					&legacyReportingUsageReportsVoiceList,
					&legacyReportingUsageReportsVoiceDelete,
				},
			},
			{
				Name:     "oauth",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&oauthRetrieve,
					&oauthGrants,
					&oauthIntrospect,
					&oauthRegister,
					&oauthRetrieveAuthorize,
					&oauthRetrieveJwks,
					&oauthToken,
				},
			},
			{
				Name:     "oauth-clients",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&oauthClientsCreate,
					&oauthClientsRetrieve,
					&oauthClientsUpdate,
					&oauthClientsList,
					&oauthClientsDelete,
				},
			},
			{
				Name:     "oauth-grants",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&oauthGrantsRetrieve,
					&oauthGrantsList,
					&oauthGrantsDelete,
				},
			},
			{
				Name:     "access-ip-address",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accessIPAddressCreate,
					&accessIPAddressRetrieve,
					&accessIPAddressList,
					&accessIPAddressDelete,
				},
			},
			{
				Name:     "access-ip-ranges",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&accessIPRangesCreate,
					&accessIPRangesList,
					&accessIPRangesDelete,
				},
			},
			{
				Name:     "actions:purchase",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&actionsPurchaseCreate,
				},
			},
			{
				Name:     "actions:register",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&actionsRegisterCreate,
				},
			},
			{
				Name:     "addresses",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&addressesCreate,
					&addressesRetrieve,
					&addressesList,
					&addressesDelete,
				},
			},
			{
				Name:     "addresses:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&addressesActionsAcceptSuggestions,
					&addressesActionsValidate,
				},
			},
			{
				Name:     "advanced-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&advancedOrdersCreate,
					&advancedOrdersRetrieve,
					&advancedOrdersList,
					&advancedOrdersUpdateRequirementGroup,
				},
			},
			{
				Name:     "ai",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiRetrieveConversationHistories,
					&aiRetrieveSandboxAccess,
					&aiRetrieveSandboxGPUTypes,
					&aiSummarize,
				},
			},
			{
				Name:     "ai:assistants",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsCreate,
					&aiAssistantsRetrieve,
					&aiAssistantsUpdate,
					&aiAssistantsList,
					&aiAssistantsDelete,
					&aiAssistantsChat,
					&aiAssistantsClone,
					&aiAssistantsGetTexml,
					&aiAssistantsImports,
					&aiAssistantsRestore,
					&aiAssistantsSendSMS,
					&aiAssistantsWhatsapp,
				},
			},
			{
				Name:     "ai:assistants:tests",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsTestsCreate,
					&aiAssistantsTestsRetrieve,
					&aiAssistantsTestsUpdate,
					&aiAssistantsTestsList,
					&aiAssistantsTestsDelete,
				},
			},
			{
				Name:     "ai:assistants:tests:test-suites",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsTestsTestSuitesList,
				},
			},
			{
				Name:     "ai:assistants:tests:test-suites:runs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsTestsTestSuitesRunsList,
					&aiAssistantsTestsTestSuitesRunsTrigger,
				},
			},
			{
				Name:     "ai:assistants:tests:runs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsTestsRunsRetrieve,
					&aiAssistantsTestsRunsList,
					&aiAssistantsTestsRunsTrigger,
				},
			},
			{
				Name:     "ai:assistants:canary-deploys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsCanaryDeploysCreate,
					&aiAssistantsCanaryDeploysRetrieve,
					&aiAssistantsCanaryDeploysUpdate,
					&aiAssistantsCanaryDeploysDelete,
				},
			},
			{
				Name:     "ai:assistants:scheduled-events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsScheduledEventsCreate,
					&aiAssistantsScheduledEventsRetrieve,
					&aiAssistantsScheduledEventsList,
					&aiAssistantsScheduledEventsDelete,
				},
			},
			{
				Name:     "ai:assistants:tools",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsToolsAdd,
					&aiAssistantsToolsRemove,
					&aiAssistantsToolsTest,
				},
			},
			{
				Name:     "ai:assistants:versions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsVersionsRetrieve,
					&aiAssistantsVersionsUpdate,
					&aiAssistantsVersionsList,
					&aiAssistantsVersionsDelete,
					&aiAssistantsVersionsPromote,
				},
			},
			{
				Name:     "ai:assistants:tags",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsTagsList,
					&aiAssistantsTagsAdd,
					&aiAssistantsTagsRemove,
				},
			},
			{
				Name:     "ai:assistants:instructions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsInstructionsEnhance,
				},
			},
			{
				Name:     "ai:assistants:deleted",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAssistantsDeletedList,
					&aiAssistantsDeletedGet,
				},
			},
			{
				Name:     "ai:audio",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAudioTranscribe,
				},
			},
			{
				Name:     "ai:clusters",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiClustersRetrieve,
					&aiClustersList,
					&aiClustersDelete,
					&aiClustersCompute,
					&aiClustersFetchGraph,
				},
			},
			{
				Name:     "ai:collections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiCollectionsCreate,
					&aiCollectionsRetrieve,
					&aiCollectionsUpdate,
					&aiCollectionsList,
					&aiCollectionsDelete,
					&aiCollectionsRetrieveByID,
				},
			},
			{
				Name:     "ai:collections:settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiCollectionsSettingsCreate,
					&aiCollectionsSettingsList,
					&aiCollectionsSettingsPatchAll,
				},
			},
			{
				Name:     "ai:collections:sources",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiCollectionsSourcesCreate,
					&aiCollectionsSourcesList,
					&aiCollectionsSourcesDelete,
					&aiCollectionsSourcesReplace,
				},
			},
			{
				Name:     "ai:conversations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiConversationsCreate,
					&aiConversationsRetrieve,
					&aiConversationsUpdate,
					&aiConversationsList,
					&aiConversationsDelete,
					&aiConversationsAddMessage,
					&aiConversationsDeleteDelete,
					&aiConversationsRetrieveConversationsInsights,
				},
			},
			{
				Name:     "ai:conversations:insight-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiConversationsInsightGroupsRetrieve,
					&aiConversationsInsightGroupsUpdate,
					&aiConversationsInsightGroupsDelete,
					&aiConversationsInsightGroupsInsightGroups,
					&aiConversationsInsightGroupsRetrieveInsightGroups,
				},
			},
			{
				Name:     "ai:conversations:insight-groups:insights",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiConversationsInsightGroupsInsightsAssign,
					&aiConversationsInsightGroupsInsightsDeleteUnassign,
				},
			},
			{
				Name:     "ai:conversations:insights",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiConversationsInsightsCreate,
					&aiConversationsInsightsRetrieve,
					&aiConversationsInsightsUpdate,
					&aiConversationsInsightsList,
					&aiConversationsInsightsDelete,
				},
			},
			{
				Name:     "ai:conversations:messages",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiConversationsMessagesList,
				},
			},
			{
				Name:     "ai:conversations:conversation-insights",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiConversationsConversationInsightsRetrieveAggregates,
				},
			},
			{
				Name:     "ai:conversations:quality",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiConversationsQualityList,
					&aiConversationsQualityGet,
				},
			},
			{
				Name:     "ai:embeddings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiEmbeddingsCreate,
					&aiEmbeddingsRetrieve,
					&aiEmbeddingsList,
					&aiEmbeddingsSimilaritySearch,
					&aiEmbeddingsURL,
				},
			},
			{
				Name:     "ai:embeddings:buckets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiEmbeddingsBucketsRetrieve,
					&aiEmbeddingsBucketsList,
					&aiEmbeddingsBucketsDelete,
				},
			},
			{
				Name:     "ai:integrations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiIntegrationsRetrieve,
					&aiIntegrationsList,
				},
			},
			{
				Name:     "ai:integrations:connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiIntegrationsConnectionsRetrieve,
					&aiIntegrationsConnectionsList,
					&aiIntegrationsConnectionsDelete,
				},
			},
			{
				Name:     "ai:mcp-servers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMcpServersCreate,
					&aiMcpServersRetrieve,
					&aiMcpServersUpdate,
					&aiMcpServersList,
					&aiMcpServersDelete,
				},
			},
			{
				Name:     "ai:missions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsCreate,
					&aiMissionsRetrieve,
					&aiMissionsList,
					&aiMissionsCloneMission,
					&aiMissionsDeleteMission,
					&aiMissionsListEvents,
					&aiMissionsUpdateMission,
				},
			},
			{
				Name:     "ai:missions:runs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsRunsCreate,
					&aiMissionsRunsRetrieve,
					&aiMissionsRunsUpdate,
					&aiMissionsRunsList,
					&aiMissionsRunsCancelRun,
					&aiMissionsRunsListRuns,
					&aiMissionsRunsPauseRun,
					&aiMissionsRunsResumeRun,
				},
			},
			{
				Name:     "ai:missions:runs:events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsRunsEventsList,
					&aiMissionsRunsEventsGetEventDetails,
					&aiMissionsRunsEventsLog,
				},
			},
			{
				Name:     "ai:missions:runs:plan",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsRunsPlanCreate,
					&aiMissionsRunsPlanRetrieve,
					&aiMissionsRunsPlanAddStepsToPlan,
					&aiMissionsRunsPlanGetStepDetails,
					&aiMissionsRunsPlanUpdateStep,
				},
			},
			{
				Name:     "ai:missions:runs:telnyx-agents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsRunsTelnyxAgentsList,
					&aiMissionsRunsTelnyxAgentsLink,
					&aiMissionsRunsTelnyxAgentsUnlink,
				},
			},
			{
				Name:     "ai:missions:knowledge-bases",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsKnowledgeBasesCreateKnowledgeBase,
					&aiMissionsKnowledgeBasesDeleteKnowledgeBase,
					&aiMissionsKnowledgeBasesGetKnowledgeBase,
					&aiMissionsKnowledgeBasesListKnowledgeBases,
					&aiMissionsKnowledgeBasesUpdateKnowledgeBase,
				},
			},
			{
				Name:     "ai:missions:mcp-servers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsMcpServersCreateMcpServer,
					&aiMissionsMcpServersDeleteMcpServer,
					&aiMissionsMcpServersGetMcpServer,
					&aiMissionsMcpServersListMcpServers,
					&aiMissionsMcpServersUpdateMcpServer,
				},
			},
			{
				Name:     "ai:missions:tools",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMissionsToolsCreateTool,
					&aiMissionsToolsDeleteTool,
					&aiMissionsToolsGetTool,
					&aiMissionsToolsListTools,
					&aiMissionsToolsUpdateTool,
				},
			},
			{
				Name:     "ai:openai",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiOpenAICreateResponse,
					&aiOpenAIListModels,
				},
			},
			{
				Name:     "ai:openai:embeddings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiOpenAIEmbeddingsCreateEmbeddings,
					&aiOpenAIEmbeddingsListEmbeddingModels,
				},
			},
			{
				Name:     "ai:openai:chat",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiOpenAIChatCreateCompletion,
				},
			},
			{
				Name:     "ai:tools",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiToolsCreate,
					&aiToolsRetrieve,
					&aiToolsUpdate,
					&aiToolsList,
					&aiToolsDelete,
				},
			},
			{
				Name:     "ai:anthropic:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAnthropicV1Messages,
				},
			},
			{
				Name:     "ai:knowledge:collections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiKnowledgeCollectionsRetrieveDocuments,
				},
			},
			{
				Name:     "ai:typesafe:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiTypesafeV1Systemone,
				},
			},
			{
				Name:     "ai:memory:namespaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMemoryNamespacesCreate,
					&aiMemoryNamespacesRetrieve,
					&aiMemoryNamespacesList,
					&aiMemoryNamespacesDelete,
				},
			},
			{
				Name:     "ai:memory:namespaces:profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMemoryNamespacesProfilesList,
					&aiMemoryNamespacesProfilesDelete,
					&aiMemoryNamespacesProfilesIngest,
					&aiMemoryNamespacesProfilesRecall,
					&aiMemoryNamespacesProfilesRemember,
					&aiMemoryNamespacesProfilesRetrieveSummary,
				},
			},
			{
				Name:     "ai:memory:namespaces:profiles:memories",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMemoryNamespacesProfilesMemoriesRetrieve,
					&aiMemoryNamespacesProfilesMemoriesList,
				},
			},
			{
				Name:     "ai:memory:namespaces:profiles:sources",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMemoryNamespacesProfilesSourcesRetrieve,
					&aiMemoryNamespacesProfilesSourcesList,
					&aiMemoryNamespacesProfilesSourcesDelete,
				},
			},
			{
				Name:     "ai:memory:namespaces:settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiMemoryNamespacesSettingsList,
					&aiMemoryNamespacesSettingsPatchAll,
				},
			},
			{
				Name:     "ai:avatars",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiAvatarsCreate,
					&aiAvatarsRetrieve,
					&aiAvatarsUpdate,
					&aiAvatarsList,
				},
			},
			{
				Name:     "ai:tests:schedules:v1:cron-jobs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiTestsSchedulesV1CronJobsRetrieve,
					&aiTestsSchedulesV1CronJobsUpdate,
					&aiTestsSchedulesV1CronJobsDelete,
					&aiTestsSchedulesV1CronJobsCronJobs,
					&aiTestsSchedulesV1CronJobsRetrieveCronJobs,
				},
			},
			{
				Name:     "ai:tests:test-framework:v1",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiTestsTestFrameworkV1RetrievePersonalities,
				},
			},
			{
				Name:     "ai:tests:test-framework:v1:aiagents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiTestsTestFrameworkV1AiagentsCreate,
					&aiTestsTestFrameworkV1AiagentsRetrieve,
					&aiTestsTestFrameworkV1AiagentsUpdate,
					&aiTestsTestFrameworkV1AiagentsList,
					&aiTestsTestFrameworkV1AiagentsDelete,
				},
			},
			{
				Name:     "ai:tests:test-framework:v1:metrics",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiTestsTestFrameworkV1MetricsCreate,
					&aiTestsTestFrameworkV1MetricsRetrieve,
					&aiTestsTestFrameworkV1MetricsUpdate,
					&aiTestsTestFrameworkV1MetricsList,
					&aiTestsTestFrameworkV1MetricsDelete,
					&aiTestsTestFrameworkV1MetricsBulkCreate,
					&aiTestsTestFrameworkV1MetricsGenerateMetrics,
					&aiTestsTestFrameworkV1MetricsRetrieveGenerateMetricsProgress,
				},
			},
			{
				Name:     "ai:tests:test-framework:v1:results",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiTestsTestFrameworkV1ResultsRetrieve,
					&aiTestsTestFrameworkV1ResultsList,
					&aiTestsTestFrameworkV1ResultsDelete,
					&aiTestsTestFrameworkV1ResultsRerun,
				},
			},
			{
				Name:     "ai:tests:test-framework:v1:scenarios",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiTestsTestFrameworkV1ScenariosCreate,
					&aiTestsTestFrameworkV1ScenariosRetrieve,
					&aiTestsTestFrameworkV1ScenariosUpdate,
					&aiTestsTestFrameworkV1ScenariosList,
					&aiTestsTestFrameworkV1ScenariosDelete,
					&aiTestsTestFrameworkV1ScenariosGenerateBg,
					&aiTestsTestFrameworkV1ScenariosRetrieveExportScenarios,
					&aiTestsTestFrameworkV1ScenariosRetrieveGenerateProgress,
					&aiTestsTestFrameworkV1ScenariosRetrieveScenarioAgentProgress,
					&aiTestsTestFrameworkV1ScenariosRunScenarios,
					&aiTestsTestFrameworkV1ScenariosScenarioAgent,
				},
			},
			{
				Name:     "ai:sandboxes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiSandboxesCreate,
					&aiSandboxesRetrieve,
					&aiSandboxesUpdate,
					&aiSandboxesList,
					&aiSandboxesRetrieveLogs,
					&aiSandboxesRetrieveMetrics,
					&aiSandboxesRetrieveWait,
					&aiSandboxesTerminate,
				},
			},
			{
				Name:     "ai:sandboxes:execs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiSandboxesExecsCreate,
					&aiSandboxesExecsRetrieve,
					&aiSandboxesExecsList,
					&aiSandboxesExecsKill,
				},
			},
			{
				Name:     "ai:sandboxes:execs:stdin",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiSandboxesExecsStdinClose,
				},
			},
			{
				Name:     "ai:sandboxes:files",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiSandboxesFilesCreate,
					&aiSandboxesFilesList,
					&aiSandboxesFilesDeleteAll,
				},
			},
			{
				Name:     "ai:sandboxes:stdin",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&aiSandboxesStdinClose,
				},
			},
			{
				Name:     "audit-events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&auditEventsList,
				},
			},
			{
				Name:     "authentication-providers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&authenticationProvidersCreate,
					&authenticationProvidersRetrieve,
					&authenticationProvidersUpdate,
					&authenticationProvidersList,
					&authenticationProvidersDelete,
				},
			},
			{
				Name:     "available-phone-number-blocks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&availablePhoneNumberBlocksList,
				},
			},
			{
				Name:     "available-phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&availablePhoneNumbersList,
				},
			},
			{
				Name:     "balance",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&balanceRetrieve,
				},
			},
			{
				Name:     "billing-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&billingGroupsCreate,
					&billingGroupsRetrieve,
					&billingGroupsUpdate,
					&billingGroupsList,
					&billingGroupsDelete,
				},
			},
			{
				Name:     "bulk-sim-card-actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&bulkSimCardActionsRetrieve,
					&bulkSimCardActionsList,
				},
			},
			{
				Name:     "bundle-pricing:billing-bundles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&bundlePricingBillingBundlesRetrieve,
					&bundlePricingBillingBundlesList,
				},
			},
			{
				Name:     "bundle-pricing:user-bundles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&bundlePricingUserBundlesCreate,
					&bundlePricingUserBundlesRetrieve,
					&bundlePricingUserBundlesList,
					&bundlePricingUserBundlesDeactivate,
					&bundlePricingUserBundlesListResources,
					&bundlePricingUserBundlesListUnused,
				},
			},
			{
				Name:     "call-control-applications",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&callControlApplicationsCreate,
					&callControlApplicationsRetrieve,
					&callControlApplicationsUpdate,
					&callControlApplicationsList,
					&callControlApplicationsDelete,
				},
			},
			{
				Name:     "call-events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&callEventsList,
				},
			},
			{
				Name:     "calls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&callsDial,
					&callsRetrieveStatus,
				},
			},
			{
				Name:     "calls:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&callsActionsAddAIAssistantMessages,
					&callsActionsAnswer,
					&callsActionsBridge,
					&callsActionsEnqueue,
					&callsActionsGather,
					&callsActionsGatherUsingAI,
					&callsActionsGatherUsingAudio,
					&callsActionsGatherUsingSpeak,
					&callsActionsHangup,
					&callsActionsJoinAIAssistant,
					&callsActionsLeaveQueue,
					&callsActionsPauseRecording,
					&callsActionsPay,
					&callsActionsRefer,
					&callsActionsReject,
					&callsActionsResumeRecording,
					&callsActionsSendDtmf,
					&callsActionsSendSipInfo,
					&callsActionsSpeak,
					&callsActionsStartAIAssistant,
					&callsActionsStartConversationRelay,
					&callsActionsStartForking,
					&callsActionsStartNoiseSuppression,
					&callsActionsStartPlayback,
					&callsActionsStartRecording,
					&callsActionsStartSiprec,
					&callsActionsStartStreaming,
					&callsActionsStartTranscription,
					&callsActionsStopAIAssistant,
					&callsActionsStopConversationRelay,
					&callsActionsStopForking,
					&callsActionsStopGather,
					&callsActionsStopNoiseSuppression,
					&callsActionsStopPlayback,
					&callsActionsStopRecording,
					&callsActionsStopSiprec,
					&callsActionsStopStreaming,
					&callsActionsStopTranscription,
					&callsActionsSwitchSupervisorRole,
					&callsActionsTransfer,
					&callsActionsUpdateClientState,
				},
			},
			{
				Name:     "channel-zones",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&channelZonesUpdate,
					&channelZonesList,
				},
			},
			{
				Name:     "charges-breakdown",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&chargesBreakdownRetrieve,
				},
			},
			{
				Name:     "charges-summary",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&chargesSummaryRetrieve,
				},
			},
			{
				Name:     "comments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&commentsCreate,
					&commentsRetrieve,
					&commentsList,
					&commentsMarkAsRead,
				},
			},
			{
				Name:     "conferences",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&conferencesCreate,
					&conferencesRetrieve,
					&conferencesList,
					&conferencesListParticipants,
					&conferencesRetrieveParticipant,
					&conferencesUpdateParticipant,
				},
			},
			{
				Name:     "conferences:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&conferencesActionsUpdate,
					&conferencesActionsEndConference,
					&conferencesActionsGatherDtmfAudio,
					&conferencesActionsHold,
					&conferencesActionsJoin,
					&conferencesActionsLeave,
					&conferencesActionsMute,
					&conferencesActionsPlay,
					&conferencesActionsRecordPause,
					&conferencesActionsRecordResume,
					&conferencesActionsRecordStart,
					&conferencesActionsRecordStop,
					&conferencesActionsSendDtmf,
					&conferencesActionsSpeak,
					&conferencesActionsStop,
					&conferencesActionsUnhold,
					&conferencesActionsUnmute,
				},
			},
			{
				Name:     "connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&connectionsRetrieve,
					&connectionsList,
					&connectionsListActiveCalls,
					&connectionsRetrieveCount,
				},
			},
			{
				Name:     "country-coverage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&countryCoverageRetrieve,
					&countryCoverageRetrieveCountry,
				},
			},
			{
				Name:     "credential-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&credentialConnectionsCreate,
					&credentialConnectionsRetrieve,
					&credentialConnectionsUpdate,
					&credentialConnectionsList,
					&credentialConnectionsDelete,
				},
			},
			{
				Name:     "credential-connections:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&credentialConnectionsActionsCheckRegistrationStatus,
				},
			},
			{
				Name:     "custom-storage-credentials",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&customStorageCredentialsCreate,
					&customStorageCredentialsRetrieve,
					&customStorageCredentialsUpdate,
					&customStorageCredentialsDelete,
				},
			},
			{
				Name:     "customer-service-records",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&customerServiceRecordsCreate,
					&customerServiceRecordsRetrieve,
					&customerServiceRecordsList,
					&customerServiceRecordsVerifyPhoneNumberCoverage,
				},
			},
			{
				Name:     "detail-records",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&detailRecordsList,
				},
			},
			{
				Name:     "dialogflow-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dialogflowConnectionsCreate,
					&dialogflowConnectionsRetrieve,
					&dialogflowConnectionsUpdate,
					&dialogflowConnectionsDelete,
				},
			},
			{
				Name:     "document-links",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&documentLinksList,
				},
			},
			{
				Name:     "documents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&documentsRetrieve,
					&documentsUpdate,
					&documentsList,
					&documentsDelete,
					&documentsDownload,
					&documentsGenerateDownloadLink,
					&documentsUpload,
					&documentsUploadJson,
				},
			},
			{
				Name:     "dynamic-emergency-addresses",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dynamicEmergencyAddressesCreate,
					&dynamicEmergencyAddressesRetrieve,
					&dynamicEmergencyAddressesList,
					&dynamicEmergencyAddressesDelete,
				},
			},
			{
				Name:     "dynamic-emergency-endpoints",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dynamicEmergencyEndpointsCreate,
					&dynamicEmergencyEndpointsRetrieve,
					&dynamicEmergencyEndpointsList,
					&dynamicEmergencyEndpointsDelete,
				},
			},
			{
				Name:     "external-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&externalConnectionsCreate,
					&externalConnectionsRetrieve,
					&externalConnectionsUpdate,
					&externalConnectionsList,
					&externalConnectionsDelete,
					&externalConnectionsUpdateLocation,
				},
			},
			{
				Name:     "external-connections:log-messages",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&externalConnectionsLogMessagesRetrieve,
					&externalConnectionsLogMessagesList,
					&externalConnectionsLogMessagesDismiss,
				},
			},
			{
				Name:     "external-connections:civic-addresses",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&externalConnectionsCivicAddressesRetrieve,
					&externalConnectionsCivicAddressesList,
				},
			},
			{
				Name:     "external-connections:phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&externalConnectionsPhoneNumbersRetrieve,
					&externalConnectionsPhoneNumbersUpdate,
					&externalConnectionsPhoneNumbersList,
				},
			},
			{
				Name:     "external-connections:releases",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&externalConnectionsReleasesRetrieve,
					&externalConnectionsReleasesList,
				},
			},
			{
				Name:     "external-connections:uploads",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&externalConnectionsUploadsCreate,
					&externalConnectionsUploadsRetrieve,
					&externalConnectionsUploadsList,
					&externalConnectionsUploadsPendingCount,
					&externalConnectionsUploadsRefreshStatus,
					&externalConnectionsUploadsRetry,
				},
			},
			{
				Name:     "fax-applications",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&faxApplicationsCreate,
					&faxApplicationsRetrieve,
					&faxApplicationsUpdate,
					&faxApplicationsList,
					&faxApplicationsDelete,
				},
			},
			{
				Name:     "faxes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&faxesCreate,
					&faxesRetrieve,
					&faxesList,
					&faxesDelete,
				},
			},
			{
				Name:     "faxes:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&faxesActionsCancel,
					&faxesActionsRefresh,
				},
			},
			{
				Name:     "fqdn-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&fqdnConnectionsCreate,
					&fqdnConnectionsRetrieve,
					&fqdnConnectionsUpdate,
					&fqdnConnectionsList,
					&fqdnConnectionsDelete,
				},
			},
			{
				Name:     "fqdn-connections:fqdn-authentication",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&fqdnConnectionsFqdnAuthenticationList,
					&fqdnConnectionsFqdnAuthenticationPatchAll,
				},
			},
			{
				Name:     "fqdns",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&fqdnsCreate,
					&fqdnsRetrieve,
					&fqdnsUpdate,
					&fqdnsList,
					&fqdnsDelete,
				},
			},
			{
				Name:     "global-ip-allowed-ports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPAllowedPortsList,
				},
			},
			{
				Name:     "global-ip-assignments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPAssignmentsCreate,
					&globalIPAssignmentsRetrieve,
					&globalIPAssignmentsUpdate,
					&globalIPAssignmentsList,
					&globalIPAssignmentsDelete,
				},
			},
			{
				Name:     "global-ip-assignments-usage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPAssignmentsUsageRetrieve,
				},
			},
			{
				Name:     "global-ip-health-check-types",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPHealthCheckTypesList,
				},
			},
			{
				Name:     "global-ip-health-checks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPHealthChecksCreate,
					&globalIPHealthChecksRetrieve,
					&globalIPHealthChecksList,
					&globalIPHealthChecksDelete,
				},
			},
			{
				Name:     "global-ip-latency",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPLatencyRetrieve,
				},
			},
			{
				Name:     "global-ip-protocols",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPProtocolsList,
				},
			},
			{
				Name:     "global-ips",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&globalIPsCreate,
					&globalIPsRetrieve,
					&globalIPsList,
					&globalIPsDelete,
				},
			},
			{
				Name:     "inbound-channels",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&inboundChannelsUpdate,
					&inboundChannelsList,
				},
			},
			{
				Name:     "integration-secrets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&integrationSecretsCreate,
					&integrationSecretsList,
					&integrationSecretsDelete,
				},
			},
			{
				Name:     "inventory-coverage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&inventoryCoverageList,
				},
			},
			{
				Name:     "invoices",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&invoicesRetrieve,
					&invoicesList,
				},
			},
			{
				Name:     "ip-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&ipConnectionsCreate,
					&ipConnectionsRetrieve,
					&ipConnectionsUpdate,
					&ipConnectionsList,
					&ipConnectionsDelete,
				},
			},
			{
				Name:     "ips",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&ipsCreate,
					&ipsRetrieve,
					&ipsUpdate,
					&ipsList,
					&ipsDelete,
				},
			},
			{
				Name:     "ledger-billing-group-reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&ledgerBillingGroupReportsCreate,
					&ledgerBillingGroupReportsRetrieve,
				},
			},
			{
				Name:     "list",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&listRetrieveAll,
					&listRetrieveByZone,
				},
			},
			{
				Name:     "managed-accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&managedAccountsCreate,
					&managedAccountsRetrieve,
					&managedAccountsUpdate,
					&managedAccountsList,
					&managedAccountsGetAllocatableGlobalOutboundChannels,
					&managedAccountsUpdateGlobalChannelLimit,
				},
			},
			{
				Name:     "managed-accounts:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&managedAccountsActionsDisable,
					&managedAccountsActionsEnable,
				},
			},
			{
				Name:     "media",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mediaRetrieve,
					&mediaUpdate,
					&mediaList,
					&mediaDelete,
					&mediaDownload,
					&mediaUpload,
				},
			},
			{
				Name:     "messages",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagesRetrieve,
					&messagesCancelScheduled,
					&messagesRetrieveGroupMessages,
					&messagesSend,
					&messagesSendGroupMms,
					&messagesSendLongCode,
					&messagesSendNumberPool,
					&messagesSendShortCode,
					&messagesSendWithAlphanumericSender,
					&messagesWhatsapp,
				},
			},
			{
				Name:     "messages:rcs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagesRcsGenerateDeeplink,
					&messagesRcsSend,
				},
			},
			{
				Name:     "messaging:rcs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingRcsInviteTestNumber,
					&messagingRcsListBulkCapabilities,
					&messagingRcsRetrieveCapabilities,
				},
			},
			{
				Name:     "messaging:rcs:agents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingRcsAgentsRetrieve,
					&messagingRcsAgentsUpdate,
					&messagingRcsAgentsList,
				},
			},
			{
				Name:     "messaging-hosted-number-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingHostedNumberOrdersCreate,
					&messagingHostedNumberOrdersRetrieve,
					&messagingHostedNumberOrdersList,
					&messagingHostedNumberOrdersDelete,
					&messagingHostedNumberOrdersCheckEligibility,
					&messagingHostedNumberOrdersCreateVerificationCodes,
					&messagingHostedNumberOrdersValidateCodes,
				},
			},
			{
				Name:     "messaging-hosted-number-orders:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingHostedNumberOrdersActionsUploadFile,
				},
			},
			{
				Name:     "messaging-hosted-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingHostedNumbersRetrieve,
					&messagingHostedNumbersUpdate,
					&messagingHostedNumbersList,
					&messagingHostedNumbersDelete,
				},
			},
			{
				Name:     "messaging-numbers-bulk-updates",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingNumbersBulkUpdatesCreate,
					&messagingNumbersBulkUpdatesRetrieve,
				},
			},
			{
				Name:     "messaging-optouts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingOptoutsList,
				},
			},
			{
				Name:     "messaging-profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingProfilesCreate,
					&messagingProfilesRetrieve,
					&messagingProfilesUpdate,
					&messagingProfilesList,
					&messagingProfilesDelete,
					&messagingProfilesListAlphanumericSenderIDs,
					&messagingProfilesListPhoneNumbers,
					&messagingProfilesListShortCodes,
					&messagingProfilesRetrieveMetrics,
				},
			},
			{
				Name:     "messaging-profiles:autoresp-configs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingProfilesAutorespConfigsCreate,
					&messagingProfilesAutorespConfigsRetrieve,
					&messagingProfilesAutorespConfigsUpdate,
					&messagingProfilesAutorespConfigsList,
					&messagingProfilesAutorespConfigsDelete,
				},
			},
			{
				Name:     "messaging-profiles:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingProfilesActionsRegenerateSecret,
				},
			},
			{
				Name:     "messaging-tollfree:verification:requests",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingTollfreeVerificationRequestsCreate,
					&messagingTollfreeVerificationRequestsRetrieve,
					&messagingTollfreeVerificationRequestsUpdate,
					&messagingTollfreeVerificationRequestsList,
					&messagingTollfreeVerificationRequestsDelete,
				},
			},
			{
				Name:     "messaging-url-domains",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingURLDomainsList,
				},
			},
			{
				Name:     "mobile-network-operators",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mobileNetworkOperatorsList,
				},
			},
			{
				Name:     "mobile-push-credentials",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mobilePushCredentialsCreate,
					&mobilePushCredentialsRetrieve,
					&mobilePushCredentialsList,
					&mobilePushCredentialsDelete,
				},
			},
			{
				Name:     "network-coverage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&networkCoverageList,
				},
			},
			{
				Name:     "networks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&networksCreate,
					&networksRetrieve,
					&networksUpdate,
					&networksList,
					&networksDelete,
					&networksListInterfaces,
				},
			},
			{
				Name:     "networks:default-gateway",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&networksDefaultGatewayCreate,
					&networksDefaultGatewayRetrieve,
					&networksDefaultGatewayDelete,
				},
			},
			{
				Name:     "notification-channels",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&notificationChannelsCreate,
					&notificationChannelsRetrieve,
					&notificationChannelsList,
					&notificationChannelsDelete,
				},
			},
			{
				Name:     "notification-event-conditions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&notificationEventConditionsList,
				},
			},
			{
				Name:     "notification-events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&notificationEventsList,
				},
			},
			{
				Name:     "notification-profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&notificationProfilesCreate,
					&notificationProfilesRetrieve,
					&notificationProfilesUpdate,
					&notificationProfilesList,
					&notificationProfilesDelete,
				},
			},
			{
				Name:     "notification-settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&notificationSettingsCreate,
					&notificationSettingsRetrieve,
					&notificationSettingsList,
					&notificationSettingsDelete,
				},
			},
			{
				Name:     "number-block-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&numberBlockOrdersCreate,
					&numberBlockOrdersRetrieve,
					&numberBlockOrdersList,
				},
			},
			{
				Name:     "number-lookup",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&numberLookupRetrieve,
				},
			},
			{
				Name:     "number-order-phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&numberOrderPhoneNumbersRetrieve,
					&numberOrderPhoneNumbersList,
					&numberOrderPhoneNumbersUpdateRequirementGroup,
					&numberOrderPhoneNumbersUpdateRequirements,
				},
			},
			{
				Name:     "number-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&numberOrdersCreate,
					&numberOrdersRetrieve,
					&numberOrdersUpdate,
					&numberOrdersList,
				},
			},
			{
				Name:     "number-reservations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&numberReservationsCreate,
					&numberReservationsRetrieve,
					&numberReservationsList,
				},
			},
			{
				Name:     "number-reservations:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&numberReservationsActionsExtend,
				},
			},
			{
				Name:     "numbers-features",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&numbersFeaturesCreate,
				},
			},
			{
				Name:     "operator-connect:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&operatorConnectActionsRefresh,
				},
			},
			{
				Name:     "ota-updates",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&otaUpdatesRetrieve,
					&otaUpdatesList,
				},
			},
			{
				Name:     "outbound-voice-profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&outboundVoiceProfilesCreate,
					&outboundVoiceProfilesRetrieve,
					&outboundVoiceProfilesUpdate,
					&outboundVoiceProfilesList,
					&outboundVoiceProfilesDelete,
				},
			},
			{
				Name:     "payment",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&paymentCreateStoredPaymentTransaction,
				},
			},
			{
				Name:     "payment:auto-recharge-prefs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&paymentAutoRechargePrefsUpdate,
					&paymentAutoRechargePrefsList,
				},
			},
			{
				Name:     "phone-number-blocks:jobs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumberBlocksJobsRetrieve,
					&phoneNumberBlocksJobsList,
					&phoneNumberBlocksJobsDeletePhoneNumberBlock,
				},
			},
			{
				Name:     "phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersRetrieve,
					&phoneNumbersUpdate,
					&phoneNumbersList,
					&phoneNumbersDelete,
					&phoneNumbersSlimList,
				},
			},
			{
				Name:     "phone-numbers:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersActionsChangeBundleStatus,
					&phoneNumbersActionsEnableEmergency,
					&phoneNumbersActionsVerifyOwnership,
				},
			},
			{
				Name:     "phone-numbers:csv-downloads",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersCsvDownloadsCreate,
					&phoneNumbersCsvDownloadsRetrieve,
					&phoneNumbersCsvDownloadsList,
				},
			},
			{
				Name:     "phone-numbers:jobs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersJobsRetrieve,
					&phoneNumbersJobsList,
					&phoneNumbersJobsDeleteBatch,
					&phoneNumbersJobsUpdateBatch,
					&phoneNumbersJobsUpdateEmergencySettingsBatch,
				},
			},
			{
				Name:     "phone-numbers:messaging",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersMessagingRetrieve,
					&phoneNumbersMessagingUpdate,
					&phoneNumbersMessagingList,
				},
			},
			{
				Name:     "phone-numbers:voice",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersVoiceRetrieve,
					&phoneNumbersVoiceUpdate,
					&phoneNumbersVoiceList,
				},
			},
			{
				Name:     "phone-numbers:voicemail",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersVoicemailCreate,
					&phoneNumbersVoicemailRetrieve,
					&phoneNumbersVoicemailUpdate,
				},
			},
			{
				Name:     "phone-numbers-regulatory-requirements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&phoneNumbersRegulatoryRequirementsRetrieve,
				},
			},
			{
				Name:     "portability-checks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portabilityChecksRun,
				},
			},
			{
				Name:     "porting",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingListUkCarriers,
				},
			},
			{
				Name:     "porting:events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingEventsRetrieve,
					&portingEventsList,
					&portingEventsRepublish,
				},
			},
			{
				Name:     "porting:reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingReportsCreate,
					&portingReportsRetrieve,
					&portingReportsList,
				},
			},
			{
				Name:     "porting:loa-configurations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingLoaConfigurationsCreate,
					&portingLoaConfigurationsRetrieve,
					&portingLoaConfigurationsUpdate,
					&portingLoaConfigurationsList,
					&portingLoaConfigurationsDelete,
					&portingLoaConfigurationsPreview,
					&portingLoaConfigurationsPreview0,
					&portingLoaConfigurationsPreview1,
				},
			},
			{
				Name:     "porting-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersCreate,
					&portingOrdersRetrieve,
					&portingOrdersUpdate,
					&portingOrdersList,
					&portingOrdersDelete,
					&portingOrdersRetrieveAllowedFocWindows,
					&portingOrdersRetrieveExceptionTypes,
					&portingOrdersRetrieveLoaTemplate,
					&portingOrdersRetrieveRequirements,
					&portingOrdersRetrieveSubRequest,
				},
			},
			{
				Name:     "porting-orders:phone-number-configurations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersPhoneNumberConfigurationsCreate,
					&portingOrdersPhoneNumberConfigurationsList,
				},
			},
			{
				Name:     "porting-orders:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersActionsActivate,
					&portingOrdersActionsCancel,
					&portingOrdersActionsConfirm,
					&portingOrdersActionsShare,
				},
			},
			{
				Name:     "porting-orders:activation-jobs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersActivationJobsRetrieve,
					&portingOrdersActivationJobsUpdate,
					&portingOrdersActivationJobsList,
				},
			},
			{
				Name:     "porting-orders:additional-documents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersAdditionalDocumentsCreate,
					&portingOrdersAdditionalDocumentsList,
					&portingOrdersAdditionalDocumentsDelete,
				},
			},
			{
				Name:     "porting-orders:comments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersCommentsCreate,
					&portingOrdersCommentsList,
				},
			},
			{
				Name:     "porting-orders:verification-codes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersVerificationCodesList,
					&portingOrdersVerificationCodesSend,
					&portingOrdersVerificationCodesVerify,
				},
			},
			{
				Name:     "porting-orders:action-requirements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersActionRequirementsList,
					&portingOrdersActionRequirementsInitiate,
				},
			},
			{
				Name:     "porting-orders:associated-phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersAssociatedPhoneNumbersCreate,
					&portingOrdersAssociatedPhoneNumbersList,
					&portingOrdersAssociatedPhoneNumbersDelete,
				},
			},
			{
				Name:     "porting-orders:phone-number-blocks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersPhoneNumberBlocksCreate,
					&portingOrdersPhoneNumberBlocksList,
					&portingOrdersPhoneNumberBlocksDelete,
				},
			},
			{
				Name:     "porting-orders:phone-number-extensions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingOrdersPhoneNumberExtensionsCreate,
					&portingOrdersPhoneNumberExtensionsList,
					&portingOrdersPhoneNumberExtensionsDelete,
				},
			},
			{
				Name:     "porting-phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portingPhoneNumbersList,
				},
			},
			{
				Name:     "portouts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portoutsRetrieve,
					&portoutsList,
					&portoutsListRejectionCodes,
					&portoutsUpdateStatus,
				},
			},
			{
				Name:     "portouts:events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portoutsEventsRetrieve,
					&portoutsEventsList,
					&portoutsEventsRepublish,
				},
			},
			{
				Name:     "portouts:reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portoutsReportsCreate,
					&portoutsReportsRetrieve,
					&portoutsReportsList,
				},
			},
			{
				Name:     "portouts:comments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portoutsCommentsCreate,
					&portoutsCommentsList,
				},
			},
			{
				Name:     "portouts:supporting-documents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&portoutsSupportingDocumentsCreate,
					&portoutsSupportingDocumentsList,
				},
			},
			{
				Name:     "private-wireless-gateways",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&privateWirelessGatewaysCreate,
					&privateWirelessGatewaysRetrieve,
					&privateWirelessGatewaysList,
					&privateWirelessGatewaysDelete,
				},
			},
			{
				Name:     "public-internet-gateways",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&publicInternetGatewaysCreate,
					&publicInternetGatewaysRetrieve,
					&publicInternetGatewaysList,
					&publicInternetGatewaysDelete,
				},
			},
			{
				Name:     "queues",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&queuesCreate,
					&queuesRetrieve,
					&queuesUpdate,
					&queuesList,
					&queuesDelete,
				},
			},
			{
				Name:     "queues:calls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&queuesCallsRetrieve,
					&queuesCallsUpdate,
					&queuesCallsList,
					&queuesCallsRemove,
				},
			},
			{
				Name:     "rcs:agents",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&rcsAgentsCreate,
					&rcsAgentsRetrieve,
					&rcsAgentsUpdate,
					&rcsAgentsList,
					&rcsAgentsLaunch,
					&rcsAgentsRetrieveCarrierApprovals,
					&rcsAgentsSubmit,
				},
			},
			{
				Name:     "rcs:agents:test-devices",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&rcsAgentsTestDevicesCreate,
					&rcsAgentsTestDevicesList,
					&rcsAgentsTestDevicesDelete,
				},
			},
			{
				Name:     "rcs:brands",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&rcsBrandsCreate,
					&rcsBrandsRetrieve,
					&rcsBrandsUpdate,
					&rcsBrandsList,
					&rcsBrandsSubmit,
				},
			},
			{
				Name:     "recording-transcriptions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&recordingTranscriptionsRetrieve,
					&recordingTranscriptionsList,
					&recordingTranscriptionsDelete,
				},
			},
			{
				Name:     "recordings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&recordingsRetrieve,
					&recordingsList,
					&recordingsDelete,
				},
			},
			{
				Name:     "recordings:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&recordingsActionsDelete,
				},
			},
			{
				Name:     "regions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&regionsList,
				},
			},
			{
				Name:     "regulatory-requirements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&regulatoryRequirementsRetrieve,
				},
			},
			{
				Name:     "reports:cdr-usage-reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&reportsCdrUsageReportsFetchSync,
				},
			},
			{
				Name:     "reports:mdr-usage-reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&reportsMdrUsageReportsCreate,
					&reportsMdrUsageReportsRetrieve,
					&reportsMdrUsageReportsList,
					&reportsMdrUsageReportsDelete,
					&reportsMdrUsageReportsFetchSync,
				},
			},
			{
				Name:     "speech-to-text",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&speechToTextListProviders,
					&speechToTextRetrieveTranscription,
				},
			},
			{
				Name:     "requirement-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&requirementGroupsCreate,
					&requirementGroupsRetrieve,
					&requirementGroupsUpdate,
					&requirementGroupsList,
					&requirementGroupsDelete,
					&requirementGroupsSubmitForApproval,
				},
			},
			{
				Name:     "requirement-types",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&requirementTypesRetrieve,
					&requirementTypesList,
				},
			},
			{
				Name:     "requirements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&requirementsRetrieve,
					&requirementsList,
				},
			},
			{
				Name:     "room-compositions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&roomCompositionsCreate,
					&roomCompositionsRetrieve,
					&roomCompositionsList,
					&roomCompositionsDelete,
				},
			},
			{
				Name:     "room-participants",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&roomParticipantsRetrieve,
					&roomParticipantsList,
				},
			},
			{
				Name:     "room-recordings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&roomRecordingsRetrieve,
					&roomRecordingsList,
					&roomRecordingsDelete,
					&roomRecordingsDeleteBulk,
				},
			},
			{
				Name:     "rooms",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&roomsCreate,
					&roomsRetrieve,
					&roomsUpdate,
					&roomsList,
					&roomsDelete,
				},
			},
			{
				Name:     "rooms:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&roomsActionsGenerateJoinClientToken,
					&roomsActionsRefreshClientToken,
				},
			},
			{
				Name:     "rooms:sessions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&roomsSessionsRetrieve,
					&roomsSessionsList0,
					&roomsSessionsList1,
					&roomsSessionsRetrieveParticipants,
				},
			},
			{
				Name:     "rooms:sessions:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&roomsSessionsActionsEnd,
					&roomsSessionsActionsKick,
					&roomsSessionsActionsMute,
					&roomsSessionsActionsUnmute,
				},
			},
			{
				Name:     "seti",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&setiRetrieveBlackBoxTestResults,
				},
			},
			{
				Name:     "short-codes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&shortCodesRetrieve,
					&shortCodesUpdate,
					&shortCodesList,
				},
			},
			{
				Name:     "sim-card-data-usage-notifications",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&simCardDataUsageNotificationsCreate,
					&simCardDataUsageNotificationsRetrieve,
					&simCardDataUsageNotificationsUpdate,
					&simCardDataUsageNotificationsList,
					&simCardDataUsageNotificationsDelete,
				},
			},
			{
				Name:     "sim-card-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&simCardGroupsCreate,
					&simCardGroupsRetrieve,
					&simCardGroupsUpdate,
					&simCardGroupsList,
					&simCardGroupsDelete,
				},
			},
			{
				Name:     "sim-card-groups:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&simCardGroupsActionsRetrieve,
					&simCardGroupsActionsList,
					&simCardGroupsActionsRemovePrivateWirelessGateway,
					&simCardGroupsActionsRemoveWirelessBlocklist,
					&simCardGroupsActionsSetPrivateWirelessGateway,
					&simCardGroupsActionsSetWirelessBlocklist,
				},
			},
			{
				Name:     "sim-card-order-preview",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&simCardOrderPreviewPreview,
				},
			},
			{
				Name:     "sim-card-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&simCardOrdersCreate,
					&simCardOrdersRetrieve,
					&simCardOrdersList,
				},
			},
			{
				Name:     "sim-cards",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&simCardsRetrieve,
					&simCardsUpdate,
					&simCardsList,
					&simCardsDelete,
					&simCardsGetActivationCode,
					&simCardsGetDeviceDetails,
					&simCardsGetPublicIP,
					&simCardsListWirelessConnectivityLogs,
				},
			},
			{
				Name:     "sim-cards:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&simCardsActionsRetrieve,
					&simCardsActionsList,
					&simCardsActionsBulkDisableVoice,
					&simCardsActionsBulkEnableVoice,
					&simCardsActionsBulkSetPublicIPs,
					&simCardsActionsDisable,
					&simCardsActionsDisableVoice,
					&simCardsActionsEnable,
					&simCardsActionsEnableVoice,
					&simCardsActionsRemovePublicIP,
					&simCardsActionsSetPublicIP,
					&simCardsActionsSetStandby,
					&simCardsActionsValidateRegistrationCodes,
				},
			},
			{
				Name:     "siprec-connectors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&siprecConnectorsCreate,
					&siprecConnectorsRetrieve,
					&siprecConnectorsDelete,
				},
			},
			{
				Name:     "storage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageListMigrationSourceCoverage,
				},
			},
			{
				Name:     "storage:buckets",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageBucketsCreatePresignedURL,
				},
			},
			{
				Name:     "storage:buckets:ssl-certificate",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageBucketsSslCertificateCreate,
					&storageBucketsSslCertificateRetrieve,
					&storageBucketsSslCertificateDelete,
				},
			},
			{
				Name:     "storage:buckets:usage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageBucketsUsageGetAPIUsage,
					&storageBucketsUsageGetBucketUsage,
				},
			},
			{
				Name:     "storage:migration-sources",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageMigrationSourcesCreate,
					&storageMigrationSourcesRetrieve,
					&storageMigrationSourcesList,
					&storageMigrationSourcesDelete,
				},
			},
			{
				Name:     "storage:migrations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageMigrationsCreate,
					&storageMigrationsRetrieve,
					&storageMigrationsList,
				},
			},
			{
				Name:     "storage:migrations:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageMigrationsActionsStop,
				},
			},
			{
				Name:     "storage:kvs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageKvsCreate,
					&storageKvsRetrieve,
					&storageKvsList,
					&storageKvsDelete,
				},
			},
			{
				Name:     "storage:kvs:keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageKvsKeysRetrieve,
					&storageKvsKeysUpdate,
					&storageKvsKeysList,
					&storageKvsKeysDelete,
				},
			},
			{
				Name:     "storage:cloudfs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageCloudfsCreate,
					&storageCloudfsRetrieve,
					&storageCloudfsUpdate,
					&storageCloudfsList,
					&storageCloudfsDelete,
				},
			},
			{
				Name:     "storage:cloudfs:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageCloudfsActionsRotateMetaToken,
				},
			},
			{
				Name:     "storage:sqldbs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageSqldbsCreate,
					&storageSqldbsRetrieve,
					&storageSqldbsList,
					&storageSqldbsDelete,
				},
			},
			{
				Name:     "storage:sqldbs:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&storageSqldbsActionsQuery,
				},
			},
			{
				Name:     "sub-number-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&subNumberOrdersRetrieve,
					&subNumberOrdersUpdate,
					&subNumberOrdersList,
					&subNumberOrdersCancel,
					&subNumberOrdersUpdateRequirementGroup,
				},
			},
			{
				Name:     "sub-number-orders-report",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&subNumberOrdersReportCreate,
					&subNumberOrdersReportRetrieve,
					&subNumberOrdersReportDownload,
				},
			},
			{
				Name:     "telephony-credentials",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&telephonyCredentialsCreate,
					&telephonyCredentialsRetrieve,
					&telephonyCredentialsUpdate,
					&telephonyCredentialsList,
					&telephonyCredentialsDelete,
					&telephonyCredentialsCreateToken,
					&telephonyCredentialsRetrieveTokenMaterial,
				},
			},
			{
				Name:     "texml",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlInitiateAICall,
					&texmlSecrets,
				},
			},
			{
				Name:     "texml:calls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlCallsCreate,
				},
			},
			{
				Name:     "texml:accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsRetrieveRecordingsJson,
					&texmlAccountsRetrieveTranscriptionsJson,
				},
			},
			{
				Name:     "texml:accounts:calls",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsCallsRetrieve,
					&texmlAccountsCallsUpdate,
					&texmlAccountsCallsCalls,
					&texmlAccountsCallsRetrieveCalls,
					&texmlAccountsCallsSiprecJson,
					&texmlAccountsCallsStreamsJson,
				},
			},
			{
				Name:     "texml:accounts:calls:recordings-json",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsCallsRecordingsJsonRecordingsJson,
					&texmlAccountsCallsRecordingsJsonRetrieveRecordingsJson,
				},
			},
			{
				Name:     "texml:accounts:calls:recordings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsCallsRecordingsRecordingSidJson,
				},
			},
			{
				Name:     "texml:accounts:calls:siprec",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsCallsSiprecSiprecSidJson,
				},
			},
			{
				Name:     "texml:accounts:calls:streams",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsCallsStreamsStreamingSidJson,
				},
			},
			{
				Name:     "texml:accounts:conferences",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsConferencesRetrieve,
					&texmlAccountsConferencesUpdate,
					&texmlAccountsConferencesRetrieveConferences,
					&texmlAccountsConferencesRetrieveRecordings,
					&texmlAccountsConferencesRetrieveRecordingsJson,
				},
			},
			{
				Name:     "texml:accounts:conferences:participants",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsConferencesParticipantsRetrieve,
					&texmlAccountsConferencesParticipantsUpdate,
					&texmlAccountsConferencesParticipantsDelete,
					&texmlAccountsConferencesParticipantsParticipants,
					&texmlAccountsConferencesParticipantsRetrieveParticipants,
				},
			},
			{
				Name:     "texml:accounts:recordings:json",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsRecordingsJsonDeleteRecordingSidJson,
					&texmlAccountsRecordingsJsonRetrieveRecordingSidJson,
				},
			},
			{
				Name:     "texml:accounts:transcriptions:json",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsTranscriptionsJsonDeleteRecordingTranscriptionSidJson,
					&texmlAccountsTranscriptionsJsonRetrieveRecordingTranscriptionSidJson,
				},
			},
			{
				Name:     "texml:accounts:queues",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlAccountsQueuesCreate,
					&texmlAccountsQueuesRetrieve,
					&texmlAccountsQueuesUpdate,
					&texmlAccountsQueuesList,
					&texmlAccountsQueuesDelete,
				},
			},
			{
				Name:     "texml-applications",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&texmlApplicationsCreate,
					&texmlApplicationsRetrieve,
					&texmlApplicationsUpdate,
					&texmlApplicationsList,
					&texmlApplicationsDelete,
				},
			},
			{
				Name:     "text-to-speech",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&textToSpeechGenerateSpeech,
					&textToSpeechListVoices,
					&textToSpeechRetrieveSpeech,
				},
			},
			{
				Name:     "usage-reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&usageReportsList,
					&usageReportsGetOptions,
					&usageReportsRetrieveSummary,
				},
			},
			{
				Name:     "user-addresses",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&userAddressesCreate,
					&userAddressesRetrieve,
					&userAddressesList,
				},
			},
			{
				Name:     "user-tags",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&userTagsList,
				},
			},
			{
				Name:     "verifications",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&verificationsRetrieve,
					&verificationsTriggerCall,
					&verificationsTriggerFlashcall,
					&verificationsTriggerSMS,
					&verificationsTriggerWhatsappVerification,
				},
			},
			{
				Name:     "verifications:by-phone-number",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&verificationsByPhoneNumberList,
				},
			},
			{
				Name:     "verifications:by-phone-number:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&verificationsByPhoneNumberActionsVerify,
				},
			},
			{
				Name:     "verifications:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&verificationsActionsVerify,
				},
			},
			{
				Name:     "verified-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&verifiedNumbersCreate,
					&verifiedNumbersRetrieve,
					&verifiedNumbersList,
					&verifiedNumbersDelete,
				},
			},
			{
				Name:     "verified-numbers:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&verifiedNumbersActionsSubmitVerificationCode,
				},
			},
			{
				Name:     "verify-profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&verifyProfilesCreate,
					&verifyProfilesRetrieve,
					&verifyProfilesUpdate,
					&verifyProfilesList,
					&verifyProfilesDelete,
					&verifyProfilesCreateTemplate,
					&verifyProfilesRetrieveTemplates,
					&verifyProfilesUpdateTemplate,
				},
			},
			{
				Name:     "virtual-cross-connects",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&virtualCrossConnectsCreate,
					&virtualCrossConnectsRetrieve,
					&virtualCrossConnectsUpdate,
					&virtualCrossConnectsList,
					&virtualCrossConnectsDelete,
				},
			},
			{
				Name:     "virtual-cross-connects-coverage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&virtualCrossConnectsCoverageList,
				},
			},
			{
				Name:     "webhook-deliveries",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webhookDeliveriesRetrieve,
					&webhookDeliveriesList,
				},
			},
			{
				Name:     "wireguard-interfaces",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&wireguardInterfacesCreate,
					&wireguardInterfacesRetrieve,
					&wireguardInterfacesList,
					&wireguardInterfacesDelete,
				},
			},
			{
				Name:     "wireguard-peers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&wireguardPeersCreate,
					&wireguardPeersRetrieve,
					&wireguardPeersUpdate,
					&wireguardPeersList,
					&wireguardPeersDelete,
					&wireguardPeersRetrieveConfig,
				},
			},
			{
				Name:     "wireless",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&wirelessRetrieveRegions,
				},
			},
			{
				Name:     "wireless:detail-records-reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&wirelessDetailRecordsReportsCreate,
					&wirelessDetailRecordsReportsRetrieve,
					&wirelessDetailRecordsReportsList,
					&wirelessDetailRecordsReportsDelete,
				},
			},
			{
				Name:     "wireless-blocklist-values",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&wirelessBlocklistValuesList,
				},
			},
			{
				Name:     "wireless-blocklists",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&wirelessBlocklistsCreate,
					&wirelessBlocklistsRetrieve,
					&wirelessBlocklistsUpdate,
					&wirelessBlocklistsList,
					&wirelessBlocklistsDelete,
				},
			},
			{
				Name:     "well-known",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&wellKnownRetrieveAuthorizationServerMetadata,
					&wellKnownRetrieveProtectedResourceMetadata,
				},
			},
			{
				Name:     "inexplicit-number-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&inexplicitNumberOrdersCreate,
					&inexplicitNumberOrdersRetrieve,
					&inexplicitNumberOrdersList,
				},
			},
			{
				Name:     "mobile-phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mobilePhoneNumbersRetrieve,
					&mobilePhoneNumbersUpdate,
					&mobilePhoneNumbersList,
				},
			},
			{
				Name:     "mobile-phone-numbers:messaging",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mobilePhoneNumbersMessagingRetrieve,
					&mobilePhoneNumbersMessagingList,
				},
			},
			{
				Name:     "mobile-voice-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&mobileVoiceConnectionsCreate,
					&mobileVoiceConnectionsRetrieve,
					&mobileVoiceConnectionsUpdate,
					&mobileVoiceConnectionsList,
					&mobileVoiceConnectionsDelete,
				},
			},
			{
				Name:     "messaging-10dlc",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcGetEnum,
				},
			},
			{
				Name:     "messaging-10dlc:brand",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcBrandCreate,
					&messaging10dlcBrandRetrieve,
					&messaging10dlcBrandUpdate,
					&messaging10dlcBrandList,
					&messaging10dlcBrandDelete,
					&messaging10dlcBrandGetFeedback,
					&messaging10dlcBrandGetSMSOtpByReference,
					&messaging10dlcBrandRetrieveSMSOtpStatus,
					&messaging10dlcBrandRevet,
					&messaging10dlcBrandTriggerSMSOtp,
					&messaging10dlcBrandVerifySMSOtp,
				},
			},
			{
				Name:     "messaging-10dlc:brand:external-vetting",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcBrandExternalVettingList,
					&messaging10dlcBrandExternalVettingImports,
					&messaging10dlcBrandExternalVettingOrder,
				},
			},
			{
				Name:     "messaging-10dlc:campaign",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcCampaignRetrieve,
					&messaging10dlcCampaignUpdate,
					&messaging10dlcCampaignList,
					&messaging10dlcCampaignAcceptSharing,
					&messaging10dlcCampaignDeactivate,
					&messaging10dlcCampaignGetMnoMetadata,
					&messaging10dlcCampaignGetOperationStatus,
					&messaging10dlcCampaignGetSharingStatus,
					&messaging10dlcCampaignSubmitAppeal,
				},
			},
			{
				Name:     "messaging-10dlc:campaign:usecase",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcCampaignUsecaseGetCost,
				},
			},
			{
				Name:     "messaging-10dlc:campaign:osr",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcCampaignOsrGetAttributes,
				},
			},
			{
				Name:     "messaging-10dlc:campaign-builder",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcCampaignBuilderSubmit,
				},
			},
			{
				Name:     "messaging-10dlc:campaign-builder:brand",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcCampaignBuilderBrandQualifyByUsecase,
				},
			},
			{
				Name:     "messaging-10dlc:partner-campaigns",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcPartnerCampaignsRetrieve,
					&messaging10dlcPartnerCampaignsUpdate,
					&messaging10dlcPartnerCampaignsList,
					&messaging10dlcPartnerCampaignsListSharedByMe,
					&messaging10dlcPartnerCampaignsRetrieveSharingStatus,
				},
			},
			{
				Name:     "messaging-10dlc:phone-number-campaigns",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcPhoneNumberCampaignsCreate,
					&messaging10dlcPhoneNumberCampaignsRetrieve,
					&messaging10dlcPhoneNumberCampaignsUpdate,
					&messaging10dlcPhoneNumberCampaignsList,
					&messaging10dlcPhoneNumberCampaignsDelete,
				},
			},
			{
				Name:     "messaging-10dlc:phone-number-assignment-by-profile",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messaging10dlcPhoneNumberAssignmentByProfileAssign,
					&messaging10dlcPhoneNumberAssignmentByProfileListPhoneNumberStatus,
					&messaging10dlcPhoneNumberAssignmentByProfileRetrievePhoneNumberStatus,
					&messaging10dlcPhoneNumberAssignmentByProfileRetrieveStatus,
				},
			},
			{
				Name:     "organizations:users",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationsUsersRetrieve,
					&organizationsUsersList,
					&organizationsUsersGetGroupsReport,
				},
			},
			{
				Name:     "organizations:users:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&organizationsUsersActionsRemove,
				},
			},
			{
				Name:     "alphanumeric-sender-ids",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&alphanumericSenderIDsCreate,
					&alphanumericSenderIDsRetrieve,
					&alphanumericSenderIDsList,
					&alphanumericSenderIDsDelete,
				},
			},
			{
				Name:     "messaging-profile-metrics",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&messagingProfileMetricsList,
				},
			},
			{
				Name:     "session-analysis",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&sessionAnalysisRetrieve,
				},
			},
			{
				Name:     "session-analysis:metadata",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&sessionAnalysisMetadataRetrieve,
					&sessionAnalysisMetadataRetrieveRecordType,
				},
			},
			{
				Name:     "whatsapp:business-accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappBusinessAccountsRetrieve,
					&whatsappBusinessAccountsList,
					&whatsappBusinessAccountsDelete,
				},
			},
			{
				Name:     "whatsapp:business-accounts:phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappBusinessAccountsPhoneNumbersList,
					&whatsappBusinessAccountsPhoneNumbersInitializeVerification,
				},
			},
			{
				Name:     "whatsapp:business-accounts:settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappBusinessAccountsSettingsRetrieve,
					&whatsappBusinessAccountsSettingsUpdate,
				},
			},
			{
				Name:     "whatsapp:templates",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappTemplatesCreate,
					&whatsappTemplatesList,
				},
			},
			{
				Name:     "whatsapp:phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappPhoneNumbersList,
					&whatsappPhoneNumbersDelete,
					&whatsappPhoneNumbersGet,
					&whatsappPhoneNumbersResendVerification,
					&whatsappPhoneNumbersRetrieveConversationWindow,
					&whatsappPhoneNumbersRetrievePhoneNumber,
					&whatsappPhoneNumbersVerify,
				},
			},
			{
				Name:     "whatsapp:phone-numbers:calling-settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappPhoneNumbersCallingSettingsRetrieve,
					&whatsappPhoneNumbersCallingSettingsUpdate,
				},
			},
			{
				Name:     "whatsapp:phone-numbers:profile",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappPhoneNumbersProfileRetrieve,
					&whatsappPhoneNumbersProfileUpdate,
				},
			},
			{
				Name:     "whatsapp:phone-numbers:profile:photo",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappPhoneNumbersProfilePhotoRetrieve,
					&whatsappPhoneNumbersProfilePhotoDelete,
					&whatsappPhoneNumbersProfilePhotoUpload,
				},
			},
			{
				Name:     "whatsapp:phone-numbers:conversational-components",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappPhoneNumbersConversationalComponentsList,
					&whatsappPhoneNumbersConversationalComponentsPatchAll,
				},
			},
			{
				Name:     "whatsapp:phone-numbers:calling-routing",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappPhoneNumbersCallingRoutingList,
					&whatsappPhoneNumbersCallingRoutingPatchAll,
				},
			},
			{
				Name:     "whatsapp:user-data",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappUserDataRetrieve,
					&whatsappUserDataUpdate,
				},
			},
			{
				Name:     "whatsapp:signup",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappSignupList,
					&whatsappSignupRetrieveStatus,
				},
			},
			{
				Name:     "whatsapp:hosted-signups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappHostedSignupsCreate,
					&whatsappHostedSignupsRetrieve,
					&whatsappHostedSignupsList,
				},
			},
			{
				Name:     "whatsapp-message-templates",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&whatsappMessageTemplatesRetrieve,
					&whatsappMessageTemplatesUpdate,
					&whatsappMessageTemplatesDelete,
				},
			},
			{
				Name:     "x402:credit-account",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&x402CreditAccountCreateQuote,
					&x402CreditAccountSettle,
				},
			},
			{
				Name:     "x402:credit-account:payments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&x402CreditAccountPaymentsRetrieve,
					&x402CreditAccountPaymentsList,
				},
			},
			{
				Name:     "voice-clones",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&voiceClonesCreate,
					&voiceClonesUpdate,
					&voiceClonesList,
					&voiceClonesDelete,
					&voiceClonesCreateFromUpload,
					&voiceClonesDownloadSample,
				},
			},
			{
				Name:     "voice-designs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&voiceDesignsCreate,
					&voiceDesignsRetrieve,
					&voiceDesignsList,
					&voiceDesignsDelete,
					&voiceDesignsDeleteVersion,
					&voiceDesignsDownloadSample,
					&voiceDesignsRename,
				},
			},
			{
				Name:     "traffic-policy-profiles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&trafficPolicyProfilesCreate,
					&trafficPolicyProfilesRetrieve,
					&trafficPolicyProfilesUpdate,
					&trafficPolicyProfilesList,
					&trafficPolicyProfilesDelete,
					&trafficPolicyProfilesListServices,
				},
			},
			{
				Name:     "enterprises",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesCreate,
					&enterprisesRetrieve,
					&enterprisesUpdate,
					&enterprisesList,
					&enterprisesDelete,
					&enterprisesBrandedCalling,
				},
			},
			{
				Name:     "enterprises:reputation",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesReputationRetrieve,
					&enterprisesReputationDisable,
					&enterprisesReputationEnable,
					&enterprisesReputationUpdateFrequency,
					&enterprisesReputationUpdateWebhook,
				},
			},
			{
				Name:     "enterprises:reputation:numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesReputationNumbersRetrieve,
					&enterprisesReputationNumbersList,
					&enterprisesReputationNumbersAssociate,
					&enterprisesReputationNumbersDisassociate,
					&enterprisesReputationNumbersOwnershipConfirm,
					&enterprisesReputationNumbersRefresh,
					&enterprisesReputationNumbersRetrieveOwnership,
				},
			},
			{
				Name:     "enterprises:reputation:loa",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesReputationLoaUpdate,
					&enterprisesReputationLoaRender,
				},
			},
			{
				Name:     "enterprises:reputation:remediation",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesReputationRemediationCreate,
					&enterprisesReputationRemediationRetrieve,
					&enterprisesReputationRemediationList,
				},
			},
			{
				Name:     "enterprises:reputation:external-verification",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesReputationExternalVerificationCreate,
					&enterprisesReputationExternalVerificationList,
				},
			},
			{
				Name:     "enterprises:dir",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesDirCreate,
					&enterprisesDirList,
				},
			},
			{
				Name:     "enterprises:verify-email",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&enterprisesVerifyEmailCreate,
					&enterprisesVerifyEmailConfirm,
				},
			},
			{
				Name:     "reputation:numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&reputationNumbersRetrieve,
					&reputationNumbersList,
					&reputationNumbersDelete,
				},
			},
			{
				Name:     "terms-of-service",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&termsOfServiceRetrieveInfo,
					&termsOfServiceRetrieveStatus,
				},
			},
			{
				Name:     "terms-of-service:number-reputation",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&termsOfServiceNumberReputationAgree,
				},
			},
			{
				Name:     "terms-of-service:agreements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&termsOfServiceAgreementsRetrieve,
					&termsOfServiceAgreementsList,
				},
			},
			{
				Name:     "terms-of-service:branded-calling",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&termsOfServiceBrandedCallingAgree,
				},
			},
			{
				Name:     "pronunciation-dicts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pronunciationDictsCreate,
					&pronunciationDictsRetrieve,
					&pronunciationDictsUpdate,
					&pronunciationDictsList,
					&pronunciationDictsDelete,
				},
			},
			{
				Name:     "uac-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&uacConnectionsCreate,
					&uacConnectionsRetrieve,
					&uacConnectionsUpdate,
					&uacConnectionsList,
					&uacConnectionsDelete,
				},
			},
			{
				Name:     "uac-connections:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&uacConnectionsActionsCheckRegistrationStatus,
				},
			},
			{
				Name:     "voice-sdk-call-reports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&voiceSDKCallReportsRetrieve,
					&voiceSDKCallReportsList,
				},
			},
			{
				Name:     "call-reasons",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&callReasonsList,
					&callReasonsValidate,
				},
			},
			{
				Name:     "dir",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dirRetrieve,
					&dirUpdate,
					&dirList,
					&dirDelete,
					&dirBpoLoa,
					&dirListDocumentTypes,
					&dirListInfringementClaims,
					&dirNewLoa,
					&dirRetrieveBpoAuthorizations,
					&dirSubmit,
					&dirUpdateInfringement,
				},
			},
			{
				Name:     "dir:comments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dirCommentsCreate,
					&dirCommentsList,
				},
			},
			{
				Name:     "dir:phone-number-batches",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dirPhoneNumberBatchesRetrieve,
					&dirPhoneNumberBatchesList,
				},
			},
			{
				Name:     "dir:phone-numbers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dirPhoneNumbersList,
					&dirPhoneNumbersAdd,
					&dirPhoneNumbersRemove,
				},
			},
			{
				Name:     "dir:references",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dirReferencesCreate,
					&dirReferencesUpdate,
					&dirReferencesList,
				},
			},
			{
				Name:     "dir:verify-email",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dirVerifyEmailCreate,
					&dirVerifyEmailList,
					&dirVerifyEmailConfirm,
				},
			},
			{
				Name:     "infringement-claims",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&infringementClaimsRetrieve,
					&infringementClaimsContest,
				},
			},
			{
				Name:     "email-blocks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailBlocksCreate,
					&emailBlocksRetrieve,
					&emailBlocksList,
					&emailBlocksDelete,
					&emailBlocksRetrieveEvents,
					&emailBlocksRetrieveExport,
				},
			},
			{
				Name:     "email-blocks:imports",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailBlocksImportsCreate,
					&emailBlocksImportsRetrieve,
				},
			},
			{
				Name:     "email-domains",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailDomainsCreate,
					&emailDomainsRetrieve,
					&emailDomainsUpdate,
					&emailDomainsList,
					&emailDomainsDelete,
					&emailDomainsRetrieveDNSRecords,
					&emailDomainsRetrieveHealth,
					&emailDomainsVerify,
				},
			},
			{
				Name:     "email-domains:webhooks",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailDomainsWebhooksCreate,
					&emailDomainsWebhooksRetrieve,
					&emailDomainsWebhooksUpdate,
					&emailDomainsWebhooksList,
					&emailDomainsWebhooksDelete,
				},
			},
			{
				Name:     "email-events",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailEventsList,
					&emailEventsRetrieveStats,
				},
			},
			{
				Name:     "email-inboxes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesCreate,
					&emailInboxesRetrieve,
					&emailInboxesList,
					&emailInboxesDelete,
				},
			},
			{
				Name:     "email-inboxes:drafts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesDraftsCreate,
					&emailInboxesDraftsRetrieve,
					&emailInboxesDraftsUpdate,
					&emailInboxesDraftsList,
					&emailInboxesDraftsDelete,
					&emailInboxesDraftsPatch,
					&emailInboxesDraftsSend,
				},
			},
			{
				Name:     "email-inboxes:filters",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesFiltersList,
					&emailInboxesFiltersAdd,
					&emailInboxesFiltersDeleteAll,
					&emailInboxesFiltersReplace,
				},
			},
			{
				Name:     "email-inboxes:messages",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesMessagesUpdate,
					&emailInboxesMessagesList,
					&emailInboxesMessagesDrafts,
				},
			},
			{
				Name:     "email-inboxes:messages:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesMessagesActionsForward,
					&emailInboxesMessagesActionsReply,
					&emailInboxesMessagesActionsReplyAll,
				},
			},
			{
				Name:     "email-inboxes:messages:labels",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesMessagesLabelsCreate,
					&emailInboxesMessagesLabelsDeleteAll,
				},
			},
			{
				Name:     "email-inboxes:threads",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesThreadsRetrieve,
					&emailInboxesThreadsList,
				},
			},
			{
				Name:     "email-inboxes:threads:labels",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailInboxesThreadsLabelsCreate,
					&emailInboxesThreadsLabelsDeleteAll,
				},
			},
			{
				Name:     "email-messages",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailMessagesCreate,
					&emailMessagesRetrieve,
					&emailMessagesList,
					&emailMessagesDelete,
					&emailMessagesBatch,
					&emailMessagesDeleteAll,
					&emailMessagesDeleteSchedule,
					&emailMessagesRetrieveEvents,
					&emailMessagesUpdateSchedule,
				},
			},
			{
				Name:     "email-messages:recipients",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailMessagesRecipientsRetrieve,
					&emailMessagesRecipientsList,
				},
			},
			{
				Name:     "email-templates",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailTemplatesCreate,
					&emailTemplatesRetrieve,
					&emailTemplatesUpdate,
					&emailTemplatesList,
					&emailTemplatesDelete,
					&emailTemplatesRender,
					&emailTemplatesReplace,
				},
			},
			{
				Name:     "email-threads",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailThreadsRetrieve,
					&emailThreadsList,
				},
			},
			{
				Name:     "email-unsubscribe-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailUnsubscribeGroupsCreate,
					&emailUnsubscribeGroupsRetrieve,
					&emailUnsubscribeGroupsUpdate,
					&emailUnsubscribeGroupsList,
					&emailUnsubscribeGroupsDelete,
				},
			},
			{
				Name:     "email-unsubscribe-groups:suppressions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailUnsubscribeGroupsSuppressionsCreate,
					&emailUnsubscribeGroupsSuppressionsList,
					&emailUnsubscribeGroupsSuppressionsDelete,
				},
			},
			{
				Name:     "email-validations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailValidationsCreate,
				},
			},
			{
				Name:     "email-validations:batch",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailValidationsBatchCreate,
					&emailValidationsBatchRetrieve,
				},
			},
			{
				Name:     "pricing:products",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&pricingProductsRetrieve,
					&pricingProductsList,
				},
			},
			{
				Name:     "web-search",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webSearchCreate,
					&webSearchContents,
				},
			},
			{
				Name:     "web-search:research",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&webSearchResearchCreate,
					&webSearchResearchRetrieve,
				},
			},
			{
				Name:     "meeting-sessions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&meetingSessionsCreate,
					&meetingSessionsRetrieve,
					&meetingSessionsUpdate,
					&meetingSessionsList,
					&meetingSessionsDelete,
					&meetingSessionsDeleteRecordingMedia,
					&meetingSessionsDeleteTranscript,
					&meetingSessionsRetrieveEvents,
					&meetingSessionsRetrieveMeeting,
					&meetingSessionsRetrieveRecordings,
					&meetingSessionsRetrieveTranscript,
				},
			},
			{
				Name:     "meeting-sessions:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&meetingSessionsActionsSendChat,
					&meetingSessionsActionsSpeak,
					&meetingSessionsActionsStopSpeaking,
				},
			},
			{
				Name:     "meeting-sessions:artifacts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&meetingSessionsArtifactsCreate,
					&meetingSessionsArtifactsRetrieve,
					&meetingSessionsArtifactsList,
				},
			},
			{
				Name:     "external-requirements:sub-number-orders",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&externalRequirementsSubNumberOrdersRetrieve,
					&externalRequirementsSubNumberOrdersUpdate,
				},
			},
			{
				Name:     "compute",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeRetrieve,
				},
			},
			{
				Name:     "compute:funcs",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeFuncsList,
					&computeFuncsRetrieveLogs,
					&computeFuncsRetrieveMetricAggregates,
					&computeFuncsRetrieveRevisions,
					&computeFuncsRetrieveShipInspection,
				},
			},
			{
				Name:     "compute:funcs:export",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&computeFuncsExportCreate,
					&computeFuncsExportList,
					&computeFuncsExportDeleteAll,
				},
			},
			{
				Name:     "noise-suppression-engines",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&noiseSuppressionEnginesList,
				},
			},
			{
				Name:     "bot-challenge",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&botChallengeCreate,
				},
			},
			{
				Name:     "bot-sessions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&botSessionsList,
				},
			},
			{
				Name:     "bot-signup",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&botSignupCreate,
				},
			},
			{
				Name:     "machine-payments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&machinePaymentsAccountCredit,
				},
			},
			{
				Name:     "spend-limits",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&spendLimitsCreate,
					&spendLimitsUpdate,
					&spendLimitsList,
					&spendLimitsDelete,
				},
			},
			{
				Name:     "llm-token-gateway:usage",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&llmTokenGatewayUsageRetrieveExport,
					&llmTokenGatewayUsageRetrieveSummary,
				},
			},
			{
				Name:     "llm-token-gateway:spend",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&llmTokenGatewaySpendRetrieveEvents,
					&llmTokenGatewaySpendRetrieveSummary,
				},
			},
			{
				Name:     "llm-token-gateway:token-groups",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&llmTokenGatewayTokenGroupsCreate,
					&llmTokenGatewayTokenGroupsRetrieve,
					&llmTokenGatewayTokenGroupsUpdate,
					&llmTokenGatewayTokenGroupsList,
					&llmTokenGatewayTokenGroupsDelete,
				},
			},
			{
				Name:     "llm-token-gateway:token-keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&llmTokenGatewayTokenKeysCreate,
					&llmTokenGatewayTokenKeysRetrieve,
					&llmTokenGatewayTokenKeysUpdate,
					&llmTokenGatewayTokenKeysList,
					&llmTokenGatewayTokenKeysDelete,
				},
			},
			{
				Name:     "sip-registration-status",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&sipRegistrationStatusList,
				},
			},
			{
				Name:     "dial-metrics",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dialMetricsList,
				},
			},
			{
				Name:     "tailscale-subnet-routers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&tailscaleSubnetRoutersCreate,
					&tailscaleSubnetRoutersRetrieve,
					&tailscaleSubnetRoutersUpdate,
					&tailscaleSubnetRoutersList,
					&tailscaleSubnetRoutersDelete,
				},
			},
			{
				Name:     "artifact-downloads",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&artifactDownloadsRetrieve,
				},
			},
			{
				Name:     "email:dedicated-ips",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailDedicatedIPsCreate,
					&emailDedicatedIPsRetrieve,
					&emailDedicatedIPsUpdate,
					&emailDedicatedIPsList,
					&emailDedicatedIPsDelete,
				},
			},
			{
				Name:     "email:dedicated-ips:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailDedicatedIPsActionsCompleteWarmup,
					&emailDedicatedIPsActionsPauseWarmup,
					&emailDedicatedIPsActionsResumeWarmup,
					&emailDedicatedIPsActionsStartWarmup,
				},
			},
			{
				Name:     "email:ip-pools",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailIPPoolsCreate,
					&emailIPPoolsRetrieve,
					&emailIPPoolsUpdate,
					&emailIPPoolsList,
					&emailIPPoolsDelete,
				},
			},
			{
				Name:     "email:ip-pools:ips",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&emailIPPoolsIPsCreate,
					&emailIPPoolsIPsDelete,
				},
			},
			{
				Name:     "network-routes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&networkRoutesCreate,
					&networkRoutesRetrieve,
					&networkRoutesList,
					&networkRoutesDelete,
				},
			},
			{
				Name:     "pay-connectors",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&payConnectorsCreate,
					&payConnectorsRetrieve,
					&payConnectorsUpdate,
					&payConnectorsList,
					&payConnectorsDelete,
				},
			},
			{
				Name:     "tunnels",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&tunnelsCreate,
					&tunnelsRetrieve,
					&tunnelsList,
					&tunnelsDelete,
				},
			},
			{
				Name:     "tunnels:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&tunnelsActionsRotateToken,
				},
			},
			{
				Name:     "user-profile",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&userProfileList,
					&userProfilePatchAll,
				},
			},
			{
				Name:     "agent-gateways",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysCreate,
					&agentGatewaysRetrieve,
					&agentGatewaysList,
					&agentGatewaysDelete,
					&agentGatewaysRetrieveModels,
					&agentGatewaysRetrieveSpendLogs,
				},
			},
			{
				Name:     "agent-gateways:apis",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysAPIsCreate,
					&agentGatewaysAPIsUpdate,
					&agentGatewaysAPIsList,
					&agentGatewaysAPIsDelete,
				},
			},
			{
				Name:     "agent-gateways:guardrails",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysGuardrailsCreate,
					&agentGatewaysGuardrailsUpdate,
					&agentGatewaysGuardrailsList,
					&agentGatewaysGuardrailsDelete,
				},
			},
			{
				Name:     "agent-gateways:keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysKeysCreate,
					&agentGatewaysKeysUpdate,
					&agentGatewaysKeysList,
					&agentGatewaysKeysDelete,
				},
			},
			{
				Name:     "agent-gateways:keys:tool-permissions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysKeysToolPermissionsCreate,
					&agentGatewaysKeysToolPermissionsList,
				},
			},
			{
				Name:     "agent-gateways:mcp-servers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysMcpServersCreate,
					&agentGatewaysMcpServersUpdate,
					&agentGatewaysMcpServersList,
					&agentGatewaysMcpServersDelete,
				},
			},
			{
				Name:     "agent-gateways:policies",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysPoliciesCreate,
					&agentGatewaysPoliciesRetrieve,
					&agentGatewaysPoliciesUpdate,
					&agentGatewaysPoliciesList,
					&agentGatewaysPoliciesDelete,
				},
			},
			{
				Name:     "agent-gateways:policy-attachments",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysPolicyAttachmentsCreate,
					&agentGatewaysPolicyAttachmentsList,
					&agentGatewaysPolicyAttachmentsDelete,
				},
			},
			{
				Name:     "agent-gateways:teams",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysTeamsCreate,
					&agentGatewaysTeamsUpdate,
					&agentGatewaysTeamsList,
					&agentGatewaysTeamsDelete,
				},
			},
			{
				Name:     "agent-gateways:teams:tool-permissions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&agentGatewaysTeamsToolPermissionsCreate,
					&agentGatewaysTeamsToolPermissionsList,
				},
			},
			{
				Name:     "calendar-connections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&calendarConnectionsCreate,
					&calendarConnectionsRetrieve,
					&calendarConnectionsUpdate,
					&calendarConnectionsList,
					&calendarConnectionsDelete,
				},
			},
			{
				Name:     "calendar-connections:meetings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&calendarConnectionsMeetingsUpdate,
					&calendarConnectionsMeetingsList,
				},
			},
			{
				Name:     "meeting-bot:calendar",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&meetingBotCalendarRetrieveOAuthCallback,
				},
			},
			{
				Name:     "dns-servers",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&dnsServersCreate,
					&dnsServersRetrieve,
					&dnsServersUpdate,
					&dnsServersList,
					&dnsServersDelete,
				},
			},
			{
				Name:     "iam",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamExplain,
					&iamRetrieveAccessLogs,
					&iamSimulate,
				},
			},
			{
				Name:     "iam:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamActionsRetrieve,
					&iamActionsList,
				},
			},
			{
				Name:     "iam:api-keys",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamAPIKeysList,
					&iamAPIKeysDelete,
				},
			},
			{
				Name:     "iam:api-keys:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamAPIKeysActionsActivate,
					&iamAPIKeysActionsDeactivate,
				},
			},
			{
				Name:     "iam:api-keys:scopes",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamAPIKeysScopesCreate,
					&iamAPIKeysScopesUpdate,
					&iamAPIKeysScopesList,
					&iamAPIKeysScopesDelete,
				},
			},
			{
				Name:     "iam:grants",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamGrantsCreate,
					&iamGrantsList,
					&iamGrantsDelete,
				},
			},
			{
				Name:     "iam:roles",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamRolesCreate,
					&iamRolesRetrieve,
					&iamRolesUpdate,
					&iamRolesList,
					&iamRolesDelete,
				},
			},
			{
				Name:     "iam:roles:statements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamRolesStatementsCreate,
					&iamRolesStatementsUpdate,
					&iamRolesStatementsList,
					&iamRolesStatementsDelete,
				},
			},
			{
				Name:     "iam:service-accounts",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamServiceAccountsCreate,
					&iamServiceAccountsRetrieve,
					&iamServiceAccountsUpdate,
					&iamServiceAccountsList,
					&iamServiceAccountsDelete,
				},
			},
			{
				Name:     "iam:service-accounts:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamServiceAccountsActionsDisable,
					&iamServiceAccountsActionsEnable,
				},
			},
			{
				Name:     "iam:service-accounts:tokens",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamServiceAccountsTokensCreate,
					&iamServiceAccountsTokensRetrieve,
					&iamServiceAccountsTokensUpdate,
					&iamServiceAccountsTokensList,
					&iamServiceAccountsTokensDelete,
				},
			},
			{
				Name:     "iam:service-accounts:tokens:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamServiceAccountsTokensActionsActivate,
					&iamServiceAccountsTokensActionsDeactivate,
				},
			},
			{
				Name:     "iam:service-accounts:federated-credentials",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamServiceAccountsFederatedCredentialsCreate,
					&iamServiceAccountsFederatedCredentialsList,
					&iamServiceAccountsFederatedCredentialsDelete,
				},
			},
			{
				Name:     "iam:settings",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamSettingsList,
					&iamSettingsPatchAll,
				},
			},
			{
				Name:     "iam:settings:actions",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamSettingsActionsApplyTemplate,
				},
			},
			{
				Name:     "iam:guardrail",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamGuardrailDeleteAll,
				},
			},
			{
				Name:     "iam:guardrail:statements",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&iamGuardrailStatementsCreate,
					&iamGuardrailStatementsUpdate,
					&iamGuardrailStatementsList,
					&iamGuardrailStatementsDelete,
				},
			},
			{
				Name:     "stt-integrations",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&sttIntegrationsCreate,
					&sttIntegrationsRetrieve,
					&sttIntegrationsUpdate,
					&sttIntegrationsList,
					&sttIntegrationsDelete,
					&sttIntegrationsDisable,
					&sttIntegrationsEnable,
					&sttIntegrationsReplace,
					&sttIntegrationsRetrieveDiscoverable,
				},
			},
			{
				Name:     "audio-watermark-detections",
				Category: "API RESOURCE",
				Suggest:  true,
				Commands: []*cli.Command{
					&audioWatermarkDetectionsCreate,
				},
			},
			{
				Name:            "@manpages",
				Usage:           "Generate documentation for 'man'",
				UsageText:       "telnyx @manpages [-o telnyx.1] [--gzip]",
				Hidden:          true,
				Action:          generateManpages,
				HideHelpCommand: true,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Usage:   "write manpages to the given folder",
						Value:   "man",
					},
					&cli.BoolFlag{
						Name:    "gzip",
						Aliases: []string{"z"},
						Usage:   "output gzipped manpage files to .gz",
						Value:   true,
					},
					&cli.BoolFlag{
						Name:    "text",
						Aliases: []string{"z"},
						Usage:   "output uncompressed text files",
						Value:   false,
					},
				},
			},
			{
				Name:            "__complete",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.ExecuteShellCompletion,
			},
			{
				Name:            "@completion",
				Hidden:          true,
				HideHelpCommand: true,
				Action:          autocomplete.OutputCompletionScript,
			},
		},
		HideHelpCommand: true,
	}
}

func generateManpages(ctx context.Context, c *cli.Command) error {
	manpage, err := docs.ToManWithSection(Command, 1)
	if err != nil {
		return err
	}
	dir := c.String("output")
	err = os.MkdirAll(filepath.Join(dir, "man1"), 0755)
	if err != nil {
		// handle error
	}
	if c.Bool("text") {
		file, err := os.Create(filepath.Join(dir, "man1", "telnyx.1"))
		if err != nil {
			return err
		}
		defer file.Close()
		if _, err := file.WriteString(manpage); err != nil {
			return err
		}
	}
	if c.Bool("gzip") {
		file, err := os.Create(filepath.Join(dir, "man1", "telnyx.1.gz"))
		if err != nil {
			return err
		}
		defer file.Close()
		gzWriter := gzip.NewWriter(file)
		defer gzWriter.Close()
		_, err = gzWriter.Write([]byte(manpage))
		if err != nil {
			return err
		}
	}
	fmt.Printf("Wrote manpages to %s\n", dir)
	return nil
}
