<!-- Fonte: https://raw.githubusercontent.com/microsoft/TypeScript-Website/v2/packages/tsconfig-reference/copy/en/options/strict.md — baixado em 22/10/2026. Cópia da documentação oficial para consulta; em dúvida, vale a original e os tipos em web/node_modules. -->

---
display: "Strict"
oneline: "Enable all strict type-checking options."
---

The `strict` flag enables a wide range of type checking behavior that results in stronger guarantees of program correctness.
Turning this on is equivalent to enabling all of the _strict mode family_ options, which are outlined below.
You can then turn off individual strict mode family checks as needed.

Future versions of TypeScript may introduce additional stricter checking under this flag, so upgrades of TypeScript might result in new type errors in your program.
When appropriate and possible, a corresponding flag will be added to disable that behavior.
