import { describe, expect, it } from "vitest";

import type { DadosDaMemoria } from "./dados";
import { linhasEmTexto, nomeDoArquivo, parametros } from "./dados";
import { memoriaEmExcel } from "./excel";
import { memoriaEmPdf } from "./pdf";
import { memoriaEmWord } from "./word";

const dados: DadosDaMemoria = {
  escritorio: "Escritório Teste",
  geradoEm: new Date("2026-11-05T12:00:00Z"),
  entrada: {
    dib: "2022-03-10",
    rmiCentavos: 141200,
    dataFinal: "2024-06-30",
    dataAjuizamento: "2024-07-01",
    dataCitacao: null,
    incluirDecimoTerceiro: true,
    noSalarioMinimo: false,
    jaRecebidoCentavos: 0,
  },
  resultado: {
    parcelas: [
      {
        competencia: "2019-01",
        descricao: "jan/2019",
        valorOriginalCentavos: 100000,
        correcaoCentavos: 0,
        jurosCentavos: 0,
        valorAtualizadoCentavos: 0,
        prescrita: true,
      },
      {
        competencia: "2022-04",
        descricao: "abr/2022",
        valorOriginalCentavos: 141200,
        correcaoCentavos: 5000,
        jurosCentavos: 0,
        valorAtualizadoCentavos: 146200,
        prescrita: false,
      },
    ],
    somaOriginalCentavos: 141200,
    somaCorrecaoCentavos: 5000,
    somaJurosCentavos: 0,
    totalBrutoCentavos: 146200,
    jaRecebidoCentavos: 0,
    totalDevidoCentavos: 146200,
    quantasPrescritas: 1,
    valorPrescritoCentavos: 100000,
    tetoRpvCentavos: 8472000,
    enquadramento: "rpv",
    avisos: [],
    fundamentos: ["Correção pelo INPC (Tema 905 do STJ)."],
    indicesAte: "2024-06",
  },
};

describe("memória de cálculo", () => {
  it("marca a parcela prescrita e formata em reais", () => {
    const [prescrita, devida] = linhasEmTexto(dados);
    expect(prescrita?.[4]).toBe("PRESCRITA");
    expect(prescrita?.[2]).toBe("—");
    expect(devida?.[4]).toMatch(/1\.462,00/);
  });

  it("sem citação diz que ainda não houve e tira o salário mínimo do teto", () => {
    const p = Object.fromEntries(parametros(dados));
    expect(p["Data da citação"]).toBe("Ainda não houve citação");
    expect(p["Data prevista para protocolo"]).toBe("01/07/2024");
    expect(p["Salário mínimo de referência"]).toMatch(/1\.412,00/);
  });

  it("nomeia o arquivo pela data e extensão", () => {
    expect(nomeDoArquivo(dados, "xlsx")).toBe("memoria-de-calculo-2026-11-05.xlsx");
  });

  it("gera os três formatos com conteúdo", async () => {
    const [pdf, xlsx, docx] = await Promise.all([
      memoriaEmPdf(dados),
      memoriaEmExcel(dados),
      memoriaEmWord(dados),
    ]);
    expect(pdf.size).toBeGreaterThan(1000);
    expect(xlsx.type).toContain("spreadsheetml");
    expect(docx.size).toBeGreaterThan(1000);
  });
});
