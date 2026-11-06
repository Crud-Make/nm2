<!-- Fonte: https://developer.clickup.com/docs/rate-limits — baixado em 06/11/2026. Cópia da documentação oficial do ClickUp para consulta; em dúvida, vale a página original. -->

---
updatedAt: 2026-09-17T20:12:29.000Z
agentTools:
  projectIndex: https://developer.clickup.com/llms.txt
---

# Rate Limits

Understand the rate limits that apply to the ClickUp API.

# Rate Limits

The ClickUp API applies rate limits per token. These limits apply to both personal and OAuth tokens and vary by <Glossary>Workspace</Glossary> Plan of the Workspace hosting the token.

## Rate Limits by Workspace Plan

| Plan                         | Limit/minute\* |
| ---------------------------- | -------------- |
| FreeForever                  | 100            |
| Unlimited                    | 100            |
| Business                     | 100            |
| Business Plus                | 1,000          |
| Enterprise / Enterprise Plus | 10,000         |

\* requests per minute per token.

## **E**rror handling

If you exceed the rate limit, the API returns a `HTTP 429` status code.<br />The response header on error contains

* `X-RateLimit-Limit` - Current rate limit for the token.
* `X-RateLimit-Remaining` - Number of requests remaining in the current rate limit window.
* `X-RateLimit-Reset` - Time when the rate limit will reset, in Unix timestamp format.

<Callout icon="👍" theme="okay">
  ### Tip

  Learn more about [ClickUp Plans](https://clickup.com/pricing).
</Callout>
