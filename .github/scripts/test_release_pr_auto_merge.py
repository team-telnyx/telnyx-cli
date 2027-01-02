#!/usr/bin/env python3
# pyright: basic
"""Behavior tests for the trusted release-PR auto-merge gate."""

from __future__ import annotations

import copy
import json
import os
import subprocess
import tempfile
import textwrap
import time
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import re
import unittest
import dataclasses
from unittest import mock

from release_pr_auto_merge import (
    ChecksPending,
    GateError,
    GateConfig,
    GitHubClient,
    ReleasePRAutoMergeGate,
)

HEAD = "1" * 40
BASE = "2" * 40
NEXT = "3" * 40
STAGING = "4" * 40
CONFIG = "5" * 40
MERGE = "6" * 40


class FixtureClient:
    def __init__(self) -> None:
        self.merge_calls = []
        self.snapshot = self.good_snapshot()
        self.merge_result = {
            "state": "closed",
            "merged_at": "2026-08-16T00:20:00Z",
            "merge_commit_sha": MERGE,
        }

    @staticmethod
    def good_snapshot():
        checks = []
        for name, app in {
            "build": "github-actions",
            "lint": "github-actions",
            "test": "github-actions",
            "protected-paths": "github-actions",
            "release doctor": "github-actions",
            "Analyze (actions)": "github-actions",
            "Analyze (python)": "github-actions",
            "CodeQL": "github-advanced-security",
        }.items():
            checks.append(
                {
                    "name": name,
                    "head_sha": HEAD,
                    "status": "completed",
                    "conclusion": "success",
                    "app": {"slug": app},
                    "completed_at": "2026-08-16T00:10:00Z",
                    "id": len(checks) + 1,
                }
            )
        return {
            "repository": "team-telnyx/telnyx-python",
            "default_branch": "master",
            "default_sha": BASE,
            "next_sha": NEXT,
            "pr": {
                "number": 415,
                "state": "open",
                "draft": False,
                "title": "release: 4.174.0",
                "user": {"login": "ankitTelnyx", "id": 253082483},
                "labels": [{"name": "autorelease: pending"}],
                "base": {"ref": "master", "sha": BASE},
                "head": {
                    "ref": "release-please--branches--master--changes--next",
                    "sha": HEAD,
                    "repo": {"full_name": "team-telnyx/telnyx-python"},
                },
                "commits": 1,
            },
            "head_commit": {"sha": HEAD, "parents": [{"sha": BASE}]},
            "head_tree": {
                "src/telnyx/client.py": ("100644", "blob", "a" * 40),
                "CHANGELOG.md": ("100644", "blob", "b" * 40),
            },
            "next_tree": {
                "src/telnyx/client.py": ("100644", "blob", "a" * 40),
                "CHANGELOG.md": ("100644", "blob", "c" * 40),
            },
            "version_file_contents": {
                "pyproject.toml": {
                    "head": 'version = "4.174.0"\n',
                    "next": 'version = "4.173.0"\n',
                }
            },
            "promotion": {
                "sha": NEXT,
                "subject": "feat: promote from staging %s" % STAGING,
                "body": "Release-As: 4.174.0\n",
                "staging_sha": STAGING,
                "reachable_from_next": True,
            },
            "staging_prs": [
                {
                    "state": "closed",
                    "merged_at": "2026-08-16T00:00:00Z",
                    "merge_commit_sha": STAGING,
                    "user": {"login": "ankitTelnyx", "id": 253082483},
                    "base": {"ref": "main"},
                    "head": {
                        "ref": "stlc/generate",
                        "repo": {"full_name": "team-telnyx/telnyx-python-staging"},
                    },
                    "body": (
                        "Generated from "
                        "https://github.com/team-telnyx/telnyx-sdk-config/commit/%s" % CONFIG
                    ),
                }
            ],
            "resolved_config_sha": CONFIG,
            "required_contexts": ["build", "lint", "test", "protected-paths"],
            "checks": checks,
        }

    def read_snapshot(self, _pr_number):
        return copy.deepcopy(self.snapshot)

    def merge(self, pr_number, expected_head, commit_title):
        self.merge_calls.append((pr_number, expected_head, commit_title))

    def read_merge_result(self, _pr_number):
        return copy.deepcopy(self.merge_result)


class SequenceClient(FixtureClient):
    def __init__(self, snapshots):
        super().__init__()
        self.snapshots = [copy.deepcopy(item) for item in snapshots]

    def read_snapshot(self, _pr_number):
        if len(self.snapshots) > 1:
            return self.snapshots.pop(0)
        return copy.deepcopy(self.snapshots[0])


