<!-- Fonte: https://developer.clickup.com/docs/task-comments-pagination — baixado em 06/11/2026. Cópia da documentação oficial do ClickUp para consulta; em dúvida, vale a página original. -->

---
updatedAt: 2025-11-26T22:36:07.000Z
agentTools:
  projectIndex: https://developer.clickup.com/llms.txt
---

# Task comments pagination

Learn how to request additional pages of task comments.

[Get Task Comments](https://developer.clickup.com/reference/gettaskcomments#/) returns comments in reverse chronological order (**newest to oldest**).

By default, the request returns the 25 most recent comments.

You must use both the `start`(date) and `start_id`(comment ID) query parameters to request additional pages of task comments.

The "start" parameters tell ClickUp where to start looking for the next page of comments.

## How to page through all available task comments

### Call 1: GET `/task/{task_id}/comment`

**Returns:** Comments 1–25 (newest).

**Action:**

1. Take  the `id` and `date` from the last comment in the array.
2. Insert them in the `start_id`and `start` query parameters of your next request.

### Call 2: GET `/task/{task_id}/comment?start_id={id}&start={date}`

**Returns:** Comments 26–50 (next oldest).

<br />
