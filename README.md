# opencloud-cli

A command-line tool for managing [OpenCloud](https://opencloud.eu) instances via the [libre-graph API](https://docs.opencloud.eu/swagger/libre-graph-api/).

## Installation

### From source

```bash
git clone https://github.com/opencloud-eu/opencloud-cli
cd opencloud-cli
go build -o opencloud .
```

### Docker

Build the image:

```bash
docker build -t opencloud-cli .
```

Run a command via Docker:

```bash
docker run --rm opencloud-cli --help
```

Pass credentials and a server URL using flags:

```bash
docker run --rm opencloud-cli \
  --server https://cloud.example.com \
  --token $TOKEN \
  users list -o table
```

Or use environment variables to avoid repeating credentials on every call:

```bash
docker run --rm \
  -e OPENCLOUD_SERVER=https://cloud.example.com \
  -e OPENCLOUD_TOKEN=$TOKEN \
  opencloud-cli users list -o table
```

## Authentication

All commands require a server URL and credentials. These can be supplied as flags or environment variables:

| Flag | Environment Variable | Description |
| --- | --- | --- |
| `--server` | `OPENCLOUD_SERVER` | Server base URL (e.g. `https://cloud.example.com`) |
| `--token` | `OPENCLOUD_TOKEN` | Bearer token |
| `-u` / `--username` | `OPENCLOUD_USERNAME` | Username (basic auth) |
| `-p` / `--password` | `OPENCLOUD_PASSWORD` | Password (basic auth) |
| `--insecure` | — | Skip TLS certificate verification |

## Global Flags

```
--server string     OpenCloud server URL
--token string      Bearer token for authentication
-u, --username      Username for basic auth
-p, --password      Password for basic auth
--insecure          Skip TLS certificate verification
-o, --output        Output format: json (default) or table
```

## Commands

### `users list`

List all users, with optional filtering, searching, and sorting.

```bash
opencloud users list [flags]

Flags:
  --search string        Search by display name or other properties
  --filter string        OData filter expression
  --orderby string       Sort order (displayName, mail, onPremisesSamAccountName, each with optional " desc")
  --select stringArray   Properties to include in response
  --expand stringArray   Related entities to expand (drive, drives, memberOf, appRoleAssignments)
```

Examples:
```bash
# List all users as a table
opencloud --server https://cloud.example.com -u admin -p secret users list -o table

# Search by name
opencloud users list --search "Alice"

# Filter by group membership
opencloud users list --filter "memberOf/any(x:x/id eq '910367f9-4041-4db1-961b-d1e98f708eaf')"

# Sort by display name descending, expand group memberships
opencloud users list --orderby "displayName desc" --expand memberOf
```

---

### `users get <user-id>`

Get a single user by ID or username.

```bash
opencloud users get <user-id> [flags]

Flags:
  --select stringArray   Properties to include in response
  --expand stringArray   Related entities to expand
```

Examples:
```bash
opencloud users get alice -o table
opencloud users get 4c510ada-c86b-4815-8820-42cdf82c3d51 --expand memberOf,appRoleAssignments
```

---

### `users create`

Create a new user.

```bash
opencloud users create [flags]

Flags:
  --display-name string   Display name (required)
  --account-name string   Username / SAM account name (required)
  --mail string           Email address
  --given-name string     First name
  --surname string        Last name
  --password string       Initial password
  --account-enabled       Whether the account is enabled (default true)
  --force-change-password Require password change on next sign-in
  --language string       Preferred language (ISO-639-1 code, e.g. "en", "de")
```

Examples:
```bash
# Minimal user
opencloud users create --display-name "Alice Smith" --account-name alice --password secret

# Full user
opencloud users create \
  --display-name "Bob Jones" \
  --account-name bob \
  --mail bob@example.com \
  --given-name Bob \
  --surname Jones \
  --password secret123 \
  --force-change-password \
  --language en
```

---

### `users update <user-id>`

Update properties of an existing user. Only the flags you specify are sent to the API.

```bash
opencloud users update <user-id> [flags]

Flags:
  --display-name string   New display name
  --mail string           New email address
  --given-name string     New first name
  --surname string        New last name
  --language string       New preferred language
  --account-enabled bool  Enable or disable the account
  --password string       Set a new password
  --force-change-password Require password change on next sign-in
```

Examples:
```bash
opencloud users update alice --display-name "Alice Wonderland"
opencloud users update alice --mail alice@newdomain.com
opencloud users update alice --account-enabled=false
```

---

### `users delete <user-id>`

Permanently delete a user. Prompts for confirmation unless `--force` is given.

```bash
opencloud users delete <user-id> [flags]

Flags:
  -f, --force   Skip confirmation prompt
```

Examples:
```bash
opencloud users delete alice
opencloud users delete alice --force
```

---

### `users export-personal-data <user-id>`

Request an export of a user's personal data. The file is created in the user's personal space.

```bash
opencloud users export-personal-data <user-id> [flags]

Flags:
  --storage-location string   Path in the user's personal space for the export file
```

Examples:
```bash
opencloud users export-personal-data alice --storage-location "/gdpr-export.zip"
```

---

### `users get-photo <user-id>`

Download a user's profile photo.

```bash
opencloud users get-photo <user-id> [flags]

Flags:
  --output string   Output file path (use "-" for stdout, default: <user-id>.jpg)
```

Examples:
```bash
opencloud users get-photo alice --output alice.jpg
opencloud users get-photo alice --output - | display   # pipe to image viewer
```

---

### `users roles list <user-id>`

List all app role assignments for a user.

```bash
opencloud users roles list <user-id>
```

---

### `users roles grant <user-id>`

Grant a global app role to a user.

```bash
opencloud users roles grant <user-id> [flags]

Flags:
  --principal-id string   The user's ID (required)
  --resource-id string    The resource service principal / application ID (required)
  --app-role-id string    The app role ID to assign (required)
```

Example:
```bash
opencloud users roles grant alice \
  --principal-id 4c510ada-c86b-4815-8820-42cdf82c3d51 \
  --resource-id 910367f9-4041-4db1-961b-d1e98f708eaf \
  --app-role-id 54460fa7-9571-4611-b678-f7a4e8f4c2d5
```

---

### `users roles delete <user-id> <assignment-id>`

Remove an app role assignment from a user.

```bash
opencloud users roles delete <user-id> <assignment-id>
```

---

### `drives list`

List all drives (spaces), with optional filtering and sorting.

```bash
opencloud drives list [flags]

Flags:
  --filter string    OData filter expression (e.g. "driveType eq 'project'")
  --orderby string   Sort order (e.g. lastModifiedDateTime desc, name asc)
  --beta             Use v1beta1 endpoint (returns unified roles instead of cs3 roles)
```

Examples:
```bash
# List all drives as a table
opencloud drives list -o table

# List only project spaces
opencloud drives list --filter "driveType eq 'project'"

# Sort by name
opencloud drives list --orderby "name asc"
```

---

### `drives get <drive-id>`

Get a single drive by its ID.

```bash
opencloud drives get <drive-id>
opencloud drives get <drive-id> -o table
```

---

### `drives create`

Create a new drive (space).

```bash
opencloud drives create [flags]

Flags:
  --name string          Drive name (required)
  --description string   Drive description
  --quota int            Storage quota in bytes (e.g. 10737418240 for 10 GiB)
```

Examples:
```bash
# Minimal drive
opencloud drives create --name "Mars Project"

# Drive with quota and description
opencloud drives create \
  --name "Marketing" \
  --description "Marketing team collaboration area" \
  --quota 10737418240
```

---

### `drives update <drive-id>`

Update properties of an existing drive. Only the flags you specify are sent.

```bash
opencloud drives update <drive-id> [flags]

Flags:
  --name string          New drive name
  --description string   New drive description
  --quota int            New storage quota in bytes
  --image-id string      DriveItem ID to set as the drive's image
  --readme-id string     DriveItem ID to set as the drive's readme
```

Examples:
```bash
opencloud drives update <drive-id> --name "New Name"
opencloud drives update <drive-id> --quota 21474836480
opencloud drives update <drive-id> --description "Updated description"
```

---

### `drives delete <drive-id>`

Permanently delete a drive. Prompts for confirmation unless `--force` is given.

```bash
opencloud drives delete <drive-id> [flags]

Flags:
  -f, --force   Skip confirmation prompt
```

---

### `drives get-root <drive-id>`

Get the root driveItem of a drive.

```bash
opencloud drives get-root <drive-id>
opencloud drives get-root <drive-id> -o table
```

---

## API Reference

### Users

All commands map to the [libre-graph API](https://docs.opencloud.eu/swagger/libre-graph-api/#/users):

| Command | Method | Path |
| --- | --- | --- |
| `users list` | `GET` | `/v1.0/users` |
| `users get` | `GET` | `/v1.0/users/{user-id}` |
| `users create` | `POST` | `/v1.0/users` |
| `users update` | `PATCH` | `/v1.0/users/{user-id}` |
| `users delete` | `DELETE` | `/v1.0/users/{user-id}` |
| `users export-personal-data` | `POST` | `/v1.0/users/{user-id}/exportPersonalData` |
| `users get-photo` | `GET` | `/v1.0/users/{user-id}/photo/$value` |
| `users roles list` | `GET` | `/v1.0/users/{user-id}/appRoleAssignments` |
| `users roles grant` | `POST` | `/v1.0/users/{user-id}/appRoleAssignments` |
| `users roles delete` | `DELETE` | `/v1.0/users/{user-id}/appRoleAssignments/{appRoleAssignment-id}` |

### Drives

| Command | Method | Path |
| --- | --- | --- |
| `drives list` | `GET` | `/v1.0/drives` (or `/v1beta1/drives` with `--beta`) |
| `drives get` | `GET` | `/v1.0/drives/{drive-id}` |
| `drives create` | `POST` | `/v1.0/drives` |
| `drives update` | `PATCH` | `/v1.0/drives/{drive-id}` |
| `drives delete` | `DELETE` | `/v1.0/drives/{drive-id}` |
| `drives get-root` | `GET` | `/v1.0/drives/{drive-id}/root` |
