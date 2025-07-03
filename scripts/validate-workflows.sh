#!/bin/bash

# Validate GitHub workflows locally
# This script helps identify potential issues before pushing to GitHub

set -e

echo "🔍 Validating GitHub workflows..."

# Check if required tools are available
check_tool() {
    if ! command -v "$1" &> /dev/null; then
        echo "❌ $1 is not installed or not in PATH"
        return 1
    else
        echo "✅ $1 is available"
        return 0
    fi
}

echo "📋 Checking required tools..."
check_tool "go" || exit 1
check_tool "git" || exit 1

# Optional tools
check_tool "terraform" || echo "⚠️  terraform not found - some workflow steps may fail"
check_tool "golangci-lint" || echo "⚠️  golangci-lint not found - linting steps may fail"

echo ""
echo "🧪 Running basic validation tests..."

# Test 1: Go modules
echo "1️⃣  Testing Go modules..."
go mod download
go mod verify
echo "✅ Go modules are valid"

# Test 2: Build
echo "2️⃣  Testing build..."
go build -v .
echo "✅ Build successful"

# Test 3: Tests
echo "3️⃣  Running tests..."
go test -v ./internal/...
echo "✅ Tests passed"

# Test 4: Code generation
echo "4️⃣  Testing code generation..."
if command -v terraform &> /dev/null; then
    go generate ./...
    echo "✅ Code generation successful"
else
    echo "⚠️  Skipping code generation (terraform not available)"
fi

# Test 5: Linting (if available)
echo "5️⃣  Testing linting..."
if command -v golangci-lint &> /dev/null; then
    golangci-lint run --timeout=5m
    echo "✅ Linting passed"
else
    echo "⚠️  Skipping linting (golangci-lint not available)"
fi

# Test 6: Security scanning (basic)
echo "6️⃣  Testing security scanning..."
if command -v gosec &> /dev/null; then
    gosec ./...
    echo "✅ Security scan passed"
else
    echo "⚠️  Installing gosec for security scanning..."
    go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest
    if command -v gosec &> /dev/null; then
        gosec ./...
        echo "✅ Security scan passed"
    else
        echo "⚠️  Could not install gosec, skipping security scan"
    fi
fi

# Test 7: Workflow syntax validation
echo "7️⃣  Validating workflow syntax..."
workflow_files=(.github/workflows/*.yml)
for workflow in "${workflow_files[@]}"; do
    if [[ -f "$workflow" ]]; then
        echo "   Checking $workflow..."
        # Basic YAML syntax check
        if command -v python3 &> /dev/null; then
            python3 -c "import yaml; yaml.safe_load(open('$workflow'))" 2>/dev/null && echo "   ✅ $workflow syntax is valid" || echo "   ❌ $workflow has syntax errors"
        elif command -v python &> /dev/null; then
            python -c "import yaml; yaml.safe_load(open('$workflow'))" 2>/dev/null && echo "   ✅ $workflow syntax is valid" || echo "   ❌ $workflow has syntax errors"
        else
            echo "   ⚠️  Cannot validate YAML syntax (python not available)"
        fi
    fi
done

echo ""
echo "🎉 Workflow validation completed!"
echo ""
echo "📝 Summary of potential issues to address:"
echo "   • Ensure CODECOV_TOKEN secret is set if using Codecov"
echo "   • Ensure VERGECLOUD_* secrets are set for acceptance tests"
echo "   • Ensure GPG_PRIVATE_KEY and PASSPHRASE are set for releases"
echo "   • Consider setting up branch protection rules"
echo ""
echo "🚀 Ready to push to GitHub!"
