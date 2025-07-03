#!/bin/bash

# Terraform Registry Publishing Preparation Script
# This script helps prepare the VergeCloud Terraform Provider for publishing

set -e

echo "🚀 Terraform Registry Publishing Preparation"
echo "============================================="
echo ""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to print colored output
print_status() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ️  $1${NC}"
}

# Check if we're in the right directory
if [ ! -f "main.go" ] || [ ! -f "terraform-registry-manifest.json" ]; then
    print_error "This script must be run from the terraform-provider-vergecloud root directory"
    exit 1
fi

print_info "Starting publishing preparation checks..."
echo ""

# 1. Check repository setup
echo "📁 Repository Setup"
echo "==================="

# Check if repository is public (this would need to be done manually)
print_warning "Repository visibility: Please ensure the repository is PUBLIC on GitHub"
print_info "   Go to: https://github.com/vergecloud/terraform-provider-vergecloud/settings"
print_info "   Under 'Danger Zone', click 'Change repository visibility'"
echo ""

# Check repository topics
print_info "Repository topics should include: terraform, terraform-provider, vergecloud, cdn, etc."
echo ""

# 2. Check required files
echo "📄 Required Files"
echo "================="

required_files=(
    "terraform-registry-manifest.json"
    ".goreleaser.yml"
    ".github/workflows/release.yml"
    "README.md"
    "LICENSE"
    "CHANGELOG.md"
    "docs/index.md"
)

for file in "${required_files[@]}"; do
    if [ -f "$file" ]; then
        print_status "$file exists"
    else
        print_error "$file is missing"
    fi
done
echo ""

# 3. Check documentation
echo "📚 Documentation"
echo "================"

# Check if docs directory has content
if [ -d "docs/resources" ] && [ "$(ls -A docs/resources)" ]; then
    print_status "Resource documentation exists"
else
    print_error "Resource documentation is missing"
fi

if [ -d "docs/data-sources" ] && [ "$(ls -A docs/data-sources)" ]; then
    print_status "Data source documentation exists"
else
    print_error "Data source documentation is missing"
fi

# Check if documentation is generated
if command -v terraform &> /dev/null; then
    print_info "Generating documentation..."
    go generate ./...
    print_status "Documentation generated"
else
    print_warning "Terraform not found - cannot generate documentation"
fi
echo ""

# 4. Check code quality
echo "🔍 Code Quality"
echo "==============="

# Run tests
print_info "Running tests..."
if go test ./...; then
    print_status "All tests pass"
else
    print_error "Some tests are failing"
fi

# Check if golangci-lint is available and run it
if command -v golangci-lint &> /dev/null; then
    print_info "Running linter..."
    if golangci-lint run --timeout=5m; then
        print_status "Linting passed"
    else
        print_warning "Linting found issues (may be acceptable)"
    fi
else
    print_warning "golangci-lint not found - install it for better code quality checks"
fi

# Check for vulnerabilities
if command -v govulncheck &> /dev/null; then
    print_info "Checking for vulnerabilities..."
    if govulncheck ./...; then
        print_status "No vulnerabilities found"
    else
        print_error "Vulnerabilities detected"
    fi
elif [ -f "$HOME/go/bin/govulncheck" ]; then
    print_info "Checking for vulnerabilities..."
    if $HOME/go/bin/govulncheck ./...; then
        print_status "No vulnerabilities found"
    else
        print_error "Vulnerabilities detected"
    fi
else
    print_warning "govulncheck not found - install it with: go install golang.org/x/vuln/cmd/govulncheck@latest"
fi
echo ""

# 5. Check GPG setup
echo "🔐 GPG Setup"
echo "============"

if command -v gpg &> /dev/null; then
    # Check if there are any GPG keys
    if gpg --list-secret-keys --keyid-format LONG | grep -q "sec"; then
        print_status "GPG keys found"
        print_info "Available GPG keys:"
        gpg --list-secret-keys --keyid-format LONG | grep -E "(sec|uid)" | head -5
    else
        print_error "No GPG keys found"
        print_info "Run: ./scripts/setup-gpg-key.sh to generate keys"
    fi
else
    print_error "GPG not installed"
    print_info "Install GPG: brew install gnupg (macOS) or apt-get install gnupg (Ubuntu)"
fi
echo ""

# 6. Check GitHub secrets
echo "🔑 GitHub Secrets"
echo "================="
print_warning "Please ensure the following GitHub secrets are configured:"
print_info "   - GPG_PRIVATE_KEY: Your GPG private key"
print_info "   - PASSPHRASE: Your GPG key passphrase"
print_info "   Go to: https://github.com/vergecloud/terraform-provider-vergecloud/settings/secrets/actions"
echo ""

# 7. Check workflows
echo "⚙️  GitHub Workflows"
echo "==================="

workflow_files=(
    ".github/workflows/release.yml"
    ".github/workflows/test.yml"
    ".github/workflows/docs.yml"
)

for workflow in "${workflow_files[@]}"; do
    if [ -f "$workflow" ]; then
        print_status "$workflow exists"
    else
        print_warning "$workflow is missing"
    fi
done
echo ""

# 8. Version check
echo "🏷️  Version Management"
echo "====================="

# Check if there are any tags
if git tag -l | grep -q "v"; then
    print_info "Existing tags:"
    git tag -l | tail -5
else
    print_info "No version tags found - this will be the first release"
fi

print_info "Next steps for versioning:"
print_info "   1. Update CHANGELOG.md with release notes"
print_info "   2. Create and push a version tag: git tag v1.0.0 && git push origin v1.0.0"
print_info "   3. The release workflow will automatically create the release"
echo ""

# 9. Final checklist
echo "📋 Final Checklist"
echo "=================="
echo "Before publishing, ensure:"
echo "□ Repository is public"
echo "□ All tests pass"
echo "□ Documentation is complete"
echo "□ GPG keys are set up"
echo "□ GitHub secrets are configured"
echo "□ CHANGELOG.md is updated"
echo "□ Version tag is ready to be created"
echo ""

# 10. Publishing instructions
echo "🎯 Publishing Instructions"
echo "=========================="
echo "1. Make the repository public (if not already)"
echo "2. Set up GPG keys using: ./scripts/setup-gpg-key.sh"
echo "3. Configure GitHub secrets (GPG_PRIVATE_KEY, PASSPHRASE)"
echo "4. Update CHANGELOG.md with release notes"
echo "5. Create and push a version tag:"
echo "   git tag v1.0.0"
echo "   git push origin v1.0.0"
echo "6. Monitor the release workflow in GitHub Actions"
echo "7. Once released, go to Terraform Registry and publish the provider"
echo "8. Verify the provider appears in the registry"
echo ""

print_status "Preparation check complete!"
print_info "Review the items above and address any issues before publishing."
echo ""
