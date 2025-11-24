# Sync Workflow Diagrams: Linear to Jira

## Overview

This document describes the workflow for syncing tickets between Linear and Jira platforms. The sync service will ensure that issues created in one platform are created in the other, and that status updates are reflected in both systems.

## Architecture

```
┌─────────────────┐            ┌──────────────────┐            ┌─────────────────┐
│                 │            │                  │            │                 │
│   Linear        │ ◄─────┐    │  Insync Service  │    ┌─────► │   Jira          │
│                 │       │    │                  │    │       │                 │
│  Issues API     │ ◄─────┼────┤  Webhook         ├───►│──────►│  Issues API     │
│  Webhooks       │       │    │  Processing      │    │       │  Webhooks       │
│                 │ ◄─────┘    │                  │◄───┘       │                 │
└─────────────────┘            └──────────────────┘            └─────────────────┘
```

## Initial Sync Process

When a new issue is created in Linear:

```
┌─────────────────┐           ┌──────────────────┐           ┌─────────────────┐
│   User creates  │──────────►│ 1. Linear        │──────────►│ 3. Create Jira  │
│   issue in      │           │    webhook       │           │    issue via    │
│   Linear        │           │    triggers      │           │    API          │
└─────────────────┘           └──────────────────┘           └─────────────────┘
                                        │
                                        │
                                   ┌────▼────┐
                                   │ 2. Map   │
                                   │  fields  │
                                   │  from    │
                                   │  Linear  │
                                   │  to Jira │
                                   └─────────┘
```

## Status Sync Process

When an issue status is updated in either system:

```
┌─────────────────┐           ┌──────────────────┐           ┌─────────────────┐
│   User updates  │──────────►│ 1. Platform     │──────────►│ 3. Update       │
│   issue status  │           │    webhook      │           │    corresponding│
│   in Linear     │           │    triggers     │           │    issue in     │
└─────────────────┘           └──────────────────┘           └─────────────────┘
                                        │                           │
                                        │                           │
                                   ┌────▼────┐                ┌─────▼─────┐
                                   │ 2. Map  │                │ 4. Map    │
                                   │  status │                │  status   │
                                   │  to     │                │  from     │
                                   │  Jira   │                │  Linear   │
                                   │  format │                │  format   │
                                   └─────────┘                └───────────┘
```

## Bidirectional Sync with Conflict Resolution

```
                    ┌─────────────┐
                    │   Linear    │
                    │   Issues    │
                    └──────┬──────┘
                           │
           ┌───────────────┼───────────────┐
           │               │               │
    ┌──────▼─────┐        │        ┌──────▼─────┐
    │Webhook     │        │        │Webhook     │
    │Processor   │◄───────┼────────┤Processor   │
    └──────┬─────┘        │        └──────┬─────┘
           │              │               │
           │        ┌─────▼─────┐         │
           │        │Conflict   │         │
           │        │Resolution │         │
           │        └─────┬─────┘         │
           │              │               │
           └──────────────┼───────────────┘
                          │
                    ┌─────▼─────┐
                    │   Jira    │
                    │   Issues  │
                    └───────────┘
```

## Event Mapping

| Linear Status | Jira Status Equivalent | Notes |
|---------------|------------------------|-------|
| Todo          | To Do                  | New issues or not yet started |
| In Progress   | In Progress            | Work is actively being done |
| In Review     | In Review / Code Review| For review by team members |
| Done          | Done                   | Completed work |

## Sync Scenarios

### Scenario 1: New Issue Creation
```
1. User creates new issue in Linear
2. Linear sends webhook to Insync service
3. Insync service maps Linear issue fields to Jira fields
4. Insync service creates new issue in Jira via API
5. Jira issue is created with reference to Linear issue
```

### Scenario 2: Status Update in Linear
```
1. User updates status in Linear
2. Linear sends webhook to Insync service
3. Insync service identifies corresponding Jira issue
4. Insync service updates status in Jira
```

### Scenario 3: Status Update in Jira
```
1. User updates status in Jira
2. Jira sends webhook to Insync service
3. Insync service identifies corresponding Linear issue
4. Insync service updates status in Linear
```

## Error Handling Flow

```
┌─────────────────┐
│  Webhook        │
│  Received       │
└──────┬──────────┘
       │
       ▼
┌─────────────────┐ No
│ Validate issue  │─────────────►│ Error Response |
│ exists in       │               │ (400/404)      |
│ opposite        │               └────────────────┘
│ system?         │
└──────┬──────────┘ Yes
       │
       ▼
┌─────────────────┐ No
│ Is sync         │─────────────►│ Skip Sync      |
│ disabled for    │               │ (200)          |
│ this issue?     │               └────────────────┘
└──────┬──────────┘ Yes
       │
       ▼
┌─────────────────┐
│ Transform       │
│ payload         │
└──────┬──────────┘
       │
       ▼
┌─────────────────┐ No
│ Call opposite   │─────────────►│ Store for retry  |
│ API             │               │ (500/429)        |
└──────┬──────────┘ Yes           └────────────────┘
       │
       ▼
┌─────────────────┐
│ Update local    │
│ sync metadata   │
└─────────────────┘
```