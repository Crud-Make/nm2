<!-- Fonte: https://developers.facebook.com/documentation/instagram-platform/webhooks/fields — baixado em 21/10/2026. Cópia da documentação oficial da Meta para consulta; em dúvida, vale a página original. -->

# Instagram webhook fields and permissions


Subscribe only to the webhook fields required by your integration. Field availability and permission requirements depend on the Instagram API setup used by your app.

| Instagram Webhook field | Instagram API setup with Instagram Login permissions | Instagram API setup with Facebook Login permissions | Instagram Messaging API<br>(Messenger Platform) permissions |
| --- | --- | --- | --- |
| `comments` | * `instagram_business_basic`<br>* `instagram_business_manage_comments` | * `instagram_basic`<br>* `instagram_manage_comments`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` | x |
| `live_comments` | * `instagram_business_basic`<br>* `instagram_business_manage_comments` | * `instagram_basic`<br>* `instagram_manage_comments`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` | x |
| `mentions` | Included in the `comments` webhook notification | * `instagram_basic`<br>* `instagram_manage_comments`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` | x |
| `message_echoes` | * `instagram_business_basic`<br>* `instagram_business_manage_comments` | x | Included in the `messages` webhook notification |
| `message_reactions` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `messages` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list`<br><br>For eligible connected apps, the `messages` notification can include [`message.admin_text`](https://developers.facebook.com/documentation/business-messaging/instagram-messaging/webhooks#admin-text) when a first-party Meta application hands off a conversation. |
| `messaging_handover` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `messaging_optins` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | x |
| `messaging_policy_enforcement` | x | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `messaging_postbacks` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `messaging_referral` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `messaging_seen` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `response_feedback` | x | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `standby` | * `instagram_business_basic`<br>* `instagram_business_manage_messages` | x | * `instagram_basic`<br>* `instagram_manage_messages`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` |
| `story_insights` | x | * `instagram_basic`<br>* `instagram_manage_insights`<br>* `pages_manage_metadata`<br>* `pages_read_engagement`<br>* `pages_show_list` | x |

## Next steps

- [Set up Instagram Webhooks](https://developers.facebook.com/documentation/instagram-platform/webhooks/setup)
- [Review webhook notification examples](https://developers.facebook.com/documentation/instagram-platform/webhooks/examples)
