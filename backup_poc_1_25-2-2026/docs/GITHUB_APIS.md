# GitHub APIs Reference

This document provides a comprehensive reference for all GitHub APIs used in the GitHub Streaming Backup & Restore tool, including detailed explanations, request/response formats, and sequence diagrams.

## Table of Contents

1. [Overview](#overview)
2. [Authentication APIs](#authentication-apis)
3. [Repository APIs](#repository-apis)
4. [Git Protocol APIs](#git-protocol-apis)
5. [Complete Workflow Sequence Diagrams](#complete-workflow-sequence-diagrams)
6. [API Rate Limits](#api-rate-limits)
7. [Error Handling](#error-handling)
8. [Best Practices](#best-practices)

---

## Overview

The tool uses three categories of GitHub APIs:

1. **Authentication APIs** - GitHub App authentication with JWT and installation tokens
2. **Repository APIs** - GitHub REST API v3 for repository metadata, branches, tags
3. **Git Protocol APIs** - Git Smart HTTP Protocol for packfile streaming

### API Base URLs

```
GitHub REST API:     https://api.github.com
Git Protocol:        https://github.com/{owner}/{repo}.git
```

### Authentication Methods

- **GitHub App JWT**: For initial authentication (10-minute validity)
- **Installation Token**: For all API and Git operations (1-hour validity)
- **Basic Auth**: For Git protocol operations (uses installation token)

---

## Authentication APIs

### 1. Create Installation Access Token

**Purpose**: Exchange GitHub App JWT for an installation access token

**Endpoint**: `POST https://api.github.com/app/installations/{installation_id}/access_tokens`

**Authentication**: Bearer token (JWT)

**Used In**: `auth.go` → `getInstallationToken()`

#### Request

```http
POST /app/installations/{installation_id}/access_tokens HTTP/1.1
Host: api.github.com
Authorization: Bearer {jwt_token}
Accept: application/vnd.github.v3+json
Content-Length: 0
```

**Headers**:
- `Authorization`: Bearer token with GitHub App JWT (10-minute validity)
- `Accept`: API version specification (`application/vnd.github.v3+json`)

**Path Parameters**:
- `installation_id` (string): GitHub App installation ID (from config)

**Body**: Empty (no request body)

#### Response

**Success (201 Created)**:
```json
{
  "token": "ghs_1234567890abcdefghijklmnopqrstuvwxyz",
  "expires_at": "2026-02-24T12:34:56Z",
  "permissions": {
    "contents": "write",
    "metadata": "read"
  },
  "repository_selection": "all"
}
```

**Response Fields**:
- `token` (string): Installation access token (use for all subsequent API calls)
- `expires_at` (string): ISO 8601 timestamp when token expires (typically 1 hour)
- `permissions` (object): Granted permissions for this installation
- `repository_selection` (string): Scope of repository access ("all" or "selected")

**Error (401 Unauthorized)**:
```json
{
  "message": "Bad credentials",
  "documentation_url": "https://docs.github.com/rest"
}
```

#### Code Implementation

```go
// Location: auth.go
func getInstallationToken(ctx context.Context, installationID, jwtToken string) (string, error) {
    url := fmt.Sprintf("https://api.github.com/app/installations/%s/access_tokens", installationID)

    req, err := http.NewRequestWithContext(ctx, "POST", url, nil)
    if err != nil {
        return "", err
    }

    req.Header.Set("Authorization", "Bearer "+jwtToken)
    req.Header.Set("Accept", "application/vnd.github.v3+json")

    client := &http.Client{Timeout: 30 * time.Second}
    resp, err := client.Do(req)
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusCreated {
        var buf bytes.Buffer
        buf.ReadFrom(resp.Body)
        return "", fmt.Errorf("failed to get installation token: %s - %s", resp.Status, buf.String())
    }

    var result struct {
        Token     string    `json:"token"`
        ExpiresAt time.Time `json:"expires_at"`
    }

    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", err
    }

    return result.Token, nil
}
```

#### Sequence Diagram

```
┌─────────┐                   ┌──────────────┐                 ┌─────────────┐
│   App   │                   │  auth.go     │                 │  GitHub API │
└────┬────┘                   └──────┬───────┘                 └──────┬──────┘
     │                               │                                │
     │  1. Load private key          │                                │
     │──────────────────────────────>│                                │
     │                               │                                │
     │  2. Generate JWT (RS256)      │                                │
     │──────────────────────────────>│                                │
     │     iat: now                  │                                │
     │     exp: now + 10 min         │                                │
     │     iss: app_id               │                                │
     │                               │                                │
     │                               │  3. POST /app/installations/   │
     │                               │     {id}/access_tokens         │
     │                               │  Authorization: Bearer {JWT}   │
     │                               │──────────────────────────────>│
     │                               │                                │
     │                               │  4. 201 Created                │
     │                               │  {                             │
     │                               │    "token": "ghs_...",        │
     │                               │    "expires_at": "..."        │
     │                               │  }                             │
     │                               │<──────────────────────────────│
     │                               │                                │
     │  5. Return installation token │                                │
     │<──────────────────────────────│                                │
     │                               │                                │
```

#### JWT Generation Details

**Algorithm**: RS256 (RSA Signature with SHA-256)

**Claims**:
```json
{
  "iat": 1708776896,      // Issued at (Unix timestamp)
  "exp": 1708777496,      // Expires at (Unix timestamp, iat + 10 minutes)
  "iss": "123456"         // Issuer (GitHub App ID)
}
```

**Private Key Formats Supported**:
- PKCS#1 (RSA PRIVATE KEY)
- PKCS#8 (PRIVATE KEY)

**Token Validity**:
- JWT: 10 minutes maximum
- Installation Token: 1 hour (set by GitHub)

#### Error Scenarios

| Status Code | Error Message | Solution |
|------------|--------------|----------|
| 401 Unauthorized | Bad credentials | Check JWT signature and App ID |
| 401 Unauthorized | JWT has expired | Generate new JWT (max 10 min) |
| 404 Not Found | Installation not found | Verify installation ID |
| 403 Forbidden | GitHub App suspended | Check app status in GitHub |

#### Rate Limits

- **JWT Generation**: No rate limit (local operation)
- **Token Exchange**: 5,000 requests per hour per installation

---

## Repository APIs

### 2. List Branches

**Purpose**: Fetch all branches with their commit SHAs

**Endpoint**: `GET https://api.github.com/repos/{owner}/{repo}/branches`

**Authentication**: Installation token (via OAuth2)

**Used In**: `backup.go` → `getRefsWithSHAs()`, `restore.go` → `restoreRepo()`

#### Request

```http
GET /repos/{owner}/{repo}/branches?per_page=100&page=1 HTTP/1.1
Host: api.github.com
Authorization: Bearer {installation_token}
Accept: application/vnd.github.v3+json
```

**Headers**:
- `Authorization`: Bearer token with installation access token
- `Accept`: API version specification

**Path Parameters**:
- `owner` (string): Repository owner (organization or user)
- `repo` (string): Repository name

**Query Parameters**:
- `per_page` (integer): Results per page (max 100, default 30)
- `page` (integer): Page number for pagination (default 1)
- `protected` (boolean): Filter by protection status (optional)

#### Response

**Success (200 OK)**:
```json
[
  {
    "name": "main",
    "commit": {
      "sha": "7fd1a60b01f91b314f59955a4e4d4e80d8edf11d",
      "url": "https://api.github.com/repos/owner/repo/commits/7fd1a60..."
    },
    "protected": false,
    "protection": {
      "enabled": false
    }
  },
  {
    "name": "feature/test-feature",
    "commit": {
      "sha": "abc123def456789012345678901234567890abcd",
      "url": "https://api.github.com/repos/owner/repo/commits/abc123..."
    },
    "protected": false,
    "protection": {
      "enabled": false
    }
  }
]
```

**Response Fields**:
- `name` (string): Branch name
- `commit.sha` (string): Full 40-character commit SHA-1 hash
- `commit.url` (string): API URL for commit details
- `protected` (boolean): Whether branch is protected
- `protection` (object): Protection settings (if any)

**Pagination Headers**:
```http
Link: <https://api.github.com/repos/owner/repo/branches?page=2>; rel="next",
      <https://api.github.com/repos/owner/repo/branches?page=10>; rel="last"
```

#### Code Implementation

```go
// Location: backup.go and restore.go
// Using github.com/google/go-github/v57/github SDK

// Get all branches with pagination
opts := &github.BranchListOptions{
    ListOptions: github.ListOptions{PerPage: 100},
}
for {
    branches, resp, err := client.Repositories.ListBranches(
        ctx, 
        config.SourceOwner, 
        config.SourceRepo, 
        opts,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to list branches: %w", err)
    }
    
    for _, branch := range branches {
        refMap["refs/heads/"+branch.GetName()] = branch.GetCommit().GetSHA()
    }
    
    if resp.NextPage == 0 {
        break  // No more pages
    }
    opts.Page = resp.NextPage
}
```

#### Sequence Diagram

```
┌──────────┐              ┌────────────┐              ┌─────────────┐
│ backup.go│              │ GitHub SDK │              │  GitHub API │
└────┬─────┘              └─────┬──────┘              └──────┬──────┘
     │                          │                            │
     │  ListBranches(page=1)    │                            │
     │─────────────────────────>│  GET /repos/{owner}/{repo}/│
     │                          │  branches?per_page=100     │
     │                          │  Authorization: Bearer ... │
     │                          │───────────────────────────>│
     │                          │                            │
     │                          │  200 OK                    │
     │                          │  [{name, commit.sha}, ...] │
     │                          │  Link: rel="next" page=2   │
     │                          │<───────────────────────────│
     │  branches[]              │                            │
     │<─────────────────────────│                            │
     │                          │                            │
     │  ListBranches(page=2)    │                            │
     │─────────────────────────>│  GET .../branches?page=2   │
     │                          │───────────────────────────>│
     │                          │  200 OK [...]              │
     │                          │<───────────────────────────│
     │  branches[]              │                            │
     │<─────────────────────────│                            │
     │                          │                            │
     │  (repeat until NextPage=0)                            │
     │                          │                            │
```

---

### 3. List Tags

**Purpose**: Fetch all tags with their commit SHAs

**Endpoint**: `GET https://api.github.com/repos/{owner}/{repo}/tags`

**Authentication**: Installation token (via OAuth2)

**Used In**: `backup.go` → `getRefsWithSHAs()`, `restore.go` → `restoreRepo()`

#### Request

```http
GET /repos/{owner}/{repo}/tags?per_page=100&page=1 HTTP/1.1
Host: api.github.com
Authorization: Bearer {installation_token}
Accept: application/vnd.github.v3+json
```

**Headers**:
- `Authorization`: Bearer token with installation access token
- `Accept`: API version specification

**Path Parameters**:
- `owner` (string): Repository owner
- `repo` (string): Repository name

**Query Parameters**:
- `per_page` (integer): Results per page (max 100)
- `page` (integer): Page number for pagination

#### Response

**Success (200 OK)**:
```json
[
  {
    "name": "v1.0.0",
    "commit": {
      "sha": "c5b97d5ae6c19d5c5df71a34c7fbeeda2479ccbc",
      "url": "https://api.github.com/repos/owner/repo/commits/c5b97d5..."
    },
    "zipball_url": "https://github.com/owner/repo/archive/v1.0.0.zip",
    "tarball_url": "https://github.com/owner/repo/archive/v1.0.0.tar.gz",
    "node_id": "MDM6UmVmMTI5NjI2OTo..."
  },
  {
    "name": "v0.9.0",
    "commit": {
      "sha": "def456789012345678901234567890abcdef1234",
      "url": "https://api.github.com/repos/owner/repo/commits/def456..."
    },
    "zipball_url": "https://github.com/owner/repo/archive/v0.9.0.zip",
    "tarball_url": "https://github.com/owner/repo/archive/v0.9.0.tar.gz",
    "node_id": "MDM6UmVmMTI5NjI2OTo..."
  }
]
```

**Response Fields**:
- `name` (string): Tag name (e.g., "v1.0.0")
- `commit.sha` (string): Commit SHA that the tag points to
- `commit.url` (string): API URL for commit details
- `zipball_url` (string): URL to download repository as ZIP at this tag
- `tarball_url` (string): URL to download repository as tarball at this tag
- `node_id` (string): Global node ID for GraphQL

**Note**: This returns lightweight tags. For annotated tags, the SHA points to the tag object, not the commit.

#### Code Implementation

```go
// Location: backup.go and restore.go

// Get all tags with pagination
tagOpts := &github.ListOptions{PerPage: 100}
for {
    tags, resp, err := client.Repositories.ListTags(
        ctx, 
        config.SourceOwner, 
        config.SourceRepo, 
        tagOpts,
    )
    if err != nil {
        return nil, fmt.Errorf("failed to list tags: %w", err)
    }
    
    for _, tag := range tags {
        refMap["refs/tags/"+tag.GetName()] = tag.GetCommit().GetSHA()
    }
    
    if resp.NextPage == 0 {
        break
    }
    tagOpts.Page = resp.NextPage
}
```

---

### 4. Get Branch

**Purpose**: Fetch a specific branch and its commit SHA

**Endpoint**: `GET https://api.github.com/repos/{owner}/{repo}/branches/{branch}`

**Authentication**: Installation token (via OAuth2)

**Used In**: `backup.go` → `getRefsWithSHAs()` (when `BackupAllRefs=false`)

#### Request

```http
GET /repos/{owner}/{repo}/branches/{branch} HTTP/1.1
Host: api.github.com
Authorization: Bearer {installation_token}
Accept: application/vnd.github.v3+json
```

**Path Parameters**:
- `owner` (string): Repository owner
- `repo` (string): Repository name
- `branch` (string): Branch name (e.g., "main" or "master")

#### Response

**Success (200 OK)**:
```json
{
  "name": "main",
  "commit": {
    "sha": "7fd1a60b01f91b314f59955a4e4d4e80d8edf11d",
    "node_id": "MDY6Q29tbWl0MTA...",
    "commit": {
      "author": {
        "name": "John Doe",
        "email": "john@example.com",
        "date": "2026-02-24T10:00:00Z"
      },
      "committer": {
        "name": "John Doe",
        "email": "john@example.com",
        "date": "2026-02-24T10:00:00Z"
      },
      "message": "Initial commit",
      "tree": {
        "sha": "abc123...",
        "url": "https://api.github.com/repos/owner/repo/git/trees/abc123..."
      }
    },
    "url": "https://api.github.com/repos/owner/repo/commits/7fd1a60...",
    "html_url": "https://github.com/owner/repo/commit/7fd1a60..."
  },
  "protected": false,
  "_links": {
    "self": "https://api.github.com/repos/owner/repo/branches/main",
    "html": "https://github.com/owner/repo/tree/main"
  }
}
```

**Error (404 Not Found)**:
```json
{
  "message": "Branch not found",
  "documentation_url": "https://docs.github.com/rest/branches/branches"
}
```

#### Code Implementation

```go
// Location: backup.go

// Try to get main branch
branch, _, err := client.Repositories.GetBranch(
    ctx, 
    config.SourceOwner, 
    config.SourceRepo, 
    "main", 
    0,  // followRedirects: 0 = no redirects
)
if err == nil {
    refMap["refs/heads/main"] = branch.GetCommit().GetSHA()
} else {
    // Fallback to master if main doesn't exist
    branch, _, err := client.Repositories.GetBranch(
        ctx, 
        config.SourceOwner, 
        config.SourceRepo, 
        "master", 
        0,
    )
    if err == nil {
        refMap["refs/heads/master"] = branch.GetCommit().GetSHA()
    } else {
        return nil, fmt.Errorf("neither 'main' nor 'master' branch found")
    }
}
```

---

### 5. Get Repository

**Purpose**: Check if a repository exists

**Endpoint**: `GET https://api.github.com/repos/{owner}/{repo}`

**Authentication**: Installation token (via OAuth2)

**Used In**: `repository.go` → `createRepo()`

#### Request

```http
GET /repos/{owner}/{repo} HTTP/1.1
Host: api.github.com
Authorization: Bearer {installation_token}
Accept: application/vnd.github.v3+json
```

**Path Parameters**:
- `owner` (string): Repository owner
- `repo` (string): Repository name

#### Response

**Success (200 OK)** - Repository exists:
```json
{
  "id": 123456789,
  "node_id": "MDEwOlJlcG9zaXRvcnkxMjM0NTY3ODk=",
  "name": "repo-name",
  "full_name": "owner/repo-name",
  "private": false,
  "owner": {
    "login": "owner",
    "id": 12345,
    "type": "Organization"
  },
  "html_url": "https://github.com/owner/repo-name",
  "description": "Repository description",
  "created_at": "2026-01-15T10:00:00Z",
  "updated_at": "2026-02-24T10:00:00Z",
  "pushed_at": "2026-02-24T09:30:00Z",
  "size": 1024,
  "stargazers_count": 42,
  "watchers_count": 42,
  "language": "Go",
  "default_branch": "main"
}
```

**Error (404 Not Found)** - Repository doesn't exist:
```json
{
  "message": "Not Found",
  "documentation_url": "https://docs.github.com/rest/repos/repos#get-a-repository"
}
```

#### Code Implementation

```go
// Location: repository.go

existingRepo, resp, err := client.Repositories.Get(
    ctx, 
    config.TargetOrg, 
    config.TargetRepo,
)

if err == nil && existingRepo != nil {
    log.Printf("Warning: Repository %s/%s already exists\n", 
        config.TargetOrg, config.TargetRepo)
    return nil  // Continue with existing repo
}

// Check if error is 404 (not found)
if resp != nil && resp.StatusCode != http.StatusNotFound {
    return fmt.Errorf("failed to check if repository exists: %w", err)
}

// Repository doesn't exist, proceed to create
```

---

### 6. Create Repository

**Purpose**: Create a new repository in an organization

**Endpoint**: `POST https://api.github.com/orgs/{org}/repos`

**Authentication**: Installation token (via OAuth2)

**Used In**: `repository.go` → `createRepo()`

#### Request

```http
POST /orgs/{org}/repos HTTP/1.1
Host: api.github.com
Authorization: Bearer {installation_token}
Accept: application/vnd.github.v3+json
Content-Type: application/json

{
  "name": "repo-name",
  "private": false,
  "description": "Optional description",
  "auto_init": false,
  "has_issues": true,
  "has_projects": true,
  "has_wiki": true
}
```

**Headers**:
- `Authorization`: Bearer token with installation access token
- `Accept`: API version specification
- `Content-Type`: Must be `application/json`

**Path Parameters**:
- `org` (string): Organization name

**Request Body**:
```json
{
  "name": "repo-name",          // Required: Repository name
  "private": false,             // Optional: Public (false) or private (true)
  "description": "...",         // Optional: Repository description
  "homepage": "https://...",    // Optional: URL with more information
  "auto_init": false,           // Optional: Create README.md
  "gitignore_template": "Go",   // Optional: .gitignore template
  "license_template": "mit",    // Optional: License template
  "allow_squash_merge": true,   // Optional: Allow squash merging
  "allow_merge_commit": true,   // Optional: Allow merge commits
  "allow_rebase_merge": true,   // Optional: Allow rebase merging
  "delete_branch_on_merge": false, // Optional: Auto-delete head branches
  "has_issues": true,           // Optional: Enable issues
  "has_projects": true,         // Optional: Enable projects
  "has_wiki": true              // Optional: Enable wiki
}
```

#### Response

**Success (201 Created)**:
```json
{
  "id": 987654321,
  "node_id": "MDEwOlJlcG9zaXRvcnk5ODc2NTQzMjE=",
  "name": "repo-name",
  "full_name": "org/repo-name",
  "private": false,
  "owner": {
    "login": "org",
    "id": 12345,
    "type": "Organization"
  },
  "html_url": "https://github.com/org/repo-name",
  "description": null,
  "created_at": "2026-02-24T10:00:00Z",
  "updated_at": "2026-02-24T10:00:00Z",
  "pushed_at": null,
  "size": 0,
  "default_branch": "main",
  "permissions": {
    "admin": true,
    "push": true,
    "pull": true
  }
}
```

**Error (422 Unprocessable Entity)** - Repository already exists:
```json
{
  "message": "Repository creation failed.",
  "errors": [
    {
      "resource": "Repository",
      "code": "custom",
      "field": "name",
      "message": "name already exists on this account"
    }
  ],
  "documentation_url": "https://docs.github.com/rest/repos/repos#create-an-organization-repository"
}
```

#### Code Implementation

```go
// Location: repository.go

repo := &github.Repository{
    Name:    github.String(config.TargetRepo),
    Private: github.Bool(false),
}

// Create new repository
createdRepo, resp, err := client.Repositories.Create(
    ctx, 
    config.TargetOrg,  // Organization name
    repo,              // Repository configuration
)
if err != nil {
    return fmt.Errorf("failed to create repository: %w", err)
}

// Wait for repository to be fully provisioned
time.Sleep(2 * time.Second)
```

#### Sequence Diagram

```
┌──────────────┐         ┌────────────┐         ┌─────────────┐
│repository.go │         │ GitHub SDK │         │  GitHub API │
└──────┬───────┘         └─────┬──────┘         └──────┬──────┘
       │                       │                       │
       │  1. Get(owner, repo)  │                       │
       │──────────────────────>│  GET /repos/{owner}/  │
       │                       │  {repo}               │
       │                       │──────────────────────>│
       │                       │                       │
       │                       │  404 Not Found        │
       │                       │<──────────────────────│
       │  404 error            │                       │
       │<──────────────────────│                       │
       │                       │                       │
       │  2. Create(org, repo) │                       │
       │──────────────────────>│  POST /orgs/{org}/    │
       │  {name, private}      │  repos                │
       │                       │  {name, private}      │
       │                       │──────────────────────>│
       │                       │                       │
       │                       │  201 Created          │
       │                       │  {id, name, ...}      │
       │                       │<──────────────────────│
       │  created repo         │                       │
       │<──────────────────────│                       │
       │                       │                       │
       │  3. Sleep(2 seconds)  │                       │
       │  (wait for provisioning)                      │
       │                       │                       │
```

---

## Git Protocol APIs

### 7. Git Upload Pack (Streaming Backup)

**Purpose**: Stream packfile containing all Git objects from a repository

**Endpoint**: `POST https://github.com/{owner}/{repo}.git/git-upload-pack`

**Authentication**: Basic Auth with installation token

**Used In**: `backup.go` → `streamBackup()`

**Protocol**: Git Smart HTTP Protocol v1 with side-band-64k capability

#### Request

```http
POST /{owner}/{repo}.git/git-upload-pack HTTP/1.1
Host: github.com
Authorization: Basic eC1hY2Nlc3MtdG9rZW46Z2hzXzEyMzQ1Njc4OTA=
Content-Type: application/x-git-upload-pack-request
User-Agent: git/github-backup-restore
Content-Length: {length}

{pkt-line formatted request}
```

**Headers**:
- `Authorization`: Basic Auth with username `x-access-token` and password `{installation_token}`
- `Content-Type`: Must be `application/x-git-upload-pack-request`
- `User-Agent`: Custom user agent string

**Path Parameters**:
- `owner` (string): Repository owner
- `repo` (string): Repository name

**Request Body** (pkt-line format):

```
0067want 7fd1a60b01f91b314f59955a4e4d4e80d8edf11d side-band-64k agent=git/github-backup-restore
0032want abc123def456789012345678901234567890abcd
0032want c5b97d5ae6c19d5c5df71a34c7fbeeda2479ccbc
0000
0009done
```

**Pkt-line Format**:
- Each line starts with 4-character hex length (includes the 4 characters itself)
- `0000` is a flush packet (end of section)
- First `want` line includes capabilities

**Capabilities Used**:
- `side-band-64k`: Enable multiplexed progress/error reporting
- `agent`: Identify client software

**Want Lines**:
- Each `want` line specifies a commit SHA to fetch
- All objects reachable from these commits will be included in packfile

#### Response

**Success (200 OK)**:
```http
HTTP/1.1 200 OK
Content-Type: application/x-git-upload-pack-result
Cache-Control: no-cache
Transfer-Encoding: chunked

{pkt-line formatted response with side-band-64k}
```

**Response Headers**:
- `Content-Type`: `application/x-git-upload-pack-result`
- `Transfer-Encoding`: `chunked` (streaming response)

**Response Body** (pkt-line + side-band format):

```
{4-hex length}{channel}{data}
{4-hex length}{channel}{data}
...
0000

Channel Types:
- 0x01: Pack data (binary packfile data)
- 0x02: Progress messages (text, for display)
- 0x03: Error messages (text, for display)
```

**Example Response**:
```
0008NAK\n                              // Negative acknowledgment
0013\x02Counting objects: 47\n        // Progress (channel 2)
0013\x02Compressing objects: 100%\n    // Progress (channel 2)
{4-hex}\x01PACK{version}{count}...    // Pack data (channel 1)
{4-hex}\x01{more pack data}...        // More pack data
0000                                   // Flush packet (end)
```

**Packfile Format** (channel 1 data):
```
Signature:  "PACK"               (4 bytes)
Version:    2                    (4 bytes, network byte order)
Count:      47                   (4 bytes, network byte order)
Objects:    {compressed objects} (variable length)
Checksum:   {SHA-1}              (20 bytes)
```

#### Code Implementation

```go
// Location: backup.go

// Build protocol v1 request
var body bytes.Buffer
first := true
for _, sha := range refMap {
    if first {
        // First want includes capabilities
        line := fmt.Sprintf("want %s side-band-64k agent=git/github-backup-restore\n", sha)
        writePkt(&body, line)
        first = false
    } else {
        line := fmt.Sprintf("want %s\n", sha)
        writePkt(&body, line)
    }
}
writeFlush(&body)   // 0000
writePkt(&body, "done\n")

// Send request
req, err := http.NewRequestWithContext(ctx, "POST", uploadPackURL, &body)
req.Header.Set("Content-Type", "application/x-git-upload-pack-request")
req.Header.Set("User-Agent", "git/github-backup-restore")
req.SetBasicAuth("x-access-token", token)

client := &http.Client{Timeout: 10 * time.Minute}
resp, err := client.Do(req)

// Stream response to file
output, err := os.Create(config.PackFileName)
defer output.Close()

// Handle side-band-64k protocol
reader := bufio.NewReader(resp.Body)
for {
    pkt, err := readPktLine(reader)
    if pkt == nil || err == io.EOF {
        break
    }
    
    if len(pkt) > 0 {
        channel := pkt[0]
        data := pkt[1:]
        
        switch channel {
        case 1:  // Pack data
            output.Write(data)
        case 2:  // Progress (log or ignore)
            // log.Printf("Progress: %s", string(data))
        case 3:  // Error
            log.Printf("Server error: %s", string(data))
        }
    }
}
```

#### Sequence Diagram

```
┌──────────┐         ┌─────────────┐         ┌──────────────┐         ┌─────────┐
│ backup.go│         │ GitHub SDK  │         │  GitHub Git  │         │  File   │
└────┬─────┘         └──────┬──────┘         └───────┬──────┘         └────┬────┘
     │                      │                        │                     │
     │  1. ListBranches()   │                        │                     │
     │─────────────────────>│  GET /repos/.../      │                     │
     │                      │  branches              │                     │
     │                      │───────────────────────>│                     │
     │  branches + SHAs     │                        │                     │
     │<─────────────────────│                        │                     │
     │                      │                        │                     │
     │  2. Build pkt-line request                    │                     │
     │  want {sha1} side-band-64k                    │                     │
     │  want {sha2}                                  │                     │
     │  0000                                         │                     │
     │  done                                         │                     │
     │                      │                        │                     │
     │  3. POST /git-upload-pack                     │                     │
     │  Basic Auth: x-access-token:{token}           │                     │
     │  {pkt-line request body}                      │                     │
     │───────────────────────────────────────────────>│                     │
     │                      │                        │                     │
     │                      │  4. 200 OK (streaming) │                     │
     │                      │  {pkt-line response}   │                     │
     │<───────────────────────────────────────────────│                     │
     │                      │                        │                     │
     │  5. Read pkt-line packet                      │                     │
     │  {4-hex}{channel}{data}                       │                     │
     │<───────────────────────────────────────────────│                     │
     │                      │                        │                     │
     │  6. Parse channel:   │                        │                     │
     │  - Channel 1 (data) ──────────────────────────────────────────────>│
     │  - Channel 2 (progress) → log                 │                     │
     │  - Channel 3 (error) → log                    │                     │
     │                      │                        │                     │
     │  7. Loop: Read more pkt-line packets          │                     │
     │<───────────────────────────────────────────────│                     │
     │  Stream to file ───────────────────────────────────────────────────>│
     │                      │                        │                     │
     │  8. 0000 (flush) or EOF                       │                     │
     │<───────────────────────────────────────────────│                     │
     │                      │                        │                     │
     │  9. Close file       │                        │                     │
     │────────────────────────────────────────────────────────────────────>│
     │                      │                        │                     │
```

#### Pkt-line Protocol Details

**Writing Pkt-line**:
```go
// Location: protocol.go

func writePkt(w io.Writer, data string) error {
    length := len(data) + 4  // +4 for the length itself
    header := fmt.Sprintf("%04x", length)
    _, err := w.Write([]byte(header + data))
    return err
}

func writeFlush(w io.Writer) error {
    _, err := w.Write([]byte("0000"))
    return err
}
```

**Reading Pkt-line**:
```go
// Location: protocol.go

func readPktLine(r *bufio.Reader) ([]byte, error) {
    // Read 4-byte hex header
    header := make([]byte, 4)
    _, err := io.ReadFull(r, header)
    if err != nil {
        return nil, err
    }
    
    // Check for "PACK" (raw data marker)
    if string(header) == "PACK" {
        return nil, fmt.Errorf("RAW_PACK_DATA")
    }
    
    // Parse hex length
    var length int
    _, err = fmt.Sscanf(string(header), "%04x", &length)
    if err != nil {
        return nil, fmt.Errorf("invalid pkt-line header: %s", string(header))
    }
    
    // Handle special packets
    if length == 0 {  // 0000 = flush
        return nil, nil
    }
    if length == 1 {  // 0001 = delimiter
        return nil, nil
    }
    
    // Read payload
    payload := make([]byte, length-4)
    _, err = io.ReadFull(r, payload)
    if err != nil {
        return nil, err
    }
    
    return payload, nil
}
```

#### Error Scenarios

| Status Code | Error Message | Solution |
|------------|--------------|----------|
| 401 Unauthorized | Authentication failed | Check token validity |
| 404 Not Found | Repository not found | Verify owner/repo names |
| 403 Forbidden | Access denied | Check GitHub App permissions |
| 500 Internal Server Error | Server error | Retry after delay |

---

### 8. Git Push (Mirror)

**Purpose**: Push all refs (branches and tags) to target repository

**Endpoint**: `POST https://github.com/{owner}/{repo}.git/git-receive-pack`

**Authentication**: Basic Auth with installation token (embedded in remote URL)

**Used In**: `restore.go` → `restoreRepo()` (via `git push --mirror`)

**Protocol**: Git Smart HTTP Protocol v1

#### Implementation

This API is called indirectly through Git CLI:

```bash
git push --mirror origin
```

**What Git Does**:
1. Connects to remote URL: `https://x-access-token:{token}@github.com/{org}/{repo}.git`
2. Sends ref updates via `/git-receive-pack` endpoint
3. Pushes missing objects (already indexed from packfile)
4. Updates all refs on server

**Remote URL Format**:
```
https://x-access-token:{installation_token}@github.com/{org}/{repo}.git
```

**Authentication**:
- Embedded in URL (Basic Auth)
- Username: `x-access-token`
- Password: `{installation_token}`

#### Code Implementation

```go
// Location: restore.go

// Add remote with authentication
remoteURL := fmt.Sprintf(
    "https://x-access-token:%s@github.com/%s/%s.git",
    token,
    config.TargetOrg,
    config.TargetRepo,
)

cmd := exec.Command("git", "-C", restoreDir, "remote", "add", "origin", remoteURL)
if err := cmd.Run(); err != nil {
    return fmt.Errorf("failed to add remote: %w", err)
}

// Push all refs
cmd = exec.Command("git", "-C", restoreDir, "push", "--mirror", "origin")
cmd.Stdout = os.Stdout
cmd.Stderr = os.Stderr
if err := cmd.Run(); err != nil {
    return fmt.Errorf("failed to push: %w", err)
}
```

**Output Example**:
```
To https://github.com/org/repo.git
 * [new branch]      feature/test-feature-branch -> feature/test-feature-branch
 * [new branch]      main -> main
 * [new branch]      test-branch -> test-branch
```

#### Sequence Diagram

```
┌───────────┐       ┌──────────┐       ┌──────────────┐       ┌─────────────┐
│restore.go │       │ Git CLI  │       │  GitHub Git  │       │ GitHub API  │
└─────┬─────┘       └────┬─────┘       └───────┬──────┘       └──────┬──────┘
      │                  │                     │                     │
      │  1. remote add   │                     │                     │
      │  origin {url}    │                     │                     │
      │─────────────────>│                     │                     │
      │                  │                     │                     │
      │  2. push --mirror│                     │                     │
      │─────────────────>│                     │                     │
      │                  │  3. GET /info/refs? │                     │
      │                  │  service=receive-pack                     │
      │                  │  Basic Auth: ...    │                     │
      │                  │────────────────────>│                     │
      │                  │                     │                     │
      │                  │  4. 200 OK          │                     │
      │                  │  {capabilities}     │                     │
      │                  │<────────────────────│                     │
      │                  │                     │                     │
      │                  │  5. POST /receive-pack                    │
      │                  │  {ref updates}      │                     │
      │                  │  {pack data}        │                     │
      │                  │────────────────────>│                     │
      │                  │                     │                     │
      │                  │                     │  6. Update refs     │
      │                  │                     │  (branches & tags)  │
      │                  │                     │────────────────────>│
      │                  │                     │                     │
      │                  │  7. 200 OK          │                     │
      │                  │  {status per ref}   │                     │
      │                  │<────────────────────│                     │
      │  Success         │                     │                     │
      │<─────────────────│                     │                     │
      │                  │                     │                     │
```

---

## Complete Workflow Sequence Diagrams

### Backup Workflow

```
┌──────┐  ┌────────┐  ┌──────────┐  ┌──────────┐  ┌───────────┐  ┌──────────┐
│ main │  │ config │  │  auth    │  │  backup  │  │  GitHub   │  │   File   │
└──┬───┘  └───┬────┘  └────┬─────┘  └────┬─────┘  └─────┬─────┘  └────┬─────┘
   │          │             │             │              │             │
   │ 1. Load config         │             │              │             │
   │──────────>│             │             │              │             │
   │          │             │             │              │             │
   │ 2. Generate token      │             │              │             │
   │─────────────────────────>│             │              │             │
   │          │             │             │              │             │
   │          │             │ JWT creation│              │             │
   │          │             │─────┐       │              │             │
   │          │             │     │       │              │             │
   │          │             │<────┘       │              │             │
   │          │             │             │              │             │
   │          │             │ POST /app/installations/   │             │
   │          │             │ {id}/access_tokens         │             │
   │          │             │─────────────────────────────>│             │
   │          │             │             │              │             │
   │          │             │ 201 Created │              │             │
   │          │             │ {token, expires_at}        │             │
   │          │             │<─────────────────────────────│             │
   │<─────────────────────────│             │              │             │
   │ token    │             │             │              │             │
   │          │             │             │              │             │
   │ 3. Stream backup       │             │              │             │
   │────────────────────────────────────────>│              │             │
   │          │             │             │              │             │
   │          │             │             │ GET /repos/{owner}/{repo}/│
   │          │             │             │ branches?per_page=100      │
   │          │             │             │─────────────>│             │
   │          │             │             │              │             │
   │          │             │             │ 200 OK       │             │
   │          │             │             │ [branches]   │             │
   │          │             │             │<─────────────│             │
   │          │             │             │              │             │
   │          │             │             │ GET /repos/{owner}/{repo}/│
   │          │             │             │ tags?per_page=100          │
   │          │             │             │─────────────>│             │
   │          │             │             │              │             │
   │          │             │             │ 200 OK       │             │
   │          │             │             │ [tags]       │             │
   │          │             │             │<─────────────│             │
   │          │             │             │              │             │
   │          │             │             │ Build pkt-line request:    │
   │          │             │             │ want {sha1} side-band-64k  │
   │          │             │             │ want {sha2}                │
   │          │             │             │ 0000                       │
   │          │             │             │ done                       │
   │          │             │             │              │             │
   │          │             │             │ POST /{owner}/{repo}.git/  │
   │          │             │             │ git-upload-pack            │
   │          │             │             │ Basic Auth: x-access-token │
   │          │             │             │─────────────>│             │
   │          │             │             │              │             │
   │          │             │             │ 200 OK (streaming)         │
   │          │             │             │ {side-band-64k response}   │
   │          │             │             │<─────────────│             │
   │          │             │             │              │             │
   │          │             │             │ Parse pkt-line packets:    │
   │          │             │             │ - Channel 1 (pack data) ───────────>│
   │          │             │             │ - Channel 2 (progress)     │        │
   │          │             │             │ - Channel 3 (errors)       │        │
   │          │             │             │              │             │        │
   │          │             │             │ Stream until 0000 or EOF   │        │
   │          │             │             │<─────────────│             │        │
   │          │             │             │ Write to file ─────────────────────>│
   │          │             │             │              │             │        │
   │<────────────────────────────────────────             │             │        │
   │ success  │             │             │              │             │        │
   │          │             │             │              │             │        │
   │ 4. Verify packfile     │             │              │             │        │
   │────────────────────────────────────────────────────────────────────────────>│
   │          │             │             │              │             │ Read   │
   │          │             │             │              │             │ PACK   │
   │          │             │             │              │             │ header │
   │          │             │             │              │             │ Calc   │
   │          │             │             │              │             │ SHA256 │
   │<────────────────────────────────────────────────────────────────────────────│
   │ size, checksum         │             │              │             │        │
   │          │             │             │              │             │        │
```

### Restore Workflow

```
┌──────┐  ┌────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌─────────┐
│ main │  │ config │  │repository│  │ restore  │  │  GitHub  │  │ Git CLI │
└──┬───┘  └───┬────┘  └────┬─────┘  └────┬─────┘  └────┬─────┘  └────┬────┘
   │          │             │             │             │             │
   │ 1. Create repo         │             │             │             │
   │─────────────────────────>│             │             │             │
   │          │             │             │             │             │
   │          │             │ GET /repos/{org}/{repo}   │             │
   │          │             │────────────────────────────>│             │
   │          │             │             │             │             │
   │          │             │ 404 Not Found             │             │
   │          │             │<────────────────────────────│             │
   │          │             │             │             │             │
   │          │             │ POST /orgs/{org}/repos    │             │
   │          │             │ {name, private}           │             │
   │          │             │────────────────────────────>│             │
   │          │             │             │             │             │
   │          │             │ 201 Created               │             │
   │          │             │ {id, name, full_name}     │             │
   │          │             │<────────────────────────────│             │
   │<─────────────────────────│             │             │             │
   │ success  │             │             │             │             │
   │          │             │             │             │             │
   │ 2. Restore from pack   │             │             │             │
   │────────────────────────────────────────>│             │             │
   │          │             │             │             │             │
   │          │             │             │ git init --bare           │
   │          │             │             │──────────────────────────>│
   │          │             │             │ Success                   │
   │          │             │             │<──────────────────────────│
   │          │             │             │             │             │
   │          │             │             │ Copy packfile to          │
   │          │             │             │ objects/pack/             │
   │          │             │             │             │             │
   │          │             │             │ git index-pack --stdin    │
   │          │             │             │──────────────────────────>│
   │          │             │             │ Indexed N objects         │
   │          │             │             │<──────────────────────────│
   │          │             │             │             │             │
   │          │             │             │ GET /repos/{owner}/{repo}/│
   │          │             │             │ branches?per_page=100     │
   │          │             │             │────────────>│             │
   │          │             │             │             │             │
   │          │             │             │ 200 OK      │             │
   │          │             │             │ [branches]  │             │
   │          │             │             │<────────────│             │
   │          │             │             │             │             │
   │          │             │             │ GET /repos/{owner}/{repo}/│
   │          │             │             │ tags?per_page=100         │
   │          │             │             │────────────>│             │
   │          │             │             │             │             │
   │          │             │             │ 200 OK      │             │
   │          │             │             │ [tags]      │             │
   │          │             │             │<────────────│             │
   │          │             │             │             │             │
   │          │             │             │ Create ref files:         │
   │          │             │             │ refs/heads/main → {sha}   │
   │          │             │             │ refs/tags/v1.0 → {sha}    │
   │          │             │             │             │             │
   │          │             │             │ Set HEAD → refs/heads/main│
   │          │             │             │             │             │
   │          │             │             │ git remote add origin     │
   │          │             │             │ https://x-access-token:   │
   │          │             │             │ {token}@github.com/...    │
   │          │             │             │──────────────────────────>│
   │          │             │             │ Success                   │
   │          │             │             │<──────────────────────────│
   │          │             │             │             │             │
   │          │             │             │ git push --mirror origin  │
   │          │             │             │──────────────────────────>│
   │          │             │             │             │             │
   │          │             │             │             │ POST /receive-pack│
   │          │             │             │             │<────────────│
   │          │             │             │             │             │
   │          │             │             │             │ Update refs │
   │          │             │             │             │ (all branches/tags)│
   │          │             │             │             │             │
   │          │             │             │ Success     │             │
   │          │             │             │ * [new branch] main       │
   │          │             │             │ * [new branch] feature    │
   │          │             │             │<──────────────────────────│
   │<────────────────────────────────────────             │             │
   │ success  │             │             │             │             │
   │          │             │             │             │             │
```

---

## API Rate Limits

### GitHub REST API

**Rate Limit**: 5,000 requests per hour per installation token

**Headers in Every Response**:
```http
X-RateLimit-Limit: 5000
X-RateLimit-Remaining: 4999
X-RateLimit-Reset: 1708780496
X-RateLimit-Used: 1
X-RateLimit-Resource: core
```

**Checking Rate Limit**:
```go
resp, _, err := client.RateLimits(ctx)
fmt.Printf("Remaining: %d/%d\n", resp.Core.Remaining, resp.Core.Limit)
fmt.Printf("Resets at: %v\n", resp.Core.Reset.Time)
```

**Rate Limit Responses**:
```json
{
  "resources": {
    "core": {
      "limit": 5000,
      "remaining": 4999,
      "reset": 1708780496,
      "used": 1
    },
    "search": {
      "limit": 30,
      "remaining": 30,
      "reset": 1708780496,
      "used": 0
    }
  }
}
```

### Git Protocol APIs

**Rate Limit**: Not explicitly documented, but follows general guidelines

**Recommendations**:
- Limit concurrent connections
- Implement exponential backoff on errors
- Use timeouts (10 minutes recommended)
- Monitor response times

---

## Error Handling

### Common HTTP Status Codes

| Code | Meaning | Solution |
|------|---------|----------|
| 200 OK | Success | Continue |
| 201 Created | Resource created | Continue |
| 304 Not Modified | Cached response valid | Use cached data |
| 400 Bad Request | Invalid request | Check request format |
| 401 Unauthorized | Auth failed | Regenerate token |
| 403 Forbidden | Access denied | Check permissions |
| 404 Not Found | Resource doesn't exist | Check owner/repo names |
| 422 Unprocessable Entity | Validation error | Check request body |
| 429 Too Many Requests | Rate limit exceeded | Wait until reset time |
| 500 Internal Server Error | GitHub server error | Retry with backoff |
| 502 Bad Gateway | Gateway error | Retry with backoff |
| 503 Service Unavailable | Service down | Retry with backoff |

### Error Response Format

```json
{
  "message": "Validation Failed",
  "errors": [
    {
      "resource": "Repository",
      "code": "custom",
      "field": "name",
      "message": "name already exists on this account"
    }
  ],
  "documentation_url": "https://docs.github.com/rest/repos/repos#create-an-organization-repository"
}
```

### Retry Strategy

```go
func retryWithBackoff(fn func() error, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        err := fn()
        if err == nil {
            return nil
        }
        
        // Check if error is retryable
        if !isRetryable(err) {
            return err
        }
        
        // Exponential backoff: 1s, 2s, 4s, 8s, 16s
        backoff := time.Duration(1<<uint(i)) * time.Second
        log.Printf("Retry %d/%d after %v: %v", i+1, maxRetries, backoff, err)
        time.Sleep(backoff)
    }
    return fmt.Errorf("max retries exceeded")
}

func isRetryable(err error) bool {
    // Retry on network errors, 500, 502, 503
    // Don't retry on 400, 401, 403, 404, 422
    return true  // Simplified
}
```

---

## Best Practices

### 1. Token Management

✅ **Do**:
- Regenerate tokens when expired (JWT every 10 min, installation token every hour)
- Store tokens securely (environment variables, secrets management)
- Use installation tokens instead of personal access tokens
- Check token expiration before API calls

❌ **Don't**:
- Log tokens in plain text
- Commit tokens to version control
- Share tokens between applications
- Use expired tokens

### 2. Pagination

✅ **Do**:
- Use `per_page=100` to minimize API calls
- Check `resp.NextPage` for more results
- Handle large repositories with many branches/tags
- Use cursor-based pagination when available

❌ **Don't**:
- Assume all results fit in one page
- Ignore pagination headers
- Use default page size (30) unnecessarily

### 3. Error Handling

✅ **Do**:
- Check HTTP status codes
- Parse error messages
- Implement exponential backoff for retries
- Log errors with context
- Handle rate limiting gracefully

❌ **Don't**:
- Ignore errors
- Retry indefinitely
- Ignore rate limit headers
- Use fixed retry delays

### 4. Performance

✅ **Do**:
- Stream large responses (packfiles)
- Use timeouts (30s for API, 10min for pack)
- Enable compression where supported
- Reuse HTTP clients

❌ **Don't**:
- Buffer entire packfiles in memory
- Create new HTTP clients per request
- Use short timeouts for large operations

### 5. Security

✅ **Do**:
- Use HTTPS for all connections
- Verify TLS certificates
- Use Basic Auth with `x-access-token` for Git protocol
- Sanitize URLs in logs (remove tokens)

❌ **Don't**:
- Disable TLS verification
- Embed tokens in URLs (use Authorization header)
- Log full URLs with authentication

### 6. Monitoring

✅ **Do**:
- Track API rate limit usage
- Monitor response times
- Log successful operations
- Alert on repeated failures

❌ **Don't**:
- Ignore rate limit warnings
- Assume APIs are always available
- Skip logging important operations

---

## Summary

### API Usage Overview

| API | Purpose | Calls per Backup | Calls per Restore |
|-----|---------|------------------|-------------------|
| Create Installation Token | Authentication | 1 | 0 (reuse) |
| List Branches | Get refs + SHAs | 1+ (paginated) | 1+ (paginated) |
| List Tags | Get refs + SHAs | 1+ (paginated) | 1+ (paginated) |
| Get Branch | Single branch | 0-2 (if not backup all) | 0 |
| Get Repository | Check if exists | 0 | 1 |
| Create Repository | Create target | 0 | 0-1 (if not exists) |
| Git Upload Pack | Stream packfile | 1 | 0 |
| Git Receive Pack | Push refs | 0 | 1 (via git push) |

**Total API Calls**:
- **Backup**: ~3-10 (depends on pagination)
- **Restore**: ~3-10 (depends on pagination)
- **Total**: ~6-20 per complete backup/restore cycle

### Key Takeaways

1. **Authentication**: JWT → Installation Token (required for all operations)
2. **Metadata**: GitHub REST API v3 for branches, tags, repository info
3. **Data Transfer**: Git Smart HTTP Protocol v1 for packfile streaming
4. **Streaming**: O(1) memory usage via direct HTTP → file streaming
5. **Reliability**: Pagination, error handling, rate limiting, retries
6. **Security**: HTTPS, token-based auth, no credential logging

---

## References

- [GitHub REST API Documentation](https://docs.github.com/en/rest)
- [GitHub Apps Authentication](https://docs.github.com/en/apps/creating-github-apps/authenticating-with-a-github-app)
- [Git Smart HTTP Protocol](https://git-scm.com/docs/http-protocol)
- [Git Pack Format](https://git-scm.com/docs/pack-format)
- [Pkt-line Format](https://git-scm.com/docs/protocol-common)

---

**Document Version**: 1.0  
**Last Updated**: February 24, 2026  
**Author**: GitHub Streaming Backup & Restore Tool
