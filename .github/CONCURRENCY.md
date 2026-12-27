# GitHub Actions Concurrency Control

This document explains the concurrency controls implemented across all GitHub Actions workflows in the VergeCloud Terraform Provider repository.

## Overview

Concurrency controls prevent multiple workflow runs from interfering with each other, reduce resource usage, and ensure consistent behavior. Each workflow has been configured with appropriate concurrency settings based on its specific requirements and safety considerations.

## Workflow Concurrency Configuration

### 1. CI Workflow (`test.yml`)

```yaml
concurrency:
  group: ci-${{ github.ref }}
  cancel-in-progress: ${{ github.ref != 'refs/heads/main' }}
```

**Strategy**: Smart cancellation based on branch type
- **Group**: `ci-{branch/tag/PR}`
- **Cancel-in-progress**: `true` for PRs and feature branches, `false` for main branch
- **Rationale**: 
  - Allows cancellation of outdated CI runs on PRs when new commits are pushed
  - Preserves main branch CI runs for complete test coverage and historical data
  - Prevents resource waste from running tests on superseded code

### 2. Acceptance Tests (`acceptance-tests.yml`)

```yaml
concurrency:
  group: acceptance-tests-${{ github.ref }}
  cancel-in-progress: false
```

**Strategy**: Never cancel acceptance tests
- **Group**: `acceptance-tests-{branch/tag/PR}`
- **Cancel-in-progress**: `false`
- **Rationale**:
  - Acceptance tests are expensive and time-consuming
  - Provide valuable feedback even if superseded
  - Avoid wasting cloud resources and test environments
  - Complete runs help identify flaky tests

### 3. Release Workflow (`release.yml`)

```yaml
concurrency:
  group: release
  cancel-in-progress: false
  queue: max
```

**Strategy**: Global release lock with no cancellation; `queue: max` keeps up to 100 waiting runs, and GitHub cancels any beyond that
- **Group**: `release` (global across all releases)
- **Cancel-in-progress**: `false`
- **Rationale**:
  - Critical safety measure to prevent partial/corrupted releases
  - Ensures only one release can run at a time
  - Prevents race conditions in release asset creation
  - Maintains release integrity and consistency

### 4. Documentation (`docs.yml`)

```yaml
concurrency:
  group: docs-${{ github.ref }}
  cancel-in-progress: true
```

**Strategy**: Aggressive cancellation for fast iteration
- **Group**: `docs-{branch/tag/PR}`
- **Cancel-in-progress**: `true`
- **Rationale**:
  - Documentation generation is fast and safe to cancel
  - Enables quick iteration on documentation changes
  - No risk of data corruption or resource waste
  - Latest changes always take priority

### 5. Security Scanning (`security.yml`)

```yaml
concurrency:
  group: security-${{ github.ref }}
  cancel-in-progress: ${{ github.event_name == 'pull_request' }}
```

**Strategy**: Conditional cancellation based on trigger
- **Group**: `security-{branch/tag/PR}`
- **Cancel-in-progress**: `true` for PRs, `false` for scheduled/push events
- **Rationale**:
  - Allow cancellation for PR updates to save resources
  - Preserve scheduled security scans for comprehensive coverage
  - Ensure main branch security scans complete for audit trails
  - Balance between resource efficiency and security coverage

### 6. Stale Management (`stale.yml`)

```yaml
concurrency:
  group: stale-management
  cancel-in-progress: false
```

**Strategy**: Sequential execution only
- **Group**: `stale-management` (global)
- **Cancel-in-progress**: `false`
- **Rationale**:
  - Prevents conflicts in issue/PR state management
  - Ensures consistent stale labeling and closing
  - Avoids race conditions in GitHub API calls
  - Maintains data integrity for issue management

### 7. Example Validation (`examples.yml`)

```yaml
concurrency:
  group: examples-${{ github.ref }}
  cancel-in-progress: true
```

**Strategy**: Cancel superseded runs
- **Group**: `examples-{branch/tag/PR}`
- **Cancel-in-progress**: `true`
- **Rationale**: Validation is fast and only the latest commit matters

## Benefits of These Concurrency Controls