class ReleasePRAutoMergeGateTests(unittest.TestCase):
    def gate(self, client, attempts=1, sleeps=None):
        config = dataclasses.replace(
            GateConfig.python(), max_poll_attempts=attempts, poll_seconds=0
        )
        return ReleasePRAutoMergeGate(
            config=config,
            client=client,
            sleep=(lambda seconds: sleeps.append(seconds)) if sleeps is not None else (lambda _: None),
        )

    def assert_blocked(self, client, message=""):
        with self.assertRaisesRegex(GateError, message or ".+"):
            self.gate(client).run(415, HEAD, True)
        self.assertEqual(client.merge_calls, [])

    @mock.patch.dict("os.environ", SDK_DELIVERY_APP_ID="42", SDK_DELIVERY_APP_SLUG="delivery",
                     SDK_DELIVERY_APP_ACTOR_ID="12345")
    def test_delivery_app_requires_exact_identity_throughout_provenance(self):
        client = FixtureClient()
        self.assert_blocked(client, "wrong PR author")
        snapshot = client.snapshot
        snapshot["generated_staging_prs"] = copy.deepcopy(snapshot["staging_prs"])
        authors = [snapshot["pr"], snapshot["staging_prs"][0], snapshot["generated_staging_prs"][0]]
        for pr in authors:
            pr["user"] = {"login": "delivery[bot]", "id": 12345}
        self.assertEqual(self.gate(client).run(415, HEAD, True)["status"], "ready")
        for pr in authors:
            for change in ({"login": "other[bot]"}, {"id": 42}, {"id": "12345"}):
                with mock.patch.dict(pr["user"], change):
                    self.assert_blocked(client)
        with mock.patch.dict("os.environ", SDK_DELIVERY_APP_ACTOR_ID=""):
            self.assert_blocked(client, "invalid delivery App identity")
        with mock.patch.dict("os.environ", SDK_DELIVERY_APP_ID=""):
            self.assert_blocked(client, "wrong PR author")

    def test_fully_attested_exact_head_is_ready_without_merging_in_dry_run(self):
        client = FixtureClient()
        result = self.gate(client).run(415, HEAD, True)
        self.assertEqual(result, {"status": "ready", "head_sha": HEAD, "dry_run": True})
        self.assertEqual(client.merge_calls, [])

    def test_config_inventory_contains_exactly_the_six_non_java_sdk_repositories(self):
        expected = {
            "team-telnyx/telnyx-python": ("master", "team-telnyx/telnyx-python-staging"),
            "team-telnyx/telnyx-ruby": ("master", "team-telnyx/telnyx-ruby-staging"),
            "team-telnyx/telnyx-go": ("main", "team-telnyx/telnyx-go-staging"),
            "team-telnyx/telnyx-node": ("master", "team-telnyx/telnyx-typescript-staging"),
            "team-telnyx/telnyx-php": ("master", "team-telnyx/telnyx-php-staging"),
            "team-telnyx/telnyx-cli": ("main", "team-telnyx/telnyx-cli-staging"),
            "team-telnyx/telnyx-java": ("master", "team-telnyx/telnyx-java-staging"),
        }
        for repository, values in expected.items():
            with self.subTest(repository=repository):
                config = GateConfig.for_repository(repository)
                self.assertEqual((config.default_branch, config.staging_repository), values)

    def test_promotion_must_be_reachable_from_current_next(self):
        client = FixtureClient()
        client.snapshot["promotion"]["reachable_from_next"] = False
        self.assert_blocked(client, "reachable.*next")

    def test_short_staging_reference_in_promotion_resolves_to_full_immutable_sha(self):
        client = FixtureClient()
        client.snapshot["promotion"]["subject"] = "feat: promote from staging %s" % STAGING[:7]

        result = self.gate(client).run(415, HEAD, True)

        self.assertEqual(result["status"], "ready")

    def test_maintenance_staging_pr_uses_latest_generated_ancestor_for_config_provenance(self):
        client = FixtureClient()
        generated = copy.deepcopy(client.snapshot["staging_prs"])
        client.snapshot["staging_prs"][0]["head"]["ref"] = "ci/preserve-production-policy"
        client.snapshot["generated_staging_prs"] = generated
        client.snapshot["generated_staging_reachable"] = True

        result = self.gate(client).run(415, HEAD, True)

        self.assertEqual(result["status"], "ready")

    def test_identity_contract_rejects_each_mismatch(self):
        mutations = {
            "wrong repository": lambda s: s.update(repository="team-telnyx/other"),
            "wrong author login": lambda s: s["pr"]["user"].update(login="human"),
            "wrong author ID": lambda s: s["pr"]["user"].update(id=1),
            "forked head": lambda s: s["pr"]["head"]["repo"].update(full_name="fork/repo"),
            "missing head repository": lambda s: s["pr"]["head"].update(repo=None),
            "wrong branch": lambda s: s["pr"]["head"].update(ref="feature/human"),
            "draft": lambda s: s["pr"].update(draft=True),
            "closed": lambda s: s["pr"].update(state="closed"),
            "missing label": lambda s: s["pr"].update(labels=[]),
            "malformed title": lambda s: s["pr"].update(title="release: v4.174"),
            "wrong base branch": lambda s: s["pr"]["base"].update(ref="next"),
            "stale base": lambda s: s["pr"]["base"].update(sha="7" * 40),
            "multiple commits": lambda s: s["pr"].update(commits=2),
            "wrong parent": lambda s: s["head_commit"]["parents"][0].update(sha="7" * 40),
        }
        for label, mutate in mutations.items():
            with self.subTest(label=label):
                client = FixtureClient()
                mutate(client.snapshot)
                self.assert_blocked(client)

    def test_expected_event_head_must_equal_current_pr_head(self):
        client = FixtureClient()
        with self.assertRaisesRegex(GateError, "stale PR head"):
            self.gate(client).run(415, "7" * 40, True)

    def test_non_release_tree_difference_blocks(self):
        client = FixtureClient()
        client.snapshot["head_tree"]["src/telnyx/client.py"] = (
            "100644", "blob", "7" * 40
        )
        self.assert_blocked(client, "non-release tree")

    def test_release_metadata_difference_is_allowed(self):
        client = FixtureClient()
        client.snapshot["head_tree"]["pyproject.toml"] = ("100644", "blob", "7" * 40)
        result = self.gate(client).run(415, HEAD, True)
        self.assertEqual(result["status"], "ready")

    def test_provenance_rejects_version_staging_shape_and_config_ambiguity(self):
        mutations = {
            "version": lambda s: s["promotion"].update(body="Release-As: 9.9.9\n"),
            "short staging SHA": lambda s: s["promotion"].update(staging_sha="1234"),
            "no staging PR": lambda s: s.update(staging_prs=[]),
            "multiple staging PRs": lambda s: s.update(staging_prs=s["staging_prs"] * 2),
            "wrong staging branch": lambda s: s["staging_prs"][0]["head"].update(ref="human"),
            "unmerged staging PR": lambda s: s["staging_prs"][0].update(merged_at=None),
            "multiple config URLs": lambda s: s["staging_prs"][0].update(
                body=s["staging_prs"][0]["body"] + "\n" + s["staging_prs"][0]["body"]
            ),
            "unresolved config": lambda s: s.update(resolved_config_sha="7" * 40),
        }
        for label, mutate in mutations.items():
            with self.subTest(label=label):
                client = FixtureClient()
                mutate(client.snapshot)
                self.assert_blocked(client)

    def test_missing_or_pending_required_check_times_out_fail_closed(self):
        for state in ("missing", "pending"):
            with self.subTest(state=state):
                client = FixtureClient()
                build = next(c for c in client.snapshot["checks"] if c["name"] == "build")
                if state == "missing":
                    client.snapshot["checks"].remove(build)
                else:
                    build.update(status="in_progress", conclusion=None)
                self.assert_blocked(client, "timed out")

    def test_provisional_codeql(self):
        config = GateConfig.for_repository("team-telnyx/telnyx-cli")
        gate = ReleasePRAutoMergeGate(config=config, client=mock.Mock(), sleep=lambda _: None)
        checks = {name: dict(name=name, app={"slug": app}, head_sha=HEAD,
                             status="completed", conclusion="success")
                  for name, app in config.expected_checks.items()}
        snapshot = dict(checks=list(checks.values()), required_contexts=[])
        report = checks["CodeQL"]
        analysis = checks["Analyze (go)"]
        report.update(conclusion="neutral")
        analysis.update(status="in_progress", conclusion=None)
        with self.assertRaises(ChecksPending):
            gate._attest_checks(snapshot, HEAD)
        with mock.patch.dict(report, conclusion="failure"):
            with self.assertRaisesRegex(GateError, "check failed: CodeQL"):
                gate._attest_checks(snapshot, HEAD)
        for change in (dict(head_sha="0" * 40), dict(app={"slug": "other"}),
                       dict(status="completed", conclusion="success")):
            with self.subTest(change=change), mock.patch.dict(analysis, change):
                with self.assertRaisesRegex(GateError, "check failed: CodeQL"):
                    gate._attest_checks(snapshot, HEAD)
        analysis.update(status="completed", conclusion="success")
        report.update(conclusion="success")
        gate._attest_checks(snapshot, HEAD)

    def test_failed_only_required_check_blocks(self):
        client = FixtureClient()
        build = next(c for c in client.snapshot["checks"] if c["name"] == "build")
        build.update(conclusion="failure")
        self.assert_blocked(client, "check failed: build")

    def test_successful_retry_supersedes_historical_failure_on_same_head(self):
        client = FixtureClient()
        failed = copy.deepcopy(next(c for c in client.snapshot["checks"] if c["name"] == "build"))
        failed.update(id=999, conclusion="cancelled", completed_at="2026-08-16T00:01:00Z")
        client.snapshot["checks"].append(failed)
        result = self.gate(client).run(415, HEAD, True)
        self.assertEqual(result["status"], "ready")

    def test_success_from_wrong_app_does_not_satisfy_check(self):
        client = FixtureClient()
        build = next(c for c in client.snapshot["checks"] if c["name"] == "build")
        build["app"]["slug"] = "untrusted-app"
        self.assert_blocked(client, "timed out")

    def test_live_ruleset_context_is_required_dynamically(self):
        client = FixtureClient()
        client.snapshot["required_contexts"].append("new-policy")
        self.assert_blocked(client, "timed out")

    def test_release_provenance_context_does_not_wait_on_itself(self):
        client = FixtureClient()
        client.snapshot["required_contexts"].append("release-provenance")
        result = self.gate(client).run(415, HEAD, True)
        self.assertEqual(result["status"], "ready")

    def test_one_shot_requires_exact_dry_run_and_does_not_poll(self):
        client = FixtureClient()
        client.snapshot['checks'] = []
        sleeps = []
        gate = self.gate(client, attempts=2, sleeps=sleeps)
        for head, dry in [(HEAD, False), (None, True)]:
            with self.assertRaises(GateError):
                gate.run(415, head, dry, once=True)
        with self.assertRaises(ChecksPending):
            gate.run(415, HEAD, True, once=True)
        self.assertEqual(sleeps, [])

    def test_once_cli_distinguishes_pending_from_failure(self):
        from release_pr_auto_merge import main
        client = FixtureClient()
        client.snapshot['checks'] = []
        args = ['--pr-number', '415', '--expected-head', HEAD, '--once', '--dry-run']
        with mock.patch.dict('os.environ', GH_TOKEN='fake', GITHUB_REPOSITORY='team-telnyx/telnyx-python'), mock.patch('release_pr_auto_merge.GitHubClient', return_value=client):
            self.assertEqual(main(args), 75)
            self.assertEqual(main(args[:-1]), 1)

    def test_readiness_trigger_allowlist(self):
        events = WORKFLOW.split("\non:\n", 1)[1].split("\npermissions:", 1)[0]
        self.assertCountEqual(
            re.findall(r"^  (\S.*)$", events, re.MULTILINE),
            ["pull_request_target:", "workflow_dispatch:"],
        )
        self.assertNotRegex(WORKFLOW, r"\b(?:schedule|cron|workflow_run|RUN_HEAD)\b")
        self.assertIn(
            "  pull_request_target:\n"
            "    branches: [main]\n"
            "    types: [opened, reopened, synchronize, ready_for_review]\n",
            events,
        )
        inputs = events.split("  workflow_dispatch:\n    inputs:\n", 1)[1]
        for name, kind in (("pr_number", "number"), ("expected_head", "string")):
            self.assertRegex(
                inputs,
                rf"(?m)^      {name}:\n(?:        description: .*\n)?"
                rf"        required: true\n        type: {kind}$",
            )

    def test_failure_after_pending_is_terminal(self):
        client = FixtureClient()
        for check in client.snapshot['checks']:
            if check['name'] == 'build':
                check.update(status='in_progress', conclusion=None)
            if check['name'] == 'test':
                check.update(conclusion='failure')
        with self.assertRaisesRegex(GateError, 'failed: test'):
            self.gate(client).run(415, HEAD, True, once=True)

    def test_skipped_required_check_can_become_successful_before_timeout(self):
        skipped = FixtureClient.good_snapshot()
        next(c for c in skipped["checks"] if c["name"] == "build").update(
            status="completed", conclusion="skipped"
        )
        ready = FixtureClient.good_snapshot()
        client = SequenceClient([skipped, ready, ready])
        sleeps = []
        result = self.gate(client, attempts=2, sleeps=sleeps).run(415, HEAD, True)
        self.assertEqual(result["status"], "ready")
        self.assertEqual(sleeps, [0])

    def test_skipped_only_required_check_times_out_fail_closed(self):
        client = FixtureClient()
        next(c for c in client.snapshot["checks"] if c["name"] == "build").update(
            status="completed", conclusion="skipped"
        )
        self.assert_blocked(client, "timed out")

    def test_pending_check_can_become_successful_before_timeout(self):
        pending = FixtureClient.good_snapshot()
        next(c for c in pending["checks"] if c["name"] == "build").update(
            status="in_progress", conclusion=None
        )
        ready = FixtureClient.good_snapshot()
        client = SequenceClient([pending, ready, ready])
        sleeps = []
        result = self.gate(client, attempts=2, sleeps=sleeps).run(415, HEAD, True)
        self.assertEqual(result["status"], "ready")
        self.assertEqual(sleeps, [0])

    def test_second_attestation_blocks_head_base_or_next_drift(self):
        mutations = {
            "head": lambda s: s["pr"]["head"].update(sha="7" * 40),
            "base": lambda s: s.update(default_sha="7" * 40),
            "next": lambda s: s.update(next_sha="7" * 40),
        }
        for label, mutate in mutations.items():
            with self.subTest(label=label):
                first = FixtureClient.good_snapshot()
                second = FixtureClient.good_snapshot()
                mutate(second)
                client = SequenceClient([first, second])
                with self.assertRaises(GateError):
                    self.gate(client).run(415, HEAD, False)
                self.assertEqual(client.merge_calls, [])

    def test_live_mode_merges_only_the_attested_exact_head(self):
        client = FixtureClient()
        result = self.gate(client).run(415, HEAD, False)
        self.assertEqual(client.merge_calls, [(415, HEAD, "release: 4.174.0")])
        self.assertEqual(result["status"], "merged")
        self.assertEqual(result["merge_commit_sha"], MERGE)

    def test_merge_readback_must_prove_merged_state_and_full_sha(self):
        invalid = [
            {"state": "open", "merged_at": None, "merge_commit_sha": None},
            {"state": "closed", "merged_at": "now", "merge_commit_sha": "short"},
        ]
        for result in invalid:
            with self.subTest(result=result):
                client = FixtureClient()
                client.merge_result = result
                with self.assertRaisesRegex(GateError, "merge readback"):
                    self.gate(client).run(415, HEAD, False)

    def test_single_page_array_api_result_is_flattened_without_losing_items(self):
        client = GitHubClient(GateConfig.python(), "test-token")
        client._gh = lambda *_args: '[[{"number": 1}, {"number": 2}]]'

        result = client._api_pages("example")

        self.assertEqual(result, [{"number": 1}, {"number": 2}])

    def test_private_provenance_reads_use_the_cross_repository_token(self):
        client = GitHubClient(GateConfig.python(), "low-privilege-token")
        completed = mock.Mock(returncode=0, stderr="", stdout='{"sha":"%s"}' % STAGING)
        with mock.patch.dict("os.environ", {"MERGE_TOKEN": "cross-repository-token"}), mock.patch(
            "release_pr_auto_merge.subprocess.run", return_value=completed
        ) as run:
            result = client._provenance_api_json(
                "repos/team-telnyx/telnyx-python-staging/commits/%s" % STAGING[:7]
            )

        self.assertEqual(result["sha"], STAGING)
        self.assertEqual(run.call_args.kwargs["env"]["GH_TOKEN"], "cross-repository-token")
        self.assertNotEqual(run.call_args.kwargs["env"]["GH_TOKEN"], client.env["GH_TOKEN"])

    def test_private_provenance_reads_fail_closed_without_cross_repository_token(self):
        client = GitHubClient(GateConfig.python(), "low-privilege-token")
        with mock.patch.dict("os.environ", {}, clear=True), self.assertRaisesRegex(
            GateError, "cross-repository provenance token"
        ):
            client._provenance_api_json("repos/team-telnyx/telnyx-python-staging/commits/abcdef0")

    def test_privileged_gate_job_is_filtered_to_release_please_candidates(self):
        with open(
            ".github/workflows/release-pr-auto-merge.yml", encoding="utf-8"
        ) as workflow_file:
            workflow = workflow_file.read()
        self.assertIn(
            "startsWith(github.event.pull_request.head.ref, 'release-please--')", workflow
        )
        self.assertIn(
            "startsWith(github.event.pull_request.title, 'release: ')", workflow
        )
        self.assertIn("github.event.pull_request.state == 'open'", workflow)
        self.assertIn(
            "github.event.label.name == 'autorelease: pending'", workflow
        )
        self.assertIn("  policy-test:\n", workflow)
        self.assertNotIn("\n  test:\n", workflow)

    def test_readiness_only_admits_dispatch_or_open_prs_on_trusted_main(self):
        self.assertEqual(
            sum(line == "  release-provenance:" for line in WORKFLOW.splitlines()), 1
        )
        self.assertIn(
            "  resolve:\n"
            "    if: >-\n"
            "      github.ref == 'refs/heads/main' && github.event.repository.default_branch == 'main' &&\n"
            "      (github.event_name == 'workflow_dispatch' ||\n"
            "       (github.event_name == 'pull_request_target' && github.event.pull_request.state == 'open'))\n",
            WORKFLOW,
        )

    def test_merge_uses_immediate_rest_put_and_never_enables_auto_merge(self):
        client = GitHubClient(GateConfig.python(), "test-token")
        completed = mock.Mock(
            returncode=0,
            stderr="",
            stdout='{"merged":true,"sha":"%s"}' % MERGE,
        )
        with mock.patch.dict("os.environ", {"MERGE_TOKEN": "test-token"}), mock.patch(
            "release_pr_auto_merge.subprocess.run", return_value=completed
        ) as run:
            client.merge(415, HEAD, "release: 4.174.0")

        command = run.call_args.args[0]
        self.assertEqual(
            command[:3],
            ["gh", "api", "repos/team-telnyx/telnyx-python/pulls/415/merge"],
        )
        self.assertIn("PUT", command)
        self.assertIn("merge_method=squash", command)
        self.assertIn("sha=%s" % HEAD, command)
        self.assertIn("commit_title=release: 4.174.0", command)
        self.assertNotIn("pr", command)


