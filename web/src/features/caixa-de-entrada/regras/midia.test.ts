import { describe, expect, it } from "vitest";

import {
  duracaoLegivel,
  extensaoDoDocumento,
  situacaoDaMidia,
  tamanhoLegivel,
} from "./midia";

const pronta = { disponivel: true, mime: "application/pdf", tamanho: 10 };
const agora = Date.parse("2026-10-23T12:00:00Z");
const ha = (dias: number) =>
  new Date(agora - dias * 24 * 60 * 60_000).toISOString();

describe("mídia", () => {
  it("tamanho legível em B, KB e MB", () => {
    expect(tamanhoLegivel(512)).toBe("512 B");
    expect(tamanhoLegivel(245_760)).toBe("240 KB");
    expect(tamanhoLegivel(1_572_864)).toBe("1,5 MB");
  });

  it("duração em m:ss, sem NaN quando o navegador não sabe", () => {
    expect(duracaoLegivel(65.4)).toBe("1:05");
    expect(duracaoLegivel(Number.POSITIVE_INFINITY)).toBe("0:00");
    expect(duracaoLegivel(Number.NaN)).toBe("0:00");
  });

  it("extensão pelo nome do arquivo ou pelo mime", () => {
    expect(
      extensaoDoDocumento({ ...pronta, nomeArquivo: "peticao.docx" }),
    ).toBe("DOCX");
    expect(extensaoDoDocumento(pronta)).toBe("PDF");
    expect(extensaoDoDocumento({ ...pronta, mime: "application/zip" })).toBe(
      "ARQ",
    );
  });

  it("otimista e não enviada nunca pedem o arquivo", () => {
    const semArquivo = { ...pronta, disponivel: false };
    expect(
      situacaoDaMidia(
        { status: "enviando", enviadaEm: ha(0) },
        semArquivo,
        agora,
      ),
    ).toBe("enviando");
    expect(
      situacaoDaMidia(
        { status: "falhou", enviadaEm: ha(0) },
        semArquivo,
        agora,
      ),
    ).toBe("nao_enviada");
  });

  it("recebida sem arquivo: baixando até 7 dias, depois indisponível", () => {
    const semArquivo = { ...pronta, disponivel: false };
    expect(
      situacaoDaMidia(
        { status: "recebida", enviadaEm: ha(1) },
        semArquivo,
        agora,
      ),
    ).toBe("baixando");
    expect(
      situacaoDaMidia(
        { status: "recebida", enviadaEm: ha(8) },
        semArquivo,
        agora,
      ),
    ).toBe("indisponivel");
    expect(
      situacaoDaMidia({ status: "recebida", enviadaEm: ha(8) }, pronta, agora),
    ).toBe("pronta");
  });
});
