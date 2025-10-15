# Minimal VergeCloud Terraform Example

This example shows the smallest working configuration using the VergeCloud provider:
- Configures the provider with an API token and endpoint
- Adopts an existing domain (zone) and creates a single A record (www) under it

Directory: `examples/minimal/`

## Prerequisites
- Terraform v1.3+ installed
- A VergeCloud API token

## Quick start (using the published provider)
1. Change into the example directory:
   ```sh
   cd examples/minimal
   ```
2. Provide inputs (either as environment variables or via a tfvars file):
   ```sh
   export TF_VAR_vergecloud_api_token="<YOUR_TOKEN>"
   export TF_VAR_domain_name="example.com"
   ```
   Alternatively, create a `terraform.tfvars` file:
   ```hcl
   vergecloud_api_token = "<YOUR_TOKEN>"
   domain_name          = "example.com"
   ```
3. Initialize and apply:
   ```sh
   terraform init
   terraform apply
   ```
4. Destroy when done:
   ```sh
   terraform destroy
   ```

## Running with a local provider binary (no Terraform Registry)
If you have a locally built provider binary and want to run without downloading from the registry, you can set up a local plugin mirror.

1. Build or obtain the provider binary (example):
   ```sh
   # from the repo root
   go build -o ./bin/terraform-provider-vergecloud_v1.0.0
   ```
   Note: Use your actual version and platform. The filename should follow `terraform-provider-<name>_v<VERSION>`.

2. Create the local plugin directory structure (replace VERSION, OS, ARCH):
   ```sh
   cd examples/minimal
   mkdir -p .terraform/plugins/registry.terraform.io/vergecloud/vergecloud/1.0.0/darwin_arm64
   # For Linux on amd64, use linux_amd64; for macOS on Intel, use darwin_amd64.
   ```

3. Copy the provider binary into the directory:
   ```sh
   cp ../..//bin/terraform-provider-vergecloud_v1.0.0 .terraform/plugins/registry.terraform.io/vergecloud/vergecloud/1.0.0/darwin_arm64/
   chmod +x .terraform/plugins/registry.terraform.io/vergecloud/vergecloud/1.0.0/darwin_arm64/terraform-provider-vergecloud_v1.0.0
   ```

4. Configure Terraform to use the local mirror by creating `~/.terraformrc` (CLI config):
   ```hcl
   provider_installation {
     filesystem_mirror {
       path = "$PWD/.terraform/plugins"
     }
     direct {
       exclude = ["registry.terraform.io/*/*"]
     }
   }
   ```

5. Ensure the example’s `required_providers` version matches your local binary version (edit `examples/minimal/main.tf` if needed), then initialize using the local plugins directory:
   ```sh
   terraform init -plugin-dir=".terraform/plugins"
   ```

6. Provide inputs and run:
   ```sh
   export TF_VAR_vergecloud_api_token="<YOUR_TOKEN>"
   export TF_VAR_domain_name="example.com"
   terraform apply
   ```

Tips:
- Determine your OS/arch with:
  ```sh
  go env GOOS GOARCH
  ```
- Directory path segments are case-sensitive: use `<OS>_<ARCH>` like `darwin_arm64`, `linux_amd64`.
- If you change the provider version or platform, update both the directory path and the binary filename accordingly.

## Files
- `main.tf` – Minimal configuration with variables, provider, resources, and an output.

## Cleanup
Run `terraform destroy` from `examples/minimal/` to remove the created resources.

## Importing existing resources (domain and DNS record)

Before importing, ensure the resource blocks in `examples/minimal/main.tf` match these addresses:
- `resource "vergecloud_domain" "this" { ... }`
- `resource "vergecloud_dns_record" "www" { ... }`

Import an existing domain into Terraform state:

```sh
terraform import vergecloud_domain.this example.com
```

Import an existing DNS record into Terraform state (requires the record ID):

Note: Use a colon (:) between the domain name and record ID.

```sh
terraform import vergecloud_dns_record.www example.com:<record_id>
```

### Discovering DNS record IDs
You can use the data source to list records and find IDs:

```hcl
data "vergecloud_dns_records" "all" {
  domain_name = "example.com"
}

output "dns_record_ids" {
  value = [for r in data.vergecloud_dns_records.all.records : r.id]
}
```

Then run `terraform plan` to print the IDs.

### Common import/address pitfalls
- Import expects a full resource address (`type.name`), not just the type.
  - Correct: `vergecloud_domain.this`
  - Incorrect: `vergecloud_domain`
- Ensure the resource block exists in your configuration before importing.
- If using `count`, `for_each`, or modules, include the index/key/module path in the address.