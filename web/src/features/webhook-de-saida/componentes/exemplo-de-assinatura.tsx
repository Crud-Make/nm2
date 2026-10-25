const EXEMPLO = `// Node.js: confira antes de usar o corpo
const partes = req.headers["x-webhook-assinatura"].split(",").map((p) => p.split("="));
const t = partes.find(([k]) => k === "t")[1];
const { idEntrega } = JSON.parse(corpoBruto);
const esperado = crypto.createHmac("sha256", SEGREDO)
  .update(\`\${t}.\${idEntrega}.\${corpoBruto}\`).digest("hex");
const valida = partes.some(([k, v]) => k === "v1" && v === esperado);
// inválida: recuse; idEntrega já visto: ignore`;

export function ExemploDeAssinatura() {
  return (
    <details className="text-sm">
      <summary className="cursor-pointer font-medium">
        Como o outro sistema confere a assinatura
      </summary>
      <p className="mt-2 text-muted-foreground">
        Cada envio leva <code className="font-mono">X-Webhook-Assinatura: t=…,v1=…</code>. O v1 é o
        HMAC-SHA256 do segredo sobre <code className="font-mono">t.idEntrega.corpo</code>. Depois de
        trocar o segredo, por 24 h vêm as duas assinaturas.
      </p>
      <pre className="mt-2 overflow-x-auto rounded-lg border bg-card p-3 font-mono text-xs">
        {EXEMPLO}
      </pre>
    </details>
  );
}
