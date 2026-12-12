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

var conferencesActionsUpdate = cli.Command{
	Name:        "update",
	Usage:       "Update conference participant supervisor_role",
	Description: "Update conference participant supervisor_role",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "call-control-id",
			Usage:    "Unique identifier and token for controlling the call",
			Required: true,
			BodyPath: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "supervisor-role",
			Usage:    `Sets the participant as a supervisor for the conference. A conference can have multiple supervisors. "barge" means the supervisor enters the conference as a normal participant. This is the same as "none". "monitor" means the supervisor is muted but can hear all participants. "whisper" means that only the specified "whisper_call_control_ids" can hear the supervisor. Defaults to "none".`,
			Required: true,
			BodyPath: "supervisor_role",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid execution of duplicate commands. Telnyx will ignore subsequent commands with the same `command_id` as one that has already been executed.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
		&requestflag.Flag[[]string]{
			Name:     "whisper-call-control-id",
			Usage:    "Array of unique call_control_ids the supervisor can whisper to. If none provided, the supervisor will join the conference as a monitoring participant only.",
			BodyPath: "whisper_call_control_ids",
		},
	},
	Action:          handleConferencesActionsUpdate,
	HideHelpCommand: true,
}

var conferencesActionsEndConference = cli.Command{
	Name:        "end-conference",
	Usage:       "End a conference and terminate all active participants.",
	Description: "End a conference and terminate all active participants.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same conference.",
			BodyPath: "command_id",
		},
	},
	Action:          handleConferencesActionsEndConference,
	HideHelpCommand: true,
}

var conferencesActionsGatherDtmfAudio = cli.Command{
	Name:        "gather-dtmf-audio",
	Usage:       "Play an audio file to a specific conference participant and gather DTMF input.",
	Description: "Play an audio file to a specific conference participant and gather DTMF input.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "call-control-id",
			Usage:    "Unique identifier and token for controlling the call leg that will receive the gather prompt.",
			Required: true,
			BodyPath: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "audio-url",
			Usage:    "The URL of the audio file to play as the gather prompt. Must be WAV or MP3 format.",
			BodyPath: "audio_url",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. Must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "gather-id",
			Usage:    "Identifier for this gather command. Will be included in the gather ended webhook. Maximum 100 characters.",
			BodyPath: "gather_id",
		},
		&requestflag.Flag[int64]{
			Name:     "initial-timeout-millis",
			Usage:    "Duration in milliseconds to wait for the first digit before timing out.",
			BodyPath: "initial_timeout_millis",
		},
		&requestflag.Flag[int64]{
			Name:     "inter-digit-timeout-millis",
			Usage:    "Duration in milliseconds to wait between digits.",
			Default:  5000,
			BodyPath: "inter_digit_timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "invalid-audio-url",
			Usage:    "URL of audio file to play when invalid input is received.",
			BodyPath: "invalid_audio_url",
		},
		&requestflag.Flag[string]{
			Name:     "invalid-media-name",
			Usage:    "Name of media file to play when invalid input is received.",
			BodyPath: "invalid_media_name",
		},
		&requestflag.Flag[int64]{
			Name:     "maximum-digits",
			Usage:    "Maximum number of digits to gather.",
			Default:  128,
			BodyPath: "maximum_digits",
		},
		&requestflag.Flag[int64]{
			Name:     "maximum-tries",
			Usage:    "Maximum number of times to play the prompt if no input is received.",
			Default:  3,
			BodyPath: "maximum_tries",
		},
		&requestflag.Flag[string]{
			Name:     "media-name",
			Usage:    "The name of the media file uploaded to the Media Storage API to play as the gather prompt.",
			BodyPath: "media_name",
		},
		&requestflag.Flag[int64]{
			Name:     "minimum-digits",
			Usage:    "Minimum number of digits to gather.",
			Default:  1,
			BodyPath: "minimum_digits",
		},
		&requestflag.Flag[bool]{
			Name:     "stop-playback-on-dtmf",
			Usage:    "Whether to stop the audio playback when a DTMF digit is received.",
			Default:  true,
			BodyPath: "stop_playback_on_dtmf",
		},
		&requestflag.Flag[string]{
			Name:     "terminating-digit",
			Usage:    "Digit that terminates gathering. Set to an empty string to disable the terminating digit entirely, so that a digit such as `#` can be collected as input per `valid_digits`.",
			Default:  "#",
			BodyPath: "terminating_digit",
		},
		&requestflag.Flag[int64]{
			Name:     "timeout-millis",
			Usage:    "Duration in milliseconds to wait for input before timing out.",
			Default:  60000,
			BodyPath: "timeout_millis",
		},
		&requestflag.Flag[string]{
			Name:     "valid-digits",
			Usage:    "Digits that are valid for gathering. All other digits will be ignored.",
			Default:  "0123456789#*",
			BodyPath: "valid_digits",
		},
	},
	Action:          handleConferencesActionsGatherDtmfAudio,
	HideHelpCommand: true,
}

