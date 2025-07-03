# Terraform Registry Publishing Checklist

Use this checklist to ensure your VergeCloud Terraform Provider is ready for publishing to the Terraform Registry.

## ✅ Pre-Publishing Requirements

### Repository Setup
- [ ] Repository name is `terraform-provider-vergecloud`
- [ ] Repository is public
- [ ] Repository is owned by `vergecloud` organization
- [ ] Repository has a clear description
- [ ] Repository has appropriate topics/tags

### Required Files
- [ ] `terraform-registry-manifest.json` exists and is valid
- [ ] `.goreleaser.yml` is configured for Terraform Registry
- [ ] `.github/workflows/release.yml` is set up for automated releases
- [ ] `README.md` includes installation instructions
- [ ] `LICENSE` file exists
- [ ] `CHANGELOG.md` exists (recommended)

### Documentation
- [ ] `docs/index.md` exists (provider overview)
- [ ] All resources have documentation in `docs/resources/`
- [ ] All data sources have documentation in `docs/data-sources/`
- [ ] Documentation includes examples
- [ ] Documentation is generated with `go generate ./...`

### Code Quality
- [ ] All tests pass (`go test ./...`)
- [ ] Linting passes (`golangci-lint run`)
- [ ] Security scans pass (`gosec ./...`)
- [ ] Code coverage is adequate
- [ ] No critical vulnerabilities (`govulncheck ./...`)

### Provider Implementation
- [ ] Provider follows Terraform Plugin Framework patterns
- [ ] All resources implement CRUD operations
- [ ] All resources support import
- [ ] Error handling is comprehensive
- [ ] Logging is implemented properly
- [ ] Configuration validation is in place

## 🔐 GPG Key Setup

### Key Generation
- [ ] GPG key generated with RSA 4096-bit
- [ ] Key has appropriate name and email
- [ ] Key has a strong passphrase
- [ ] Key does not expire (or has appropriate expiration)

### Key Export
- [ ] Public key exported (`gpg --armor --export KEY_ID`)
- [ ] Private key exported (`gpg --armor --export-secret-keys KEY_ID`)
- [ ] Keys are properly formatted (ASCII-armored)

### Registry Configuration
- [ ] Public key added to Terraform Registry Signing Keys
- [ ] Key is associated with `vergecloud` organization
- [ ] Key status shows as "Active" in registry

## 🔧 GitHub Configuration

### Secrets
- [ ] `GPG_PRIVATE_KEY` secret configured
- [ ] `PASSPHRASE` secret configured
- [ ] Secrets are accessible to the repository
- [ ] No extra whitespace in secret values

### Workflows
- [ ] Release workflow runs successfully
- [ ] All CI workflows pass
- [ ] Workflow permissions are correct
- [ ] Branch protection rules are configured (optional)

## 🚀 Release Preparation

### Version Management
- [ ] Version follows semantic versioning (v1.0.0)
- [ ] No existing branch with the same name as version tag
- [ ] CHANGELOG.md updated with release notes
- [ ] Breaking changes documented

### Testing
- [ ] All unit tests pass
- [ ] Acceptance tests pass (if applicable)
- [ ] Manual testing completed
- [ ] Cross-platform compatibility verified

### Documentation
- [ ] Documentation is up-to-date
- [ ] Examples are tested and working
- [ ] Migration guides provided (if needed)
- [ ] API documentation is accurate

## 📦 Release Process

### Automated Release
- [ ] Create version tag (`git tag v1.0.0`)
- [ ] Push tag to GitHub (`git push origin v1.0.0`)
- [ ] Monitor GitHub Actions workflow
- [ ] Verify release assets are created

### Release Assets Verification
- [ ] `terraform-provider-vergecloud_X.X.X_linux_amd64.zip`
- [ ] `terraform-provider-vergecloud_X.X.X_darwin_amd64.zip`
- [ ] `terraform-provider-vergecloud_X.X.X_windows_amd64.zip`
- [ ] `terraform-provider-vergecloud_X.X.X_SHA256SUMS`
- [ ] `terraform-provider-vergecloud_X.X.X_SHA256SUMS.sig`
- [ ] `terraform-provider-vergecloud_X.X.X_manifest.json`

### Signature Verification
- [ ] SHA256SUMS file contains all assets
- [ ] Signature file is valid GPG signature
- [ ] Signature can be verified with public key
- [ ] All checksums match actual files

## 🌐 Terraform Registry Publishing

### Registry Access
- [ ] Signed in to Terraform Registry with GitHub account
- [ ] GitHub account has access to `vergecloud` organization
- [ ] Required permissions granted to Terraform Registry app

### Publishing Steps
- [ ] Navigate to "Publish" > "Provider"
- [ ] Select `vergecloud` organization
- [ ] Select `terraform-provider-vergecloud` repository
- [ ] Complete publishing wizard
- [ ] Verify webhook is created

### Post-Publishing Verification
- [ ] Provider appears in Terraform Registry
- [ ] Provider page loads correctly
- [ ] Documentation renders properly
- [ ] Download links work
- [ ] Version information is correct

## 🔍 Post-Publishing Tasks

### Monitoring
- [ ] Monitor provider downloads
- [ ] Check for user feedback/issues
- [ ] Monitor security advisories
- [ ] Track usage statistics

### Maintenance
- [ ] Set up automated dependency updates
- [ ] Configure issue templates
- [ ] Set up community guidelines
- [ ] Plan regular release schedule

### Documentation
- [ ] Update main README with registry link
- [ ] Create usage examples
- [ ] Write blog post/announcement
- [ ] Update project documentation

## 🆘 Troubleshooting

### Common Issues
- [ ] GPG signing errors → Check key configuration and passphrase
- [ ] Missing release assets → Verify GoReleaser configuration
- [ ] Registry webhook issues → Use "Resync" button in provider settings
- [ ] Documentation rendering issues → Check markdown syntax and structure

### Support Resources
- [ ] Terraform Registry FAQ: https://registry.terraform.io/faq
- [ ] Publishing documentation: https://developer.hashicorp.com/terraform/registry/providers/publishing
- [ ] HashiCorp support: terraform-registry@hashicorp.com

## ✅ Final Verification

Before marking as complete, verify:

- [ ] Provider is live on Terraform Registry
- [ ] Provider can be installed via `terraform init`
- [ ] Basic provider functionality works
- [ ] Documentation is accessible and accurate
- [ ] All required assets are present and valid

## 🎉 Success!

Once all items are checked, your VergeCloud Terraform Provider is successfully published to the Terraform Registry!

### Next Steps:
1. Announce the release to your community
2. Monitor for user feedback and issues
3. Plan future releases and improvements
4. Consider contributing to the Terraform ecosystem

---

**Note**: Keep this checklist updated as requirements change or new best practices emerge.
