import { describe, expect, it } from "vitest";

import type { PreparoDaAudiencia } from "../../api/preparo-ia";
import { audienciaDeExemplo } from "../../teste/dados";
import { gerarArquivo } from "./documento";

const preparo: PreparoDaAudiencia = {
  modo: "resumo",
  titulo: "Resumo do processo de exemplo",
  paragrafos: ["Primeiro parágrafo do resumo de exemplo."],
  blocos: [{ titulo: "Pontos de atenção", itens: ["Item de exemplo"] }],
  aviso: "Aviso de exemplo",
  geradoEm: "2026-11-01T12:00:00Z",
};

describe("gerarArquivo", () => {
  it("gera o PDF de verdade, com o nome do cliente e o dia", async () => {
    const { blob, nome } = await gerarArquivo(audienciaDeExemplo, preparo, "pdf");
    expect(blob.size).toBeGreaterThan(0);
    expect(blob.type).toBe("application/pdf");
    expect(nome).toMatch(/^preparo-cliente-exemplo-\d{4}-\d{2}-\d{2}\.pdf$/);
  });

  it("gera o Word de verdade", async () => {
    const { blob, nome } = await gerarArquivo(audienciaDeExemplo, preparo, "docx");
    expect(blob.size).toBeGreaterThan(0);
    expect(blob.type).toBe(
      "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
    );
    expect(nome.endsWith(".docx")).toBe(true);
  });
});
