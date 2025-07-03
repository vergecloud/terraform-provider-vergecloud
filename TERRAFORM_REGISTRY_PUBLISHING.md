# Publishing VergeCloud Terraform Provider to Terraform Registry

This guide walks you through the process of publishing the VergeCloud Terraform Provider to the official Terraform Registry.

## Prerequisites

### 1. Repository Requirements ✅

- [x] Repository name: `terraform-provider-vergecloud` ✅
- [x] Repository is public ✅
- [x] Repository is owned by `vergecloud` organization ✅

### 2. Required Files ✅

- [x] `terraform-registry-manifest.json` - Registry metadata ✅
- [x] `.goreleaser.yml` - Release configuration ✅
- [x] `.github/workflows/release.yml` - Automated releases ✅
- [x] Documentation in `docs/` directory ✅

### 3. GPG Signing Key Setup

You need to create and configure a GPG key for signing releases:

#### Step 1: Generate GPG Key

```bash
# Generate a new GPG key (use RSA, not ECC)
gpg --full-generate-key

# Choose:
# - RSA and RSA (default)
# - 4096 bits
# - Key does not expire (or set appropriate expiration)
# - Provide your name and email
```

#### Step 2: Export Public Key

```bash
# List your keys to get the Key ID
gpg --list-secret-keys --keyid-format LONG

# Export the public key (replace KEY_ID with your actual key ID)
gpg --armor --export KEY_ID > public_key.asc
```

#### Step 3: Add Public Key to Terraform Registry

1. Go to [Terraform Registry](https://registry.terraform.io/)
2. Sign in with your GitHub account
3. Navigate to [User Settings > Signing Keys](https://registry.terraform.io/settings/gpg-keys)
4. Add your public key for the `vergecloud` organization

### 4. GitHub Secrets Configuration

Configure the following secrets in your GitHub repository:

#### Required Secrets

1. **GPG_PRIVATE_KEY**
   ```bash
   # Export your private key (replace KEY_ID with your actual key ID)
   gpg --armor --export-secret-keys KEY_ID
   ```
   Copy the entire output (including `-----BEGIN PGP PRIVATE KEY BLOCK-----` and `-----END PGP PRIVATE KEY BLOCK-----`)

2. **PASSPHRASE**
   - The passphrase for your GPG private key

#### Optional Secrets (for enhanced workflows)

3. **TERRAFORM_REGISTRY_TOKEN** - For automated registry sync (if available)
4. **CODECOV_TOKEN** - For code coverage reporting

### 5. Repository Settings

1. Go to your repository settings
2. Navigate to "Secrets and variables" > "Actions"
3. Add the required secrets listed above

## Publishing Process

### Step 1: Prepare for Release

1. **Ensure all tests pass**:
   ```bash
   # Run the validation script
   ./scripts/validate-workflows.sh
   ```

2. **Update version in relevant files** (if needed):
   - Update any version references in documentation
   - Ensure CHANGELOG.md is updated

3. **Generate and commit documentation**:
   ```bash
   go generate ./...
   git add docs/
   git commit -m "docs: update provider documentation"
   ```

### Step 2: Create a Release

#### Option A: Automated Release (Recommended)

1. **Create and push a version tag**:
   ```bash
   # Create a new version tag (must follow semantic versioning)
   git tag v1.0.0
   git push origin v1.0.0
   ```

2. **Monitor the release workflow**:
   - Go to GitHub Actions in your repository
   - Watch the "Release" workflow complete
   - Verify all assets are created correctly

#### Option B: Manual Release

1. **Use GoReleaser locally**:
   ```bash
   # Set your GitHub token
   export GITHUB_TOKEN="your_github_token"
   
   # Create and push tag
   git tag v1.0.0
   git push origin v1.0.0
   
   # Run GoReleaser
   goreleaser release --clean
   ```

### Step 3: Verify Release Assets

After the release is created, verify these files are present:

- `terraform-provider-vergecloud_1.0.0_linux_amd64.zip`
- `terraform-provider-vergecloud_1.0.0_darwin_amd64.zip`
- `terraform-provider-vergecloud_1.0.0_windows_amd64.zip`
- `terraform-provider-vergecloud_1.0.0_SHA256SUMS`
- `terraform-provider-vergecloud_1.0.0_SHA256SUMS.sig`
- `terraform-provider-vergecloud_1.0.0_manifest.json`

### Step 4: Publish to Terraform Registry

1. **Sign in to Terraform Registry**:
   - Go to [registry.terraform.io](https://registry.terraform.io/)
   - Sign in with the GitHub account that has access to the `vergecloud` organization

2. **Publish the provider**:
   - Click "Publish" > "Provider"
   - Select the `vergecloud` organization
   - Select the `terraform-provider-vergecloud` repository
   - Follow the prompts to complete publishing

3. **Verify webhook creation**:
   - The registry will create a webhook on your repository
   - Future releases will automatically sync to the registry

## Post-Publishing

### Automatic Updates

Once published, the Terraform Registry will automatically detect new releases via the webhook. Simply create new version tags to publish updates.

### Documentation Updates

The registry will automatically pull documentation from your `docs/` directory. Ensure your documentation is always up-to-date before releasing.

### Monitoring

- Monitor your provider's page on the Terraform Registry
- Check download statistics and user feedback
- Respond to issues and feature requests

## Troubleshooting

### Common Issues

1. **GPG Signing Errors**:
   - Ensure your GPG key is properly configured
   - Verify the passphrase is correct
   - Check that the key hasn't expired

2. **Missing Release Assets**:
   - Check the GoReleaser configuration
   - Verify the GitHub Actions workflow completed successfully
   - Ensure all required files are included in the release

3. **Registry Webhook Issues**:
   - Use the "Resync" button on the provider settings page
   - Remove any existing webhooks for registry.terraform.io first

### Support

If you encounter issues:

1. Check the [Terraform Registry FAQ](https://registry.terraform.io/faq)
2. Contact HashiCorp support at terraform-registry@hashicorp.com
3. Review the [publishing documentation](https://developer.hashicorp.com/terraform/registry/providers/publishing)

## Security Considerations

- Keep your GPG private key secure
- Use strong passphrases
- Regularly rotate your GitHub tokens
- Monitor your provider for security vulnerabilities
- Follow semantic versioning for releases

## Best Practices

1. **Version Management**:
   - Use semantic versioning (v1.2.3)
   - Tag releases consistently
   - Maintain a CHANGELOG.md

2. **Documentation**:
   - Keep documentation up-to-date
   - Provide clear examples
   - Document breaking changes

3. **Testing**:
   - Run comprehensive tests before releases
   - Use acceptance tests for critical functionality
   - Test across multiple Terraform versions

4. **Community**:
   - Respond to issues promptly
   - Accept community contributions
   - Maintain backward compatibility when possible
