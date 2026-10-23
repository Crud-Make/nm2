import type { FonteDeLead } from "./api/fontes";

// formulário pronto para colar no site; o envio vai direto para a URL da fonte
export function formularioHtml(fonte: FonteDeLead): string {
  return `<form action="${fonte.url}" method="POST">
  <input name="nome" placeholder="Nome" required>
  <input name="telefone" type="tel" placeholder="Telefone com DDD" required>
  <input name="email" type="email" placeholder="E-mail">
  <textarea name="mensagem" placeholder="Conte o que aconteceu"></textarea>
  <label>
    <input type="checkbox" name="consentimento" value="true" required>
    Aceito receber mensagens no WhatsApp
  </label>
  <button type="submit">Enviar</button>
</form>`;
}

// para Zapier e n8n (e qualquer sistema que envie JSON)
export function exemploCurl(fonte: FonteDeLead): string {
  const corpo = `{"nome":"Maria Souza","telefone":"(11) 98765-4321","email":"maria@exemplo.com","mensagem":"Fui demitida e não recebi a rescisão","consentimento":true,"idExterno":"lead-123"}`;
  const assinatura = fonte.temSegredo
    ? `  -H "X-Assinatura: <HMAC-SHA256 do corpo em hex>" \\\n`
    : "";
  return `curl -X POST "${fonte.url}" \\\n  -H "Content-Type: application/json" \\\n${assinatura}  -d '${corpo}'`;
}