class WorkflowDependencyPolicyTests(unittest.TestCase):
    def test_external_workflow_actions_use_immutable_commit_shas(self):
        root = Path(__file__).resolve().parents[2]
        for workflow in sorted((root / ".github/workflows").glob("*.y*ml")):
            for line_number, line in enumerate(workflow.read_text().splitlines(), 1):
                match = re.search(r"-\s+uses:\s*([^\s#]+)", line)
                if not match:
                    continue
                action = match.group(1)
                if action.startswith(("./", "docker://")):
                    continue
                with self.subTest(workflow=workflow.name, line=line_number, action=action):
                    self.assertRegex(action, r"@[0-9a-f]{40}$")

    def test_setup_go_calls_only_pass_declared_inputs(self):
        root = Path(__file__).resolve().parents[2]
        workflow = (root / ".github/workflows/ci.yml").read_text()
        self.assertNotIn("stainless-api-key:", workflow)


WORKFLOW = Path('.github/workflows/release-pr-readiness.yml').read_text()
EVENT_SHA = 'a' * 40
REPO = 'team-telnyx/telnyx-cli'
RESOLVE = 'Resolve immutable candidate'
SEED = 'Mark release provenance pending'
VALIDATE = 'Validate pending release head'
PUBLISH = 'Publish exact-head release provenance result'
ATTEST_CMD = f'.github/scripts/release_pr_auto_merge.py --pr-number 42 --expected-head {EVENT_SHA} --dry-run --once'


