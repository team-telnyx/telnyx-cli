#!/usr/bin/env python3
"""Fleet release-workflow hardening regression tests."""
from __future__ import annotations

import os
import subprocess
import tempfile
import textwrap
import unittest
from pathlib import Path

from release_pr_auto_merge import GateError, GateConfig, require_version_only_change


class ReleaseWorkflowHardeningTests(unittest.TestCase):
    def test_ci_runs_release_workflow_regressions(self):
        workflow = Path(".github/workflows/ci.yml").read_text()
        self.assertIn("python3 .github/scripts/test_release_workflow_hardening.py -v", workflow)

    def test_mixed_manifests_allow_only_the_expected_version_field(self):
        cases: list[tuple[str, str, str, str]] = [
            ("toml-version", "version = \"4.179.0\"\ndependencies = [\"safe\"]\n", "version = \"4.178.0\"\ndependencies = [\"safe\"]\n", "4.179.0"),
            ("json-version", '{\n  "version": "7.20.0",\n  "dependencies": {}\n}\n', '{\n  "version": "7.19.0",\n  "dependencies": {}\n}\n', "7.20.0"),
            ("gradle-version", 'version = "6.92.0" // x-release-please-version\ndependencies {}\n', 'version = "6.91.0" // x-release-please-version\ndependencies {}\n', "6.92.0"),
        ]
        for kind, head, next_text, version in cases:
            with self.subTest(kind=kind):
                require_version_only_change(kind, head, next_text, version)
                with self.assertRaisesRegex(GateError, "changed outside its marked version field"):
                    require_version_only_change(kind, self._drift(kind, head), next_text, version)

    @staticmethod
    def _drift(kind: str, text: str) -> str:
        if kind == "toml-version":
            return text.replace("safe", "stale")
        if kind == "json-version":
            return text.replace('"dependencies": {}', '"dependencies": {"standardwebhooks": "^1.0.0"}')
        return text.replace("dependencies {}", 'dependencies { implementation("stale:dependency:1") }')

    def test_fleet_manifest_policy_is_fail_closed(self):
        expected: dict[str, tuple[dict[str, str], set[str]]] = {
            "team-telnyx/telnyx-python": ({"pyproject.toml": "toml-version"}, set()),
            "team-telnyx/telnyx-node": ({"package.json": "json-version"}, {"pnpm-lock.yaml"}),
            "team-telnyx/telnyx-java": ({"build.gradle.kts": "gradle-version"}, set()),
            "team-telnyx/telnyx-ruby": ({}, {"telnyx.gemspec"}),
            "team-telnyx/telnyx-php": ({}, {"composer.json", "composer.lock"}),
            "team-telnyx/telnyx-go": ({}, set()),
            "team-telnyx/telnyx-cli": ({}, set()),
        }
        for repository, (semantic, exact) in expected.items():
            with self.subTest(repository=repository):
                config = GateConfig.for_repository(repository)
                self.assertEqual(dict(config.version_only_files), semantic)
                for path in exact:
                    self.assertNotIn(path, config.release_files)

    def test_release_workflow_uses_verified_exact_tool_and_singleton_pr(self):
        workflow = Path(".github/workflows/release-please.yml").read_text()
        self.assertIn(".github/scripts/install_release_please.sh", workflow)
        self.assertNotIn("release-please@17\n", workflow)
        self.assertIn("expected exactly one open Release Please PR", workflow)
        self.assertIn('[ "$open_prs" -ne 1 ]', workflow)
        self.assertIn("Refusing to synchronize with $release_pr_count open Release Please PRs", workflow)
        self.assertNotIn('[ "$open_prs" -gt 0 ]', workflow)
        installer = Path(".github/scripts/install_release_please.sh").read_text()
        self.assertIn("17.11.2", installer)
        self.assertIn("we0+NgyHjvczxrilD6aujnRNuASd65Jem0dY5evevxSZvz8BnKnB/QRN3UzGA229fcV09lKCYbqeE9HgkXzGmA==", installer)
        self.assertIn("persist-credentials: false", workflow)
        self.assertIn("gh auth setup-git", workflow)
        self.assertIn("--force-with-lease", workflow)
        self.assertNotIn("git push --force origin", workflow)

    def test_auto_merge_workflow_can_only_attest(self):
        workflow = Path(".github/workflows/release-pr-auto-merge.yml").read_text()
        self.assertIn("--dry-run", workflow)
        self.assertNotIn('DRY_RUN="false"', workflow)
        self.assertNotIn("INPUT_DRY_RUN", workflow)
        self.assertNotIn("Attest exact head and merge normally", workflow)

    def test_auto_merge_gate_rejects_fork_heads_before_the_job_starts(self):
        workflow = Path(".github/workflows/release-pr-auto-merge.yml").read_text()
        gate = workflow.split("\n  gate:\n", 1)[1].split("\n    runs-on:", 1)[0]
        self.assertIn(
            "github.event.pull_request.head.repo.full_name == github.repository",
            gate,
        )


