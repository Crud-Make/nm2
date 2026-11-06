<!-- Fonte: https://developer.clickup.com/docs/attachments — baixado em 06/11/2026. Cópia da documentação oficial do ClickUp para consulta; em dúvida, vale a página original. -->

---
updatedAt: 2025-09-04T18:39:20.000Z
agentTools:
  projectIndex: https://developer.clickup.com/llms.txt
---

# Attachments

Add attachments to tasks using the ClickUp API.

Upload attachments to tasks using the ClickUp API. This guide outlines the key requirements for file uploads.

<Callout icon="👀" theme="default">
  ### Note

  For detailed code examples, refer to the [Create Task docs](https://developer.clickup.com/reference/createtask).
</Callout>

## Key Requirements

* **Content-Type**: Use `multipart/form-data` in your request header, not `application/json`.
* **File Upload Structure**:
  * Attach files using the `attachment[]` array (e.g., `attachment[0]`, `attachment[1]`).
  * Optional query parameters: `custom_task_ids`, `team_id`.

### Limitations

* The maximum file size is 1 GB.
* No limitations on file types.

## API Endpoint

* **Endpoint**: [Create Task Attachment](https://developer.clickup.com/reference/createtaskattachment)
* **Method**: `POST`
* **Authorization**: Requires a valid API token.

### Error Handling

The API returns a `4xx` error, with the error code `GBUSED_005` when the account storage limit has been exceeded.

## Using Postman?

You can use multipart/form data using Postman by following [these instructions](https://learning.getpostman.com/docs/postman/sending-api-requests/requests/#form-data).
