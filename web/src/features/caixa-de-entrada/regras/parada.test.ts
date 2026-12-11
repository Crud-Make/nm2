import { describe, expect, it } from "vitest";

import { type ParadaDaConversa, textoDaParada } from "./parada";

const AGORA = new Date("2026-10-25T12:00:00Z");
const HORA = 3_600_000;

function parada(
  horas: number,
  extra: Partial<ParadaDaConversa> = {},
): ParadaDaConversa {
  return {
    faixa: "em_risco",
    desde: new Date(AGORA.getTime() - horas * HORA).toISOString(),
    vez: "escritorio",
    motivo: "silencio",
    ...extra,
  };
}

describe("textoDaParada", () => {
  it("conta em horas abaixo de 48 h", () => {
    expect(textoDaParada(parada(30), AGORA)).toBe("Sem resposta há 30 h");
    expect(textoDaParada(parada(47.9), AGORA)).toBe("Sem resposta há 47 h");
  });

  it("conta em dias a partir de 48 h", () => {
    expect(textoDaParada(parada(48), AGORA)).toBe("Sem resposta há 2 dias");
    expect(textoDaParada(parada(100, { faixa: "critica" }), AGORA)).toBe(
      "Sem resposta há 4 dias",
    );
  });

  it("diz quando a vez é do cliente", () => {
    expect(textoDaParada(parada(50, { vez: "cliente" }), AGORA)).toBe(
      "Cliente parado há 2 dias",
    );
  });

  it("reunião sem retorno não mostra tempo", () => {
    const reuniao = parada(80, {
      faixa: "critica",
      motivo: "reuniao_sem_retorno",
    });
    expect(textoDaParada(reuniao, AGORA)).toBe("Reunião sem retorno");
  });

  it("desde no futuro não vira tempo negativo", () => {
    expect(textoDaParada(parada(-2), AGORA)).toBe("Sem resposta há 0 h");
  });
});