class ReadinessEvents(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.dir = Path(tmp.name)
        self.pr = dict(number=42, state='open', base=dict(ref='main'), title='release: 1.2.3',
                       head=dict(sha=EVENT_SHA, ref='release-please--main', repo=dict(full_name=REPO)))
        self.posts = self.dir / 'posts'
        self.posts.touch()
        gh = self.dir / 'gh'
        gh.write_text("""#!/bin/bash
set -eu
case "$*" in
  *'--paginate --slurp '*'/pulls?'*) if [ -n "${PAGES:-}" ]; then printf %s "$PAGES"; else printf '[[%s]]' "$PR"; fi ;;
  *"/pulls/$PR_NUMBER") printf '%s' "$PR" ;;
  *"/commits/$HEAD_SHA/statuses?"*)
    case "$*" in
      *'--paginate --slurp'*) jq '[range(0; length; 100) as $i | .[$i:$i+100]]' statuses ;;
      *) jq '.[:100]' statuses ;;
    esac ;;
  *"/statuses/$HEAD_SHA --method POST"*)
    for arg in "$@"; do
      case "$arg" in state=*)
        echo "${arg#state=}" >> posts
        jq -n --arg state "${arg#state=}" '[{context:"release-provenance", state:$state, created_at:(now|todateiso8601)}]' > statuses
        ;; esac
    done ;;
  *) echo "unexpected gh: $*" >&2; exit 99 ;;
esac
""")
        gh.chmod(0o755)
        self.status('pending')

    def status(self, state, age=0):
        created = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime(time.time() - age))
        rows = [dict(context='release-provenance', state=state, created_at=created)] if state else []
        (self.dir / 'statuses').write_text(json.dumps(rows))

    def step(self, name, rc=0, event='pull_request_target', **env):
        block = WORKFLOW.split('      - name: ' + name, 1)[1].split('      - name: ', 1)[0]
        if 'run: *validate_head' in block:
            block = WORKFLOW.split('run: &validate_head |\n', 1)[1]
        else:
            block = re.split(r'run: (?:&validate_head )?\|\n', block, 1)[1]
        script = textwrap.dedent(re.split(r'\n(?= {0,9}\S)', block)[0])
        output = self.dir / (name + event)
        output.write_text('')
        settings = dict(PHASE='publish' if name == PUBLISH else 'preflight',
                        PATH=f"{self.dir}:{os.environ['PATH']}", GITHUB_OUTPUT=str(output),
                        GITHUB_REPOSITORY=REPO, GITHUB_REF='refs/heads/main', PR=json.dumps(self.pr),
                        PR_NUMBER='42', HEAD_SHA=EVENT_SHA, EVENT_NAME=event, GITHUB_EVENT_NAME=event)
        if event == 'pull_request_target':
            settings.update(EVENT_PR_NUMBER='42', EVENT_HEAD_SHA=EVENT_SHA)
        result = subprocess.run(['bash', '-eo', 'pipefail', '-c', script], cwd=self.dir,
                                env={**settings, **env}, text=True, capture_output=True)
        self.assertEqual(result.returncode, rc, result.stderr)
        return dict(line.split('=', 1) for line in output.read_text().splitlines())

    def dispatch(self, number='42', head=EVENT_SHA, **env):
        return self.step(RESOLVE, event='workflow_dispatch', INPUT_PR_NUMBER=number,
                         INPUT_EXPECTED_HEAD=head, **env)

    def attest(self, codes, event='pull_request_target', rc=0):
        trace = self.dir / 'trace'
        trace.write_text('')
        (self.dir / 'codes').write_text('\n'.join(map(str, codes)) + '\n')
        for name, script in {
            'python3': 'echo "$*" >> trace\nread -r code < codes || exit 99\nsed -i.bak 1d codes\nexit "$code"',
            'sleep': 'echo "sleep $*" >> trace',
        }.items():
            stub = self.dir / name
            stub.write_text('#!/bin/bash -e\n' + script + '\n')
            stub.chmod(0o755)
        result = self.step('Attest exact release head without merging', event=event, rc=rc)
        return result, trace.read_text().splitlines()

    def test_recheck_pending_then_ready_on_same_head(self):
        result, calls = self.attest([75, 0])
        self.assertEqual(result, {'state': 'ready'})
        self.assertEqual(calls, [ATTEST_CMD, 'sleep 60', ATTEST_CMD])

    def test_exhausted_pr_stays_pending_until_exact_head_dispatch_recovers(self):
        self.status(None)
        initial = self.step(RESOLVE)
        self.assertEqual(initial['candidate'], 'true')
        self.step(SEED)
        self.assertEqual(self.step(VALIDATE), {'eligible': 'true'})
        result, calls = self.attest([75] * 16 + [0])
        self.assertEqual(result, {'state': 'waiting'})
        self.assertEqual(calls, [ATTEST_CMD, 'sleep 60'] * 15 + [ATTEST_CMD])
        self.step(PUBLISH, OUTCOME='success', RESULT=result['state'])
        self.assertEqual(self.posts.read_text().splitlines(), ['pending'])

        manual = 'workflow_dispatch'
        self.assertEqual(self.dispatch(), initial)
        self.step(SEED, event=manual)
        self.assertEqual(self.step(VALIDATE, event=manual), {'eligible': 'true'})
        result, calls = self.attest([0], manual)
        self.assertEqual(calls, [ATTEST_CMD])
        self.assertEqual(result, {'state': 'ready'})
        self.step(PUBLISH, event=manual, OUTCOME='success', RESULT=result['state'])
        self.assertEqual(self.posts.read_text().splitlines(), ['pending', 'success'])

    def test_recheck_stops_on_hard_error(self):
        result, calls = self.attest([75, 1, 0], rc=1)
        self.assertEqual(result, {})
        self.assertEqual(calls, [ATTEST_CMD, 'sleep 60', ATTEST_CMD])
        self.step(PUBLISH, OUTCOME='failure', RESULT='', rc=1)
        self.assertEqual(self.posts.read_text().splitlines(), ['failure'])

    def test_pending_dispatch_is_one_exact_head_attempt_without_sleep(self):
        result, calls = self.attest([75, 0], 'workflow_dispatch')
        self.assertEqual(result, {'state': 'waiting'})
        self.assertEqual(calls, [ATTEST_CMD])
        self.step(PUBLISH, event='workflow_dispatch', OUTCOME='success', RESULT=result['state'])
        self.assertEqual(self.posts.read_text(), '')

    def test_dispatch_checks_ownership_and_expiry_per_head_across_pages(self):
        other = dict(self.pr, number=43, head=dict(self.pr['head'], sha='b' * 40))
        pages = json.dumps([[self.pr], [other]])
        for pr, age, rc in ((self.pr, 21600, 1), (other, 0, 0)):
            number, head = str(pr['number']), pr['head']['sha']
            env = dict(PR_NUMBER=number, HEAD_SHA=head, PR=json.dumps(pr), PAGES=pages)
            resolved = self.dispatch(number, head, **env)
            self.assertEqual(json.loads(resolved['matrix']), [dict(pr_number=pr['number'], head_sha=head)])
            self.status('pending', age)
            self.step(SEED, **env)
            self.assertEqual(self.step(VALIDATE, **env), {} if age else {'eligible': 'true'})
            self.step(PUBLISH, RESULT='ready', OUTCOME='success', rc=rc, **env)
        self.assertEqual(self.posts.read_text().splitlines(), ['failure', 'success'])
        self.assertIn('fail-fast: false', WORKFLOW)
        self.assertIn('    name: release-provenance\n', WORKFLOW)

    def test_conflicting_owners_cannot_publish_ready(self):
        self.assertEqual(self.step(VALIDATE), {'eligible': 'true'})
        pages = json.dumps([[self.pr], [dict(self.pr, number=44)]])
        self.step(PUBLISH, PAGES=pages, RESULT='ready', OUTCOME='success', rc=1)
        self.assertEqual(self.posts.read_text().splitlines(), ['failure'])

    def test_locked_preflight_skips_ineligible_heads(self):
        self.assertIn(VALIDATE, WORKFLOW.split('      - name: Attest')[0])
        self.assertEqual(WORKFLOW.count("if: steps.validate.outputs.eligible == 'true'"), 2)
        for state, age in [('success', 0), ('failure', 0), (None, 0), ('pending', 21600), ('pending', -60)]:
            self.status(state, age)
            self.assertFalse(self.step(VALIDATE))
        self.status('pending')
        self.assertFalse(self.step(VALIDATE, PAGES=json.dumps([[self.pr], [dict(self.pr, number=44)]])))
        self.assertFalse(self.step(VALIDATE, PAGES='[[]]'))
        self.assertEqual(self.step(VALIDATE), {'eligible': 'true'})
        self.assertEqual(self.posts.read_text(), '')

    def test_only_pr_events_can_exempt_forks_or_non_release_heads(self):
        for change in (dict(repo=dict(full_name='fork/cli')), dict(ref='feature')):
            with self.subTest(change=change), mock.patch.dict(self.pr['head'], change):
                self.assertEqual(self.step(RESOLVE), dict(candidate='false', head_sha=EVENT_SHA))
                self.assertFalse(self.dispatch(rc=1))
        fork = dict(self.pr, number=44, head=dict(self.pr['head'], repo=dict(full_name='fork/cli')))
        self.assertFalse(self.step(VALIDATE, PAGES=json.dumps([[fork]])))
        self.assertEqual(self.step(VALIDATE, PAGES=json.dumps([[fork], [self.pr]])), {'eligible': 'true'})
        self.assertEqual(self.posts.read_text(), '')

    def test_dispatch_cannot_choose_between_conflicting_owners(self):
        pages = json.dumps([[self.pr], [dict(self.pr, number=44)]])
        self.assertEqual(json.loads(self.dispatch()['matrix']), [dict(head_sha=EVENT_SHA, pr_number=42)])
        self.assertFalse(self.step(VALIDATE, PAGES=pages))
        self.step(PUBLISH, PAGES=pages, OUTCOME='skipped', RESULT='', rc=1)
        self.assertEqual(self.posts.read_text().splitlines(), ['failure'])

    def test_stale_worker_cannot_write_for_other_owners(self):
        pages = json.dumps([[dict(self.pr, number=43)], [dict(self.pr, number=44)]])
        self.assertFalse(self.step(VALIDATE, PAGES=pages))
        self.step(PUBLISH, PAGES=pages, OUTCOME='success', RESULT='ready')
        self.step(PUBLISH, PAGES=pages, PR_NUMBER='0', OUTCOME='skipped', RESULT='', rc=1)
        self.assertEqual(self.posts.read_text(), '')

    def test_pending_beyond_first_page_preserves_expiry(self):
        self.status('pending', 21601)
        path = self.dir / 'statuses'
        rows = [dict(context='other', state='success')] * 101 + json.loads(path.read_text())
        path.write_text(json.dumps(rows))
        for resolved in (self.step(RESOLVE), self.dispatch()):
            self.assertEqual(resolved['candidate'], 'true')
            self.step(SEED)
        self.assertFalse(self.step(VALIDATE))
        self.assertEqual(self.posts.read_text(), '')
        self.step(PUBLISH, OUTCOME='success', RESULT='ready', rc=1)
        self.assertEqual(self.posts.read_text().splitlines(), ['failure'])

    def test_both_events_require_positive_pr_number_and_full_head(self):
        for number, head in (('0', EVENT_SHA), ('42', ''), ('42', EVENT_SHA[:7]), ('42', 'z' * 40)):
            with self.subTest(number=number, head=head):
                self.assertFalse(self.step(RESOLVE, EVENT_PR_NUMBER=number, EVENT_HEAD_SHA=head, rc=1))
                self.assertFalse(self.dispatch(number, head, rc=1))
        self.assertEqual(self.posts.read_text(), '')

    def test_both_events_require_matching_open_live_pr_on_main(self):
        for change in (dict(number=43), dict(state='closed'), dict(base=dict(ref='master')),
                       dict(head=dict(self.pr['head'], sha='b' * 40))):
            with self.subTest(change=change), mock.patch.dict(self.pr, change):
                self.assertFalse(self.step(RESOLVE))
                self.assertFalse(self.dispatch())
        self.assertEqual(self.posts.read_text(), '')

    def test_only_main_can_admit_dispatch(self):
        self.assertEqual(self.dispatch()['head_sha'], EVENT_SHA)
        for ref in ('refs/heads/next', 'refs/heads/master', 'refs/tags/main'):
            with self.subTest(ref=ref):
                self.assertFalse(self.dispatch(GITHUB_REF=ref))

    def test_dispatch_initializes_pending_without_resetting_its_deadline(self):
        self.status(None)
        self.assertEqual(self.dispatch()['candidate'], 'true')
        self.step(PUBLISH, OUTCOME='success', RESULT='ready')
        self.assertEqual(self.posts.read_text(), '')
        self.step(SEED)
        self.status('pending', 21500)
        self.assertEqual(self.dispatch()['candidate'], 'true')
        self.step(SEED)
        self.assertEqual(self.step(VALIDATE), {'eligible': 'true'})
        self.assertEqual(self.posts.read_text().splitlines(), ['pending'])

    def test_overlapping_publishers_cannot_overwrite_failure_in_same_pending_window(self):
        # Both resolve before either gets the per-SHA writer slot.
        with ThreadPoolExecutor(2) as pool:
            manual = pool.submit(self.dispatch)
            second = self.step(RESOLVE)
            first = manual.result()
        self.assertEqual(first['matrix'], second['matrix'])
        self.step(PUBLISH, OUTCOME='failure', RESULT='', rc=1)
        self.step(PUBLISH, OUTCOME='success', RESULT='ready')
        self.assertEqual(self.posts.read_text().splitlines(), ['failure'])

    def test_serialized_dispatch_after_terminal_status_requires_fresh_attestation(self):
        manual = 'workflow_dispatch'
        for outcome, terminal, rc in (('failure', 'failure', 1), ('success', 'success', 0)):
            with self.subTest(previous=terminal):
                self.status('pending')
                self.posts.write_text('')
                self.step(PUBLISH, OUTCOME=outcome, RESULT='ready', rc=rc)
                self.assertEqual(self.dispatch()['candidate'], 'true')
                self.step(SEED, event=manual)
                self.assertEqual(self.posts.read_text().splitlines(), [terminal, 'pending'])
                self.assertEqual(self.step(VALIDATE, event=manual), {'eligible': 'true'})
                result, calls = self.attest([0], manual)
                self.assertEqual(calls, [ATTEST_CMD])
                self.step(PUBLISH, event=manual, OUTCOME='success', RESULT=result['state'])
                self.assertEqual(self.posts.read_text().splitlines(), [terminal, 'pending', 'success'])

    def test_expiry_during_attestation_is_terminal_even_if_ready(self):
        self.assertTrue(self.step(RESOLVE))
        self.assertEqual(self.step(VALIDATE), {'eligible': 'true'})
        self.status('pending', 21600)
        self.step(PUBLISH, OUTCOME='success', RESULT='ready', rc=1)
        self.assertEqual(self.posts.read_text().splitlines(), ['failure'])

    def test_head_advancing_after_resolution_blocks_publication(self):
        self.assertEqual(json.loads(self.step(RESOLVE)['matrix'])[0]['head_sha'], EVENT_SHA)
        pages = json.dumps([[self.pr]])
        self.pr['head']['sha'] = 'b' * 40
        self.assertFalse(self.step(VALIDATE, PAGES=pages))
        self.step(PUBLISH, PAGES=pages, OUTCOME='success', RESULT='ready')
        self.assertEqual(self.posts.read_text(), '')

    def test_waiting_then_ready_publishes_once(self):
        self.step(PUBLISH, OUTCOME='success', RESULT='waiting')
        self.assertEqual(self.posts.read_text(), '')
        self.step(PUBLISH, OUTCOME='success', RESULT='ready')
        self.step(PUBLISH, OUTCOME='failure', RESULT='')
        self.assertEqual(self.posts.read_text().splitlines(), ['success'])

    def test_exemption_never_overwrites_or_preempts_release(self):
        step = 'Mark non-release PR as not applicable'
        release = dict(self.pr, number=43, title='draft')
        self.pr['head'] = dict(self.pr['head'], ref='feature')
        for state in ('pending', 'failure', 'success'):
            self.status(state)
            self.step(step)
            self.assertEqual(self.posts.read_text(), '')
        self.status(None)
        self.step(step, PAGES=json.dumps([[self.pr], [release]]))
        self.assertEqual(self.posts.read_text(), '')
        self.step(step)
        self.assertEqual(self.posts.read_text().splitlines(), ['success'])

    def test_status_writers_queue_by_sha(self):
        # A workflow-level lock could evict the initializer before any shell runs.
        self.assertNotRegex(WORKFLOW, r'(?m)^concurrency:')
        admission, writer = WORKFLOW.split('  release-provenance:\n')
        self.assertIn('group: release-pr-readiness-${{ github.event.pull_request.head.sha || inputs.expected_head || github.run_id }}', admission)
        self.assertIn(f"- name: {SEED}\n        if: steps.candidate.outputs.candidate == 'true'\n", admission)
        self.assertIn('group: release-pr-readiness-${{ matrix.head_sha }}', writer)
        self.assertIn(PUBLISH, writer)
        self.assertEqual(WORKFLOW.count('cancel-in-progress: false'), 2)
        self.assertEqual(WORKFLOW.count('queue: max'), 2)

    def test_stale_non_release_payload_cannot_bypass_live_release(self):
        resolved = self.step(RESOLVE, EVENT_HEAD_REPOSITORY='fork/cli', EVENT_HEAD_REF='feature',
                             EVENT_TITLE='draft')
        self.assertEqual(resolved.get('candidate'), 'true')


if __name__ == "__main__":
    unittest.main()
