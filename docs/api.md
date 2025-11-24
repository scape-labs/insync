# API Documentation: Linear and Jira Integration

## Overview

This document provides information about the APIs and webhooks for both Linear and Jira platforms, which will be used to create a bidirectional sync service between the two platforms.

## Linear API and Webhooks

### API Information

Linear's public API is built using GraphQL and is the same API used internally for developing Linear applications. It provides full support for querying and mutating all entities.

#### Technology & Access
- Built using GraphQL
- Full support for querying and mutating all entities
- Mutations made via the API are observed in real-time by all clients
- GraphQL schema is available at developers.linear.app

#### API Keys
- Admins can control whether members can create their own API keys via Settings > Administration > API > Member API keys
- API keys can have different permission levels:
  - Full access to data your user can access
  - Restricted permissions: Read, Write, Admin, Create issues, Create comments
  - Limited access to specific teams in your workspace
- Personal API keys can be created by Admins and permitted Members from Settings > Account > Security & Access

### Webhook Information

#### Supported Events
Webhooks support data change events for:
- Issues
- Comments
- Issue attachments
- Documents
- Emoji reactions
- Projects
- Project updates
- Cycles
- Labels
- Users
- Issue SLAs

#### Usage Scenarios
- Trigger CI builds
- Perform calculations on issue data
- Send messages on specific conditions

#### Setup & Management
- Creating and managing webhooks requires admin permissions
- Create and manage webhooks in Settings > Administration > API
- The configured URL will be called whenever any issue or comment in the specified team is created or updated
- Webhooks send the entire data object as the payload
- Previous values for all changed properties are included in the notification

## Jira API and Webhooks

### REST API Information

#### Authentication Methods

The Jira REST API offers several authentication methods depending on the type of integration:

##### Basic Authentication
- For personal scripts, bots, and ad-hoc API calls
- URI structure: `https://<site-url>/rest/api/3/<resource-name>`

##### OAuth 2.0 (3LO) Apps
- For non-Forge/Connect integrations
- URI structure: `https://api.atlassian.com/ex/jira/<cloudId>/rest/api/3/<resource-name>`

##### Connect Apps
- Uses JWT-based authentication built into Connect libraries
- URI structure: `https://<site-url>/rest/api/3/<resource-name>`

##### Forge Apps
- Uses REST API scopes for authentication
- URI structure: `/rest/api/3/<resource-name>`

#### Common Endpoints

The API is organized into numerous resource types:

- Issues: `/rest/api/3/issue/{issueIdOrKey}`
- Projects: `/rest/api/3/project`
- Users: `/rest/api/3/user`
- Search: `/rest/api/3/search`
- Comments: `/rest/api/3/issue/{issueIdOrKey}/comment`
- Worklogs: `/rest/api/3/issue/{issueIdOrKey}/worklog`
- Attachments: `/rest/api/3/issue/{issueIdOrKey}/attachments`
- Issue Links: `/rest/api/3/issueLink`

#### How to Interact with Issues

##### Basic Operations
1. **Retrieve an issue**: `GET /rest/api/3/issue/{issueIdOrKey}`
2. **Create an issue**: `POST /rest/api/3/issue`
3. **Update an issue**: `PUT /rest/api/3/issue/{issueIdOrKey}`
4. **Delete an issue**: `DELETE /rest/api/3/issue/{issueIdOrKey}`

##### Resource Expansion
Use the `expand` query parameter to get additional data in responses:
- Example: `GET issue/JRACLOUD-34423?expand=names,renderedFields`
- Common expansions: `names`, `renderedFields`, `transitions`, `operations`

### Webhook Information

#### How to Set Up Webhooks

##### 1. Registration Methods
- Create a webhook in Jira Administration
- Declare a webhook module in the descriptor of your Atlassian Connect app
- Register a webhook using the REST API for Connect and OAuth 2.0 apps
- Register a webhook using the Jira REST API for other integrations