var conferencesActionsHold = cli.Command{
	Name:        "hold",
	Usage:       "Hold a list of participants in a conference call",
	Description: "Hold a list of participants in a conference call",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "audio-url",
			Usage:    "The URL of a file to be played to the participants when they are put on hold. media_name and audio_url cannot be used together in one request.",
			BodyPath: "audio_url",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "List of unique identifiers and tokens for controlling the call. When empty all participants will be placed on hold.",
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[string]{
			Name:     "media-name",
			Usage:    "The media_name of a file to be played to the participants when they are put on hold. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file.",
			BodyPath: "media_name",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsHold,
	HideHelpCommand: true,
}

var conferencesActionsJoin = cli.Command{
	Name:        "join",
	Usage:       "Join an existing call leg to a conference. Issue the Join Conference command\nwith the conference ID in the path and the `call_control_id` of the leg you wish\nto join to the conference as an attribute. The conference can have up to a\ncertain amount of active participants, as set by the `max_participants`\nparameter in conference creation request.",
	Description: "Join an existing call leg to a conference. Issue the Join Conference command\nwith the conference ID in the path and the `call_control_id` of the leg you wish\nto join to the conference as an attribute. The conference can have up to a\ncertain amount of active participants, as set by the `max_participants`\nparameter in conference creation request.\n\n**Expected Webhooks:**\n\n- `conference.participant.joined`\n- `conference.participant.left`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "call-control-id",
			Usage:    "Unique identifier and token for controlling the call",
			Required: true,
			BodyPath: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "beep-enabled",
			Usage:    "Whether a beep sound should be played when the participant joins and/or leaves the conference. Can be used to override the conference-level setting.",
			BodyPath: "beep_enabled",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string. Please note that the client_state will be updated for the participient call leg and the change will not affect conferencing webhooks unless the participient is the owner of the conference.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid execution of duplicate commands. Telnyx will ignore subsequent commands with the same `command_id` as one that has already been executed.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[bool]{
			Name:     "end-conference-on-exit",
			Usage:    `Whether the conference should end and all remaining participants be hung up after the participant leaves the conference. Defaults to "false".`,
			BodyPath: "end_conference_on_exit",
		},
		&requestflag.Flag[bool]{
			Name:     "hold",
			Usage:    `Whether the participant should be put on hold immediately after joining the conference. Defaults to "false".`,
			BodyPath: "hold",
		},
		&requestflag.Flag[string]{
			Name:     "hold-audio-url",
			Usage:    `The URL of a file to be played to the participant when they are put on hold after joining the conference. hold_media_name and hold_audio_url cannot be used together in one request. Takes effect only when "start_conference_on_create" is set to "false". This property takes effect only if "hold" is set to "true".`,
			BodyPath: "hold_audio_url",
		},
		&requestflag.Flag[string]{
			Name:     "hold-media-name",
			Usage:    `The media_name of a file to be played to the participant when they are put on hold after joining the conference. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file. Takes effect only when "start_conference_on_create" is set to "false". This property takes effect only if "hold" is set to "true".`,
			BodyPath: "hold_media_name",
		},
		&requestflag.Flag[bool]{
			Name:     "mute",
			Usage:    `Whether the participant should be muted immediately after joining the conference. Defaults to "false".`,
			BodyPath: "mute",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
		&requestflag.Flag[bool]{
			Name:     "soft-end-conference-on-exit",
			Usage:    `Whether the conference should end after the participant leaves the conference. NOTE this doesn't hang up the other participants. Defaults to "false".`,
			BodyPath: "soft_end_conference_on_exit",
		},
		&requestflag.Flag[bool]{
			Name:     "start-conference-on-enter",
			Usage:    `Whether the conference should be started after the participant joins the conference. Defaults to "false".`,
			BodyPath: "start_conference_on_enter",
		},
		&requestflag.Flag[string]{
			Name:     "supervisor-role",
			Usage:    `Sets the joining participant as a supervisor for the conference. A conference can have multiple supervisors. "barge" means the supervisor enters the conference as a normal participant. This is the same as "none". "monitor" means the supervisor is muted but can hear all participants. "whisper" means that only the specified "whisper_call_control_ids" can hear the supervisor. Defaults to "none".`,
			BodyPath: "supervisor_role",
		},
		&requestflag.Flag[[]string]{
			Name:     "whisper-call-control-id",
			Usage:    "Array of unique call_control_ids the joining supervisor can whisper to. If none provided, the supervisor will join the conference as a monitoring participant only.",
			BodyPath: "whisper_call_control_ids",
		},
	},
	Action:          handleConferencesActionsJoin,
	HideHelpCommand: true,
}

var conferencesActionsLeave = cli.Command{
	Name:        "leave",
	Usage:       "Removes a call leg from a conference and moves it back to parked state.",
	Description: "Removes a call leg from a conference and moves it back to parked state.\n\n**Expected Webhooks:**\n\n- `conference.participant.left`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "call-control-id",
			Usage:    "Unique identifier and token for controlling the call",
			Required: true,
			BodyPath: "call_control_id",
		},
		&requestflag.Flag[string]{
			Name:     "beep-enabled",
			Usage:    "Whether a beep sound should be played when the participant leaves the conference. Can be used to override the conference-level setting.",
			BodyPath: "beep_enabled",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid execution of duplicate commands. Telnyx will ignore subsequent commands with the same `command_id` as one that has already been executed.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsLeave,
	HideHelpCommand: true,
}

var conferencesActionsMute = cli.Command{
	Name:        "mute",
	Usage:       "Mute a list of participants in a conference call",
	Description: "Mute a list of participants in a conference call",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "Array of unique identifiers and tokens for controlling the call. When empty all participants will be muted.",
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsMute,
	HideHelpCommand: true,
}

var conferencesActionsPlay = cli.Command{
	Name:        "play",
	Usage:       "Play audio to all or some participants on a conference call.",
	Description: "Play audio to all or some participants on a conference call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "audio-url",
			Usage:    "The URL of a file to be played back in the conference. media_name and audio_url cannot be used together in one request.",
			BodyPath: "audio_url",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "List of call control ids identifying participants the audio file should be played to. If not given, the audio file will be played to the entire conference.",
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[any]{
			Name:     "loop",
			BodyPath: "loop",
		},
		&requestflag.Flag[string]{
			Name:     "media-name",
			Usage:    "The media_name of a file to be played back in the conference. The media_name must point to a file previously uploaded to api.telnyx.com/v2/media by the same user/organization. The file must either be a WAV or MP3 file.",
			BodyPath: "media_name",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsPlay,
	HideHelpCommand: true,
}

var conferencesActionsRecordPause = cli.Command{
	Name:        "record-pause",
	Usage:       "Pauses the active recording of the specified conference. Resume it later with\nthe record_resume action.",
	Description: "Pauses the active recording of the specified conference. Resume it later with\nthe record_resume action.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "recording-id",
			Usage:    "Use this field to pause specific recording.",
			BodyPath: "recording_id",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsRecordPause,
	HideHelpCommand: true,
}

var conferencesActionsRecordResume = cli.Command{
	Name:        "record-resume",
	Usage:       "Resumes a previously paused recording of the specified conference, continuing\ncapture from the point it was paused.",
	Description: "Resumes a previously paused recording of the specified conference, continuing\ncapture from the point it was paused.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "recording-id",
			Usage:    "Use this field to resume specific recording.",
			BodyPath: "recording_id",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsRecordResume,
	HideHelpCommand: true,
}

var conferencesActionsRecordStart = cli.Command{
	Name:        "record-start",
	Usage:       "Start recording the conference. Recording will stop on conference end, or via\nthe Stop Recording command.",
	Description: "Start recording the conference. Recording will stop on conference end, or via\nthe Stop Recording command.\n\n**Expected Webhooks:**\n\n- `conference.recording.saved`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "format",
			Usage:    "The audio file format used when storing the conference recording. Can be either `mp3` or `wav`.",
			Required: true,
			BodyPath: "format",
		},
		&requestflag.Flag[string]{
			Name:     "channels",
			Usage:    "When `dual`, final audio file will be stereo recorded with the conference creator on the first channel, and the rest on the second channel.",
			Default:  "single",
			BodyPath: "channels",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `conference_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "custom-file-name",
			Usage:    "The custom recording file name to be used instead of the default `call_leg_id`. Telnyx will still add a Unix timestamp suffix.",
			BodyPath: "custom_file_name",
		},
		&requestflag.Flag[bool]{
			Name:     "play-beep",
			Usage:    "If enabled, a beep sound will be played at the start of a recording.",
			BodyPath: "play_beep",
		},
		&requestflag.Flag[[]string]{
			Name:     "redaction",
			Usage:    "Silences spoken details of the given kinds in the recording: `pci` (card number, expiry date, security code), `pii` (personal details such as names, phone numbers, addresses and other identifying numbers) and `phi` (health details such as medications, doses and conditions). Redaction works on English speech only. Redacted recordings are charged at the Deepgram speech-to-text rate.",
			BodyPath: "redaction",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
		&requestflag.Flag[string]{
			Name:     "trim",
			Usage:    "When set to `trim-silence`, silence will be removed from the beginning and end of the recording.",
			BodyPath: "trim",
		},
	},
	Action:          handleConferencesActionsRecordStart,
	HideHelpCommand: true,
}

var conferencesActionsRecordStop = cli.Command{
	Name:        "record-stop",
	Usage:       "Stop recording the conference.",
	Description: "Stop recording the conference.\n\n**Expected Webhooks:**\n\n- `conference.recording.saved`",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. It must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid duplicate commands. Telnyx will ignore any command with the same `command_id` for the same `call_control_id`.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "recording-id",
			Usage:    "Uniquely identifies the resource.",
			BodyPath: "recording_id",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsRecordStop,
	HideHelpCommand: true,
}

var conferencesActionsSendDtmf = cli.Command{
	Name:        "send-dtmf",
	Usage:       "Send DTMF tones to one or more conference participants.",
	Description: "Send DTMF tones to one or more conference participants.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "digits",
			Usage:    "DTMF digits to send. Valid characters: 0-9, A-D, *, #, w (0.5s pause), W (1s pause).",
			Required: true,
			BodyPath: "digits",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "Array of participant call control IDs to send DTMF to. When empty, DTMF will be sent to all participants.",
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[string]{
			Name:     "client-state",
			Usage:    "Use this field to add state to every subsequent webhook. Must be a valid Base-64 encoded string.",
			BodyPath: "client_state",
		},
		&requestflag.Flag[int64]{
			Name:     "duration-millis",
			Usage:    "Duration of each DTMF digit in milliseconds.",
			Default:  250,
			BodyPath: "duration_millis",
		},
	},
	Action:          handleConferencesActionsSendDtmf,
	HideHelpCommand: true,
}

var conferencesActionsSpeak = cli.Command{
	Name:        "speak",
	Usage:       "Convert text to speech and play it to all or some participants.",
	Description: "Convert text to speech and play it to all or some participants.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[string]{
			Name:     "payload",
			Usage:    "The text or SSML to be converted into speech. There is a 3,000 character limit.",
			Required: true,
			BodyPath: "payload",
		},
		&requestflag.Flag[string]{
			Name:     "voice",
			Usage:    "Specifies the voice used in speech synthesis.\n\n- Define voices using the format `<Provider>.<Model>.<VoiceId>`. Specifying only the provider will give default values for voice_id and model_id.\n\n **Supported Providers:**\n- **AWS:** Use `AWS.Polly.<VoiceId>` (e.g., `AWS.Polly.Joanna`). For neural voices, which provide more realistic, human-like speech, append `-Neural` to the `VoiceId` (e.g., `AWS.Polly.Joanna-Neural`). Check the [available voices](https://docs.aws.amazon.com/polly/latest/dg/available-voices.html) for compatibility.\n- **Azure:** Use `Azure.<VoiceId>` (e.g., `Azure.en-CA-ClaraNeural`, `Azure.en-US-BrianMultilingualNeural`, `Azure.en-US-Ava:DragonHDLatestNeural`). For a complete list of voices, go to [Azure Voice Gallery](https://speech.microsoft.com/portal/voicegallery). Use `voice_settings` to configure custom deployments, regions, or API keys.\n- **ElevenLabs:** Use `ElevenLabs.<ModelId>.<VoiceId>` (e.g., `ElevenLabs.eleven_multilingual_v2.21m00Tcm4TlvDq8ikWAM`). The `ModelId` part is optional. To use ElevenLabs, you must provide your ElevenLabs API key as an integration identifier secret in `\"voice_settings\": {\"api_key_ref\": \"<secret_identifier>\"}`. See [integration secrets documentation](https://developers.telnyx.com/api/secrets-manager/integration-secrets/create-integration-secret) for details. Check [available voices](https://elevenlabs.io/docs/api-reference/get-voices).\n- **Telnyx:** Use `Telnyx.<model_id>.<voice_id>` (e.g., `Telnyx.KokoroTTS.af`). Use `voice_settings` to configure voice_speed and other synthesis parameters. `Bayan` provides Arabic (multiple dialects) and English voices (e.g., `Telnyx.Bayan.Ahmed`, `Telnyx.Bayan.Amanda`). `Sukhan` provides Urdu voices (e.g., `Telnyx.Sukhan.urdu-professor`); `voice_speed` is not supported.\n- **Minimax:** Use `Minimax.<ModelId>.<VoiceId>` (e.g., `Minimax.speech-02-hd.Wise_Woman`). Supported models: `speech-02-turbo`, `speech-02-hd`, `speech-2.6-turbo`, `speech-2.8-turbo`. Use `voice_settings` to configure speed, volume, pitch, and language_boost.\n- **Resemble:** Use `Resemble.<ModelId>.<VoiceId>` (e.g., `Resemble.Turbo.Aaron_en-US`). Supported models: `Pro`, `Turbo`, `Urdu`. `<VoiceId>` is a stock voice name or the ID of a Resemble voice clone. Use `voice_settings` to configure precision, sample_rate, and format.\n- **Inworld:** Use `Inworld.<ModelId>.<VoiceId>` (e.g., `Inworld.Mini.Loretta`, `Inworld.Max.Oliver`, `Inworld.TTS2.Loretta`). Supported models: `Mini`, `Max`, `TTS2`. Use `voice_settings` to configure `delivery_mode` (`STABLE`, `BALANCED`, `CREATIVE`), supported by `TTS2` only.\n- **Fish Audio:** Use `FishAudio.<ModelId>.<VoiceId>` (e.g., `FishAudio.s2.1-pro.<reference_id>`). Supported models: `s3-pro`, `s2.1-pro`, `s2-pro`. `VoiceId` is a Fish Voice-Library reference ID.\n- **Soniox:** Use `Soniox.<ModelId>.<VoiceId>` (e.g., `Soniox.tts-rt-v2.Emma`). Supported model: `tts-rt-v2`. Browse the catalog via the [Voices API](https://developers.telnyx.com/api-reference/text-to-speech-commands/list-available-voices). Every voice speaks all supported languages; set `language` to the two-letter ISO 639-1 code of the text, for example `it`. SSML is not supported. Use `voice_settings` to configure `speed` (0.7 to 1.3) and `reduce_silence`.\n- **xAI:** Use `xAI.<VoiceId>` (e.g., `xAI.eve`). Available voices: `eve`, `ara`, `rex`, `sal`, `leo`.\n- **Humain:** Use `Humain.<VoiceId>` (e.g., `Humain.sara-ar`). Available voices: `sara-en`, `abdulaziz-en`, `sara-ar`, `abdulaziz-ar`, `nourah-ar`, `abdullah-ar`. Native Arabic (Saudi dialect) and English voices only — no `ModelId` segment.\n\nFor service_level basic, you may define the gender of the speaker (male or female).",
			Required: true,
			BodyPath: "voice",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "Call Control IDs of participants who will hear the spoken text. When empty all participants will hear the spoken text.",
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[string]{
			Name:     "command-id",
			Usage:    "Use this field to avoid execution of duplicate commands. Telnyx will ignore subsequent commands with the same `command_id` as one that has already been executed.",
			BodyPath: "command_id",
		},
		&requestflag.Flag[string]{
			Name:     "language",
			Usage:    "The language you want spoken. This parameter is ignored when a `Polly.*` voice is specified.",
			BodyPath: "language",
		},
		&requestflag.Flag[string]{
			Name:     "payload-type",
			Usage:    "The type of the provided payload. The payload can either be plain text, or Speech Synthesis Markup Language (SSML).",
			Default:  "text",
			BodyPath: "payload_type",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "voice-settings",
			Usage:    "The settings associated with the voice selected",
			BodyPath: "voice_settings",
		},
	},
	Action:          handleConferencesActionsSpeak,
	HideHelpCommand: true,
}

var conferencesActionsStop = cli.Command{
	Name:        "stop",
	Usage:       "Stop audio being played to all or some participants on a conference call.",
	Description: "Stop audio being played to all or some participants on a conference call.",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "List of call control ids identifying participants the audio file should stop be played to. If not given, the audio will be stoped to the entire conference.",
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsStop,
	HideHelpCommand: true,
}

var conferencesActionsUnhold = cli.Command{
	Name:        "unhold",
	Usage:       "Unhold a list of participants in a conference call",
	Description: "Unhold a list of participants in a conference call",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "List of unique identifiers and tokens for controlling the call. Enter each call control ID to be unheld.",
			Required: true,
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsUnhold,
	HideHelpCommand: true,
}

var conferencesActionsUnmute = cli.Command{
	Name:        "unmute",
	Usage:       "Unmute a list of participants in a conference call",
	Description: "Unmute a list of participants in a conference call",
	Suggest:     true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "id",
			Required:  true,
			PathParam: "id",
		},
		&requestflag.Flag[[]string]{
			Name:     "call-control-id",
			Usage:    "List of unique identifiers and tokens for controlling the call. Enter each call control ID to be unmuted. When empty all participants will be unmuted.",
			BodyPath: "call_control_ids",
		},
		&requestflag.Flag[string]{
			Name:     "region",
			Usage:    "Region where the conference data is located. Defaults to the region defined in user's data locality settings (Europe or US).",
			BodyPath: "region",
		},
	},
	Action:          handleConferencesActionsUnmute,
	HideHelpCommand: true,
}

