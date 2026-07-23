#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$repo_dir"

legal_files='LICENSE-BUSL-1.1.template.md LICENSING.md COMMERCIAL-LICENSE.md CLA.md'
for file in $legal_files; do
  test -f "$file" || {
    echo "missing legal review draft: $file" >&2
    exit 1
  }
  grep -Eiq 'draft' "$file" || {
    echo "$file must be labeled draft" >&2
    exit 1
  }
  grep -Eiq 'legal review required' "$file" || {
    echo "$file must require legal review" >&2
    exit 1
  }
  grep -Eiq 'not effective|no legal effect' "$file" || {
    echo "$file must state that it is not effective" >&2
    exit 1
  }
done

if grep -Eni 'final license is effective|license is now effective|approved by (legal|counsel)|lawyer[- ]approved' $legal_files; then
  echo 'legal drafts contain an effective or approved claim' >&2
  exit 1
fi

grep -Fq 'Additional Use Grant: [LEGAL REVIEW REQUIRED' LICENSE-BUSL-1.1.template.md || {
  echo 'BUSL template must leave Additional Use Grant to legal review' >&2
  exit 1
}

grep -Fq '发布阻塞' README.md || {
  echo 'Chinese README must retain the pre-legal publication blocker' >&2
  exit 1
}
grep -Fq 'Publication blocker' README.en.md || {
  echo 'English README must retain the pre-legal publication blocker' >&2
  exit 1
}
if grep -Eiq 'source-available under BUSL-1\.1' README.md README.en.md; then
  echo 'README must not claim effective BUSL licensing before legal approval' >&2
  exit 1
fi

test -f PROVENANCE.md
git ls-files -- '*.go' | while IFS= read -r file; do
  if ! grep -Fq -- "| \`$file\` |" PROVENANCE.md; then
    echo "missing Go provenance status: $file" >&2
  fi
done

# Perform a count-based check so a missing row fails outside the pipeline subshell.
tracked_go=$(git ls-files -- '*.go' | wc -l | tr -d ' ')
documented_go=$(grep -Ec '^\| `[^`]+\.go` \|' PROVENANCE.md || true)
test "$tracked_go" -eq "$documented_go" || {
  echo "Go provenance count mismatch: tracked=$tracked_go documented=$documented_go" >&2
  exit 1
}

echo 'legal draft boundary checks passed'
