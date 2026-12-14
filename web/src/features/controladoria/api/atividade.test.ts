import { describe, expect, it } from "vitest";

import { textoDoEvento, type EventoDaPasta } from "./atividade";

const EU = "00000000-0000-4000-8000-000000000001";
const ANA = { id: "00000000-0000-4000-8000-000000000002", nome: "Ana" };
const base = {
  id: "00000000-0000-4000-8000-000000000900",
  criadoEm: "2026-12-14T12:00:00Z",
};
const ev = (
  e: Partial<EventoDaPasta> & Pick<EventoDaPasta, "tipo">,
): EventoDaPasta => ({
  ...base,
  ...e,
});

describe("texto das mudanças da pasta (spec 074, cenário 8)", () => {
  it("quem está logado vira Você e o status sai pelo rótulo", () => {
    const e = ev({
      tipo: "status",
      de: "falta_documento",
      para: "em_andamento",
      autor: { id: EU, nome: "Eu" },
    });
    expect(textoDoEvento(e, EU)).toBe(
      "Você alterou o status de Falta documento para Em andamento",
    );
  });

  it("outra pessoa aparece pelo nome", () => {
    expect(
      textoDoEvento(
        ev({ tipo: "anexo", para: "Comprovante de endereço", autor: ANA }),
        EU,
      ),
    ).toBe("Ana anexou Comprovante de endereço");
    expect(
      textoDoEvento(
        ev({
          tipo: "responsavel",
          para: "Carlos",
          autor: { id: "p", nome: "Pedro" },
        }),
        EU,
      ),
    ).toBe("Pedro passou o responsável para Carlos");
  });

  it("prioridade, cor e criação", () => {
    expect(
      textoDoEvento(
        ev({ tipo: "urgencia", de: "normal", para: "alta", autor: ANA }),
        EU,
      ),
    ).toBe("Ana mudou a prioridade para Alta");
    expect(
      textoDoEvento(ev({ tipo: "cor", para: "verde", autor: ANA }), EU),
    ).toBe("Ana mudou a cor");
    expect(
      textoDoEvento(ev({ tipo: "criada", autor: { id: EU, nome: "Eu" } }), EU),
    ).toBe("Você criou a pasta");
  });

  it("sem autor e sem responsável novo", () => {
    expect(textoDoEvento(ev({ tipo: "responsavel", de: "Carlos" }), EU)).toBe(
      "O sistema tirou o responsável",
    );
  });
});