func handleConferencesActionsUpdate(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Update(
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
		Title:          "conferences:actions update",
		Transform:      transform,
	})
}

func handleConferencesActionsEndConference(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionEndConferenceParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.EndConference(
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
		Title:          "conferences:actions end-conference",
		Transform:      transform,
	})
}

func handleConferencesActionsGatherDtmfAudio(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionGatherDtmfAudioParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.GatherDtmfAudio(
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
		Title:          "conferences:actions gather-dtmf-audio",
		Transform:      transform,
	})
}

func handleConferencesActionsHold(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionHoldParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Hold(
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
		Title:          "conferences:actions hold",
		Transform:      transform,
	})
}

func handleConferencesActionsJoin(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionJoinParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Join(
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
		Title:          "conferences:actions join",
		Transform:      transform,
	})
}

func handleConferencesActionsLeave(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionLeaveParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Leave(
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
		Title:          "conferences:actions leave",
		Transform:      transform,
	})
}

func handleConferencesActionsMute(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionMuteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Mute(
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
		Title:          "conferences:actions mute",
		Transform:      transform,
	})
}

func handleConferencesActionsPlay(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionPlayParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Play(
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
		Title:          "conferences:actions play",
		Transform:      transform,
	})
}

func handleConferencesActionsRecordPause(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionRecordPauseParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.RecordPause(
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
		Title:          "conferences:actions record-pause",
		Transform:      transform,
	})
}

