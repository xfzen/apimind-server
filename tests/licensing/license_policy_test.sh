#!/bin/sh
set -eu

repo_dir=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)
cd "$repo_dir"

for file in LICENSE LICENSING.md COMMERCIAL-LICENSE.md CLA.md NOTICE LICENSES/Apache-2.0.txt; do
  test -f "$file" || {
    echo "missing effective licensing file: $file" >&2
    exit 1
  }
done

test ! -e LICENSE-BUSL-1.1.template.md || {
  echo 'obsolete BUSL review template must not remain in the release tree' >&2
  exit 1
}

if grep -Eini 'draft|not effective|legal review required|<<[^>]+>>|\[LEGAL REVIEW REQUIRED' \
  LICENSE LICENSING.md COMMERCIAL-LICENSE.md CLA.md NOTICE; then
  echo 'effective licensing files contain a draft marker or placeholder' >&2
  exit 1
fi

grep -Fq 'Licensor: ApiMind Project, the copyright holder publishing the Licensed Work at https://github.com/xfzen/apimind-server' LICENSE
grep -Fq 'Licensed Work: ApiMind Server version 0.1.0.' LICENSE
grep -Fq 'Additional Use Grant: You may make Production Use' LICENSE
grep -Fq 'Change Date: July 23, 2030' LICENSE
grep -Fq 'Change License: Apache License, Version 2.0' LICENSE

busl_body_hash=$(
  awk 'found || /^License text copyright/{found=1; print}' LICENSE |
    shasum -a 256 |
    awk '{print $1}'
)
test "$busl_body_hash" = 1e0809dbb7a4372faca1f202b31ba1158cc7a06d6a493ba6579cf7d0fb55ff5d || {
  echo "BUSL-1.1 standard text changed: $busl_body_hash" >&2
  exit 1
}

apache_hash=$(shasum -a 256 LICENSES/Apache-2.0.txt | awk '{print $1}')
test "$apache_hash" = c71d239df91726fc519c6eb72d318ec65820627232b2f796219e87dcf35d0ab4 || {
  echo "Apache-2.0 text changed: $apache_hash" >&2
  exit 1
}

for path in 'api/openapi/**' 'api/mcp/**' 'api/compatibility/**' 'docs/apimind.api' 'docs/apis/**'; do
  grep -Fq -- "$path" LICENSING.md || {
    echo "missing Apache-2.0 exception path: $path" >&2
    exit 1
  }
done

grep -Fq 'source-available under the Business Source License' LICENSING.md
grep -Fq 'BUSL-1.1 is not an Open Source' LICENSING.md
grep -Fq 'Commercial license required' LICENSING.md
grep -Fq 'https://github.com/xfzen' COMMERCIAL-LICENSE.md

acceptance='I have read and agree to the ApiMind Contributor License Agreement for this'
grep -Fq "$acceptance" CLA.md
grep -Fq "$acceptance" CONTRIBUTING.md
grep -Fq 'No legal name, private email address, home address, identity document, or' CLA.md

grep -Fq 'Business Source License 1.1](LICENSE)' README.md
grep -Fq 'Business Source License 1.1](LICENSE)' README.en.md
grep -Fq '不是 OSI 定义的开源许可证' README.md
grep -Fq 'not an Open Source license' README.en.md

test -f PROVENANCE.md
if grep -Eiq 'source lineage not finally adjudicated|repository distribution still requires legal review' PROVENANCE.md; then
  echo 'current provenance matrix still contains pre-license review markers' >&2
  exit 1
fi

tracked_go=$(
  git ls-files -- '*.go' |
    while IFS= read -r file; do
      test -f "$file" && printf '%s\n' "$file"
    done |
    wc -l |
    tr -d ' '
)
documented_go=$(grep -Ec '^\| `[^`]+\.go` \|' PROVENANCE.md || true)
test "$tracked_go" -eq "$documented_go" || {
  echo "Go provenance count mismatch: tracked=$tracked_go documented=$documented_go" >&2
  exit 1
}

echo 'effective license policy checks passed'