### Resource Optimization
- **Reduced CI minutes**: Cancelling superseded runs saves compute resources
- **Lower API usage**: Prevents redundant GitHub API calls
- **Efficient runner utilization**: Frees up runners for other workflows

### Improved Developer Experience
- **Faster feedback**: Latest changes get priority in CI queues
- **Reduced noise**: Fewer notifications from cancelled outdated runs
- **Clearer status**: Focus on relevant workflow results

### Safety and Reliability
- **Release integrity**: Prevents partial releases and corruption
- **Data consistency**: Avoids race conditions in critical workflows
- **Audit compliance**: Ensures complete security scan coverage

## Monitoring and Troubleshooting

### Checking Concurrency Status
1. Go to the **Actions** tab in the repository
2. Look for workflows with "⏸️ Queued" or "🔄 In progress" status
3. Check the workflow run details for concurrency information

### Common Scenarios

#### Scenario 1: PR Updates
- **Behavior**: New commits cancel previous CI and docs runs
- **Expected**: Only the latest commit's workflows run
- **Troubleshooting**: If old runs don't cancel, check the concurrency group configuration

#### Scenario 2: Release Conflicts
- **Behavior**: Only one release can run at a time
- **Expected**: Subsequent releases wait in queue
- **Troubleshooting**: Check for stuck release workflows if new releases don't start

#### Scenario 3: Security Scan Overlap
- **Behavior**: PR scans cancel, scheduled scans complete
- **Expected**: Scheduled scans provide comprehensive coverage
- **Troubleshooting**: Verify event_name conditions if behavior is unexpected

## Best Practices

### When Modifying Concurrency Controls
1. **Test thoroughly**: Use workflow_dispatch to test concurrency behavior
2. **Consider safety**: Err on the side of caution for critical workflows
3. **Document changes**: Update this file when modifying concurrency settings
4. **Monitor impact**: Watch for unexpected queuing or cancellation behavior

### Workflow Design Guidelines
1. **Use descriptive group names**: Include workflow purpose and scope
2. **Consider resource impact**: Expensive workflows should rarely cancel
3. **Think about safety**: Critical workflows should never cancel
4. **Plan for scale**: Consider behavior with many concurrent PRs

## Recent Fixes Applied

### Go Setup Actions Added
During the concurrency control implementation, we identified and fixed missing Go setup actions across all workflows:

- **CI Workflow**: Added `./.github/actions/setup-go-private` to all jobs using Go commands
- **Acceptance Tests**: Added `./.github/actions/setup-go-private` to all test jobs
- **Release Workflow**: Added `./.github/actions/setup-go-private` to pre-release test job
- **Documentation**: Added `./.github/actions/setup-go-private` to docs generation and validation jobs
- **Security Scanning**: Added `./.github/actions/setup-go-private` to all security analysis jobs

All Go setup actions include:
- Go version from environment variable (`${{ env.GO_VERSION }}`)
- Caching enabled for improved performance
- Consistent configuration across all workflows

### Security and Linting Fixes
Fixed multiple issues with security scanning and linting:

- **golangci-lint**: Updated configuration to remove deprecated options (`skip-pkg-cache`, `skip-build-cache`, `version`, `uniq-by-line`, `check-shadowing`, `min-confidence`)
- **SARIF uploads**: Made conditional on file existence and added `continue-on-error` for repositories without Code Security enabled
- **gosec scanning**: Improved error handling and output formatting
- **Trivy scanning**: Enhanced reliability with proper file checks

### Code Security Requirements
**Note**: SARIF file uploads require GitHub Code Security to be enabled. If not enabled:
- Security scans will still run and generate reports
- SARIF uploads will fail gracefully with `continue-on-error: true`
- Artifacts will still be uploaded for manual review
- Enable Code Security in repository settings for full integration

## Future Considerations

### Potential Improvements
- **Dynamic concurrency**: Adjust based on repository activity
- **Priority queuing**: Higher priority for certain types of changes
- **Resource-aware scheduling**: Consider runner availability
- **Cross-workflow coordination**: Coordinate between related workflows

### Monitoring Metrics
- Track workflow queue times and cancellation rates
- Monitor resource usage and cost impact
- Measure developer feedback loop times
- Analyze workflow success/failure patterns

---

For questions or suggestions about concurrency controls, please open an issue or discussion in the repository.