##### 2. Required Information for Webhooks
- **Name** for the webhook
- **URL** where the callback should be sent:
  - Only secure HTTPS URLs are allowed
  - Valid SSL/TLS certificate required (signed by globally trusted CA)
  - Allowed ports: 443, 1880-1890, 4044, 6017, 7990, 8060, 8080, 8085, 8089, 8090, 8443, 8444, 8900, 9900, 9420, 9520
  - Up to 5 redirects per URL allowed

##### 3. Configuration Options
- **Scope** (optional): Either "all issues" or a limited set specified by JQL query
- **Events**: Either "all events" or a specific set of events
- **JQL Filtering**: To restrict events to a subset of issues

#### Available Events

##### Platform Webhooks
- app access blocked to one or more projects (`app_access_to_objects_blocked`)
- app access blocked to one or more issues (`app_access_to_objects_in_container_blocked`)

##### Issue Webhooks
- Issue created (`jira:issue_created`)
- Issue updated (`jira:issue_updated`)
- Issue deleted (`jira:issue_deleted`)

##### Comment Webhooks
- Comment created (`comment_created`)
- Comment updated (`comment_updated`)
- Comment deleted (`comment_deleted`)

##### Attachment Webhooks
- Attachment created (`attachment_created`)
- Attachment deleted (`attachment_deleted`)

##### Project Webhooks
- Project created (`project_created`)
- Project updated (`project_updated`)
- Project deleted (`project_deleted`)

##### Sprint Webhooks
- Sprint created (`sprint_created`)
- Sprint deleted (`sprint_deleted`)
- Sprint updated (`sprint_updated`)
- Sprint started (`sprint_started`)
- Sprint closed (`sprint_closed`)

#### Authentication Methods for Webhooks

##### 1. HMAC Signature Verification (for admin webhooks)
- Create a secret token for your webhook
- Jira Cloud generates an HMAC signature included in an `X-Hub-Signature` header
- Format: `method=signature` (where method is the hash algorithm like `sha256`)
- Calculate HMAC of the body using your secret token and the specified algorithm
- Compare the received signature with the calculated one

##### 2. OAuth 2.0 Authentication
- Webhooks for OAuth 2.0 apps are secured by bearer authentication
- Token is present in the `Authorization` header
- Signed with the app's client secret
- Verify the token to maintain security

##### 3. Connect App Authentication
- Webhooks are signed with the app's `sharedSecret`
- Ensures security for Connect integrations

#### Payload Structure

##### Common Webhook Payload Format
```json
{
  "timestamp": 1606480436302,
  "webhookEvent": "jira:issue_updated",
  "issue_event_type_name": "issue_generic",
  "user": {
    "self": "https://your-domain.atlassian.net/rest/api/2/user?accountId=...",
    "accountId": "99:27935d01-92a7-4687-8272-a9b8d3b2ae2e",
    "accountType": "atlassian",
    "avatarUrls": {
      "16x16": "...",
      "48x18": "..."
    },
    "displayName": "User Name",
    "active": true,
    "timeZone": "Europe/Warsaw"
  },
  "issue": {
    "id": "99291",
    "self": "https://your-domain.atlassian.net/rest/api/2/issue/99291",
    "key": "JRA-20002",
    "fields": {
      "summary": "Summary text",
      "created": "2009-12-16T23:46:10.612-0600",
      "description": "Description text",
      "labels": ["label1", "label2"]
    }
  },
  "changelog": {
    "items": [
      {
        "toString": "New value",
        "to": null,
        "fromString": "Old value",
        "from": null,
        "fieldtype": "jira",
        "field": "summary"
      }
    ],
    "id": 10124
  }
}
```

## Comparison: Linear vs Jira APIs and Webhooks

| Feature | Linear | Jira |
|---------|--------|------|
| API Type | GraphQL | REST API |
| Authentication | API Keys | Basic Auth, OAuth 2.0, JWT |
| Webhook Events | Issues, Comments, Projects, Users, etc. | Issues, Comments, Projects, Sprints, etc. |
| Webhook Security | Not specified in docs | HMAC, OAuth, JWT |
| Real-time Updates | Yes (GraphQL subscriptions) | No (webhooks only) |