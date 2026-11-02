import { describe, expect, it } from "vitest";

import { montarCorpo } from "./corpo";

const ANA = "0193a5c0-0000-7000-8000-000000000002";
const BRUNO = "0193a5c0-0000-7000-8000-000000000003";

function dados(campos: Record<string, string>, marcados: string[] = []): FormData {
  const formulario = new FormData();
  for (const [nome, valor] of Object.entries(campos)) formulario.set(nome, valor);
  for (const id of marcados) formulario.append("participante", id);
  return formulario;
}

describe("montar corpo da conversa", () => {
  it("cobra nome e participante do grupo", () => {
    expect(montarCorpo("grupo", dados({}), true, [ANA])).toBe("Dê um nome ao grupo");
    expect(montarCorpo("grupo", dados({ nome: "Plantão" }), false, [ANA])).toBe(
      "Selecione ao menos um participante",
    );
    expect(montarCorpo("canal", dados({}), true, [ANA])).toBe("Dê um nome ao canal");
  });

  it("grupo leva prioridade e o canal público leva a equipe", () => {
    expect(
      montarCorpo("grupo", dados({ nome: "Plantão", prioridade: "urgente" }, [ANA]), false, []),
    ).toEqual({
      tipo: "grupo",
      nome: "Plantão",
      participantes: [ANA],
      prioridade: "urgente",
    });
    expect(montarCorpo("canal", dados({ nome: "Avisos" }), true, [ANA, BRUNO])).toEqual({
      tipo: "canal",
      nome: "Avisos",
      publico: true,
      participantes: [ANA, BRUNO],
    });
  });

  it("canal privado usa só quem foi marcado e o temporário exige data futura", () => {
    expect(
      montarCorpo("canal", dados({ nome: "Avisos" }, [BRUNO]), false, [ANA, BRUNO]),
    ).toMatchObject({
      publico: false,
      participantes: [BRUNO],
    });
    const semData = dados({ nome: "Plantão", temporario: "1" }, [ANA]);
    expect(montarCorpo("grupo", semData, false, [])).toBe("Informe quando o grupo encerra");
    const futuro = dados({ nome: "Plantão", temporario: "1", encerraEm: "2026-12-01T10:00" }, [
      ANA,
    ]);
    const corpo = montarCorpo("grupo", futuro, false, []);
    expect(typeof corpo === "string").toBe(false);
  });
});
