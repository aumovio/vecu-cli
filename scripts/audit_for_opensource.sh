#!/bin/bash
set +e

EXITCODE=0

# ==============================================================================
# 1. Check for internal URLs/hostnames in source code
# ==============================================================================
echo "=== Scanning for internal URLs/hostnames in source code ==="

PATTERNS=(
    "sca-caedge\\.aws\\.automotive\\.cloud"
    "github-ct\\.int\\.automotive-wan\\.com"
    "keycloak-dev\\.sca-caedge"
    "keycloak-qa\\.sca-caedge"
    "eks-gateway\\.conti\\.open-caedge\\.com"
    "\\.aumovio\\.vsdv"
    "prod\\.trial\\.vsdv-composer\\.aumovio\\.cloud"
)

SCAN_PATHS="cmd/ internal/ main.go"
URL_FOUND=0

for pattern in "${PATTERNS[@]}"; do
    HITS=$(grep -rn --include="*.go" "$pattern" $SCAN_PATHS 2>/dev/null)
    if [ -n "$HITS" ]; then
        echo "❌ FOUND internal URL pattern: $pattern"
        echo "$HITS"
        echo ""
        URL_FOUND=1
    fi
done

if [ $URL_FOUND -eq 1 ]; then
    echo "❌ Internal URL check FAILED: Internal URLs detected in source code."
    echo ""
    EXITCODE=1
else
    echo "✅ Internal URL check PASSED: No internal URLs found in source code."
    echo ""
fi

# ==============================================================================
# 2. Check for copyright header in all Go source files
# ==============================================================================
echo "=== Checking copyright headers in Go source files ==="

COPYRIGHT_PATTERN="Copyright.*AUMOVIO"
COPYRIGHT_FOUND=0

# Find all .go files excluding generated code, mocks, and vendor
GO_FILES=$(find . -name "*.go" \
    ! -name "*.gen.go" \
    ! -path "./mocks/*" \
    ! -path "./vendor/*" \
    ! -path "./.venv/*" \
    2>/dev/null | sort)

for file in $GO_FILES; do
    # Check first 5 lines for copyright notice
    if ! head -5 "$file" | grep -q "$COPYRIGHT_PATTERN"; then
        echo "❌ Missing copyright header: $file"
        COPYRIGHT_FOUND=1
    fi
done

if [ $COPYRIGHT_FOUND -eq 1 ]; then
    echo ""
    echo "❌ Copyright check FAILED: Some files are missing the copyright header."
    echo "   Expected header:"
    echo "   /*"
    echo "   Copyright 2025 AUMOVIO. All rights reserved."
    echo "   */"
    echo ""
    EXITCODE=1
else
    echo "✅ Copyright check PASSED: All source files have copyright headers."
    echo ""
fi

# ==============================================================================
# Summary
# ==============================================================================
if [ $EXITCODE -eq 1 ]; then
    echo "❌ AUDIT FAILED: See above for details."
else
    echo "✅ AUDIT PASSED: All checks passed."
fi

exit $EXITCODE
