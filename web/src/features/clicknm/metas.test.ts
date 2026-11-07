import { describe, expect, it } from "vitest";

import { ErroDaApi } from "@/api/erro";

import { ErroDaMeta } from "./api/metas";
import { erroDosCampos, formatarDia, formatarValor, lerNumero, resumoDoAlvo } from "./metas";
import { ALVOS } from "./teste/metas";

describe("metas: formatos", () => {
  it("prazo sem hora vira dd/mm/aaaa sem pular de dia", () => {
    expect(formatarDia("2026-12-31")).toBe("31/12/2026");
    expect(formatarDia(undefined)).toBe("Sem prazo");
  });

  it("moeda pelo código ISO; número com a unidade", () => {
    expect(formatarValor("moeda", 1234.56, undefined)).toBe("R$ 1.234,56");
    expect(formatarValor("numero", 1500, "processos")).toBe("1.500 processos");
  });

  it("resumo de cada tipo de alvo", () => {
    expect(ALVOS.map(resumoDoAlvo)).toEqual([
      "5 petições de 10 petições",
      "Não feito",
      "3 de 4 tarefas concluídas",
    ]);
  });

  it("lê número com vírgula ou ponto; texto vira undefined", () => {
    expect(lerNumero("1.234,5")).toBe(1234.5);
    expect(lerNumero("12.5")).toBe(12.5);
    expect(lerNumero("")).toBeUndefined();
    expect(lerNumero("abc")).toBeUndefined();
  });
});

describe("metas: erros", () => {
  it("403 diz que só os donos editam", () => {
    expect(erroDosCampos(new ErroDaApi(403, undefined, "x")).texto).toMatch(/Só os donos editam/);
  });

  it("422 leva o campo do detail", () => {
    const erro = new ErroDaMeta("Dono fora do escritório", "donoIds", "x");
    expect(erroDosCampos(erro, ["donoIds"])).toEqual({
      campo: "donoIds",
      texto: "Dono fora do escritório",
    });
  });

  it("422 de campo que a tela não tem (limite de alvos) vira erro geral", () => {
    const erro = new ErroDaMeta("A meta já tem 50 alvos", "alvos", "x");
    expect(erroDosCampos(erro, ["nome"])).toEqual({ texto: "A meta já tem 50 alvos" });
  });
});
