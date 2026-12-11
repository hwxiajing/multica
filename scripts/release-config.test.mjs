import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { parse } from "yaml";

const read = (path) => parse(readFileSync(new URL(path, import.meta.url), "utf8"));

test("a version tag publishes the CLI and the images from any repository", () => {
  const workflow = read("../.github/workflows/release.yml");

  for (const [name, job] of Object.entries(workflow.jobs)) {
    assert.equal(job.if, undefined, `the ${name} job must not depend on the repository`);
  }
  assert.doesNotMatch(JSON.stringify(workflow), /HOMEBREW_TAP_GITHUB_TOKEN/);
});

test("the published release is the repository's latest one and carries only the versioned CLI archives", () => {
  const goreleaser = read("../.goreleaser.yml");

  assert.equal(goreleaser.release.make_latest, true);
  assert.equal(goreleaser.release.prerelease, false);
  assert.deepEqual(goreleaser.archives.map((archive) => archive.name_template), [
    "{{ .ProjectName }}-cli-{{ .Version }}-{{ .Os }}-{{ .Arch }}",
  ]);
  assert.equal(goreleaser.brews, undefined);
});
