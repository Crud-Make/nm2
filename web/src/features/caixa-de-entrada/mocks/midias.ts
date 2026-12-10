import { http, HttpResponse } from "msw";

import { criarMensagens } from "./dados";

// arquivos de exemplo do modo mock, gerados aqui para não versionar binário
const svgDeExemplo = `<svg xmlns="http://www.w3.org/2000/svg" width="480" height="360" viewBox="0 0 480 360">
<rect width="480" height="360" fill="#cbd5e1"/><circle cx="360" cy="100" r="40" fill="#f8fafc"/>
<path d="M0 360l150-170 110 120 70-60 150 110z" fill="#64748b"/>
<text x="24" y="40" font-family="sans-serif" font-size="20" fill="#0f172a">Foto de exemplo (modo mock)</text>
</svg>`;

const pdfDeExemplo = `%PDF-1.4
1 0 obj<</Type/Catalog/Pages 2 0 R>>endobj
2 0 obj<</Type/Pages/Kids[3 0 R]/Count 1>>endobj
3 0 obj<</Type/Page/Parent 2 0 R/MediaBox[0 0 360 120]/Contents 4 0 R/Resources<</Font<</F1 5 0 R>>>>>>endobj
4 0 obj<</Length 56>>stream
BT /F1 16 Tf 20 60 Td (Documento de exemplo - mock) Tj ET
endstream endobj
5 0 obj<</Type/Font/Subtype/Type1/BaseFont/Helvetica>>endobj
trailer<</Root 1 0 R>>
%%EOF`;

// 2 s de tom baixo em WAV PCM 8 bits, 8 kHz, mono
function somDeExemplo(): ArrayBuffer {
  const taxa = 8000;
  const amostras = taxa * 2;
  const dados = new DataView(new ArrayBuffer(44 + amostras));
  const escrever = (posicao: number, texto: string) =>
    [...texto].forEach((letra, i) =>
      dados.setUint8(posicao + i, letra.charCodeAt(0)),
    );
  escrever(0, "RIFF");
  dados.setUint32(4, 36 + amostras, true);
  escrever(8, "WAVEfmt ");
  dados.setUint32(16, 16, true);
  dados.setUint16(20, 1, true);
  dados.setUint16(22, 1, true);
  dados.setUint32(24, taxa, true);
  dados.setUint32(28, taxa, true);
  dados.setUint16(32, 1, true);
  dados.setUint16(34, 8, true);
  escrever(36, "data");
  dados.setUint32(40, amostras, true);
  for (let i = 0; i < amostras; i += 1)
    dados.setUint8(
      44 + i,
      128 + Math.round(16 * Math.sin((2 * Math.PI * 330 * i) / taxa)),
    );
  return dados.buffer;
}

function arquivoDeExemplo(mime: string): BodyInit | undefined {
  if (mime === "image/svg+xml") return svgDeExemplo;
  if (mime === "application/pdf") return pdfDeExemplo;
  if (mime.startsWith("audio/")) return somDeExemplo();
  return undefined;
}

const problema = (status: number, title: string) =>
  HttpResponse.json(
    { status, title },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

// GET /v1/mensagens/{id}/midia do contrato: 404 sem mídia, 409 enquanto baixa ou indisponível
export function handlersDeMidia() {
  const mensagens = [...criarMensagens().values()].flat();
  return [
    http.get("*/v1/mensagens/:id/midia", ({ params, request }) => {
      const midia = mensagens.find((m) => m.id === params.id)?.midia;
      if (midia === undefined) return problema(404, "mensagem nao encontrada");
      const corpo = midia.disponivel ? arquivoDeExemplo(midia.mime) : undefined;
      if (corpo === undefined) return problema(409, "midia indisponivel");
      const baixar = new URL(request.url).searchParams.get("baixar") === "true";
      const headers = new Headers({
        "Content-Type": midia.mime,
        "X-Content-Type-Options": "nosniff",
      });
      if (baixar)
        headers.set(
          "Content-Disposition",
          `attachment; filename="${midia.nomeArquivo ?? "arquivo"}"`,
        );
      return new HttpResponse(corpo, { headers });
    }),
  ];
}
