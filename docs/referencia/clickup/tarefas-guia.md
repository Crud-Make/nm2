<!-- Fonte: https://developer.clickup.com/docs/tasks — baixado em 06/11/2026. Cópia da documentação oficial do ClickUp para consulta; em dúvida, vale a página original. -->

---
updatedAt: 2025-09-04T18:39:18.000Z
agentTools:
  projectIndex: https://developer.clickup.com/llms.txt
---

# Tasks

Work with tasks using the ClickUp API.

# Tasks Overview

Tasks in ClickUp are the building blocks for organizing work. Each task can contain detailed information, such as descriptions, assignees, priorities, due dates, and custom fields. Using the ClickUp API, you can create, update, and manage tasks programmatically. When creating a task, you can set metadata like the task’s name, assignees, priority level, and time estimates. Additionally, tasks can be linked to other tasks, tagged, or customized with custom fields to suit specific needs. The API also allows for handling task dependencies and grouping assignees for collaborative workflows.

Here are the key components when creating a task using the ClickUp API:

* **Name and Description**: The task’s name (`name`) and description (`description` or `markdown_description`).
* **Assignees**: Users assigned to the task, managed via an array of user IDs.
* **<Glossary>Status</Glossary>and Priority** : The task’s status (`status`) and priority (`priority`), which follow preset values.
* **Dates**: Start and due dates (`start_date`, `due_date`), with options for including or excluding time components.
* **Tags**: Tags (`tags`) for categorizing tasks.
* **<Glossary>Custom Fields</Glossary>**: Customizable fields that allow for flexible task management, set via the `custom_fields` array.
* **<Glossary>Time Estimates</Glossary>and Points** : Time estimates (`time_estimate`) for task completion, and points (`points`) to quantify task size or effort.
* **Parent and Dependencies**: The `parent` field to be defined for sub-tasks, and the `links_to` field to manage task dependencies.

## Setting Assignees

`assignees` is an array of user IDs to assign to a task. You can retrieve available user IDs using the `Get Teams` (Workspaces) endpoint.

## Setting Priority

`priority` corresponds to the priority levels in the ClickUp UI:

* `1`: Urgent
* `2`: High
* `3`: Normal
* `4`: Low

Priorities cannot be customized.

## Task Relationships

Tasks in ClickUp can be linked by plain links or Dependencies.

### Linked Tasks

Linked tasks can be [added](https://developer.clickup.com/reference/addtasklink) and [removed](https://developer.clickup.com/reference/deletetasklink) via the task relationship API.

The [GET Task API](https://developer.clickup.com/reference/gettask) returns linked tasks in the response body:

```json
"linked_tasks": [
    {
        "task_id": "8xdfdjbgd",
        "link_id": "8xdfm9vmz",
        "date_created": "1744930048464",
        "userid": "395492",
        "workspace_id": "333"
    }
]
```

### Task Dependencies

Dependent tasks can be [added](https://developer.clickup.com/reference/adddependency) and [removed](https://developer.clickup.com/reference/deletedependency) via the task relationship API.

The [GET Task API](https://developer.clickup.com/reference/gettask) returns dependent tasks in the response body:

```json
"dependencies": [
    {
        "task_id": "8xdfm9vmz",
        "depends_on": "8xdfe67cz",
        "type": 1,
        "date_created": "1744930371817",
        "userid": "395492",
        "workspace_id": "333",
        "chain_id": null
    }
]
```

## Setting Time Estimates

`time_estimate` values are in milliseconds.

## Using Custom Fields

You can set Custom Fields when creating a task using the [Create Task](https://developer.clickup.com/reference/createtask) endpoint. To update Custom Fields on an existing task, use the [Set Custom Field Value](https://developer.clickup.com/reference/setcustomfieldvalue) endpoint, as the [Update Task](https://developer.clickup.com/reference/updatetask) endpoint does not support updating Custom Fields.

## Formatting Task Descriptions

To include double quotation marks in `text_content`, `description`, or `markdown_description` fields, escape them with `\"`.

Example:

```json
"description": "Here is some text. \"This is speech.\" Additional text."
```

This appears as:

```
Here is some text. "This is speech." Additional text.
```

## Using Markdown in Task Descriptions

You can use `markdown_description` instead of `description` to format task descriptions with Markdown.

Supported Markdown features include:

Headers\
Emphasis\
Unordered/ordered lists\
Images and links\
Blockquotes\
Inline code

For more on Markdown syntax, see [GitHub’s guide](https://guides.github.com/features/mastering-markdown/).

## Large Requests and other Considerations

If a list contains many tasks and subtasks, the request body can become quite large, potentially causing API timeouts. We're developing API v3 to address these issues.