class ReleaseReadmeShellTests(unittest.TestCase):
    """Exercise the shipped shell with real Git trees, without GitHub or publishing."""

    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        self.repo = self.root / "repo"
        self.repo.mkdir()
        self.env = {**os.environ, "TMPDIR": str(self.root)}
        self.git("init", "-q")
        self.git("config", "user.name", "Release test")
        self.git("config", "user.email", "release-test@example.com")
        self.git("config", "core.autocrlf", "false")
        self.workflow = Path(".github/workflows/release-please.yml").read_text()
        self.metadata_paths = (
            "CHANGELOG.md", "pkg/cmd/version.go", ".release-please-manifest.json",
        )
        self.base_metadata = self.write_metadata("0.40.0")
        self.write("README.md", b"Old production documentation\n")
        self.write("removed.txt", b"old generated file\n")
        self.commit("production")
        self.git("update-ref", "refs/remotes/origin/release-base", "HEAD")
        self.release_metadata = self.write_metadata("0.41.0")
        self.write("README.md", b"Old release PR documentation\n")
        self.commit("release")
        self.git("branch", "release-test")
        self.git("checkout", "-q", "--detach", "refs/remotes/origin/release-base")
        self.write_metadata("0.1.0")
        self.next_readme = (
            "# New generated documentation — café\r\n"
            "<!-- x-release-please-start-version -->\r\n"
            "Requires Go 1.25 or later.\r\n"
            "go install 'github.com/team-telnyx/telnyx-cli/cmd/telnyx@latest'\r\n"
            "New installation prose inside markers.\r\n"
            "<!-- x-release-please-end -->\r\n"
            "New usage prose outside markers.\r\n"
        ).encode()
        self.write("README.md", self.next_readme)
        self.git("rm", "removed.txt")
        self.write("added.txt", b"new generated file\n")
        self.commit("next")
        self.git("update-ref", "refs/remotes/origin/next", "HEAD")

    def git(self, *args):
        return subprocess.run(
            ["git", *args], cwd=self.repo, env=self.env,
            check=True, capture_output=True,
        ).stdout

    def write(self, name, content):
        path = self.repo / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_bytes(content)

    def write_metadata(self, version):
        contents = (
            f"## {version}\n\nRelease notes\n## 0.39.0\nPrevious release\n",
            f'package cmd\nconst Version = "{version}" // x-release-please-version\n',
            f'{{".": "{version}"}}\n',
        )
        metadata = dict(zip(self.metadata_paths, (text.encode() for text in contents)))
        for name, content in metadata.items():
            self.write(name, content)
        return metadata

    def commit(self, message):
        self.git("add", "-A")
        self.git("commit", "-qm", message)

    def run_fragment(self, start, end):
        fragment = self.workflow.split(start, 1)[1].split(end, 1)[0]
        subprocess.run(
            ["bash", "-euo", "pipefail", "-c", textwrap.dedent(fragment)],
            cwd=self.repo, env={**self.env, "PR_BRANCH": "release-test"},
            check=True, capture_output=True,
        )

    def assert_tree(self, metadata):
        for name, content in {**metadata, "README.md": self.next_readme}.items():
            with self.subTest(path=name):
                self.assertEqual((self.repo / name).read_bytes(), content)
                self.assertEqual(self.git("show", f":{name}"), content)
        self.assertEqual(self.git("show", ":added.txt"), b"new generated file\n")
        self.assertFalse((self.repo / "removed.txt").exists())
        self.assertNotIn(b"removed.txt", self.git("ls-files"))

    def test_scan_retains_next_readme_and_production_release_metadata(self):
        self.run_fragment(
            '# git commit-tree needs an explicit identity on fresh Actions runners.\n',
            '          PROMOTE_SUBJECT=',
        )
        self.assert_tree(self.base_metadata)

    def test_sync_retains_next_readme_and_release_pr_version_metadata(self):
        self.git("checkout", "-q", "release-test")
        self.run_fragment(
            '          # Save version-bump files from the release PR branch (release-please output)\n',
            '          # Commit if there are changes\n',
        )
        self.assert_tree(self.release_metadata)
        self.assertEqual(
            self.git("rev-parse", "HEAD"),
            self.git("rev-parse", "refs/remotes/origin/release-base"),
        )


if __name__ == "__main__":
    unittest.main()