func handleConferencesActionsRecordResume(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionRecordResumeParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.RecordResume(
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
		Title:          "conferences:actions record-resume",
		Transform:      transform,
	})
}

func handleConferencesActionsRecordStart(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionRecordStartParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.RecordStart(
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
		Title:          "conferences:actions record-start",
		Transform:      transform,
	})
}

func handleConferencesActionsRecordStop(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionRecordStopParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.RecordStop(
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
		Title:          "conferences:actions record-stop",
		Transform:      transform,
	})
}

func handleConferencesActionsSendDtmf(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionSendDtmfParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.SendDtmf(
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
		Title:          "conferences:actions send-dtmf",
		Transform:      transform,
	})
}

func handleConferencesActionsSpeak(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionSpeakParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Speak(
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
		Title:          "conferences:actions speak",
		Transform:      transform,
	})
}

func handleConferencesActionsStop(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionStopParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Stop(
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
		Title:          "conferences:actions stop",
		Transform:      transform,
	})
}

func handleConferencesActionsUnhold(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionUnholdParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Unhold(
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
		Title:          "conferences:actions unhold",
		Transform:      transform,
	})
}

func handleConferencesActionsUnmute(ctx context.Context, cmd *cli.Command) error {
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

	params := telnyx.ConferenceActionUnmuteParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Conferences.Actions.Unmute(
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
		Title:          "conferences:actions unmute",
		Transform:      transform,
	})
}
