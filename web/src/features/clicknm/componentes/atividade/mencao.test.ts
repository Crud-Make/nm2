import { describe, expect, it } from "vitest";

import { inserirMencao, mencionadosNoTexto, quemCombina, termoDaMencao } from "./mencao";

const equipe = [
  { id: "1", nome: "Ana Exemplo", papel: "atendente" as const, areas: [] },
  { id: "2", nome: "Júlia Exemplo", papel: "gestor" as const, areas: [] },
];

describe("menção", () => {
  it("acha o termo logo antes do cursor, não no meio de um e-mail", () => {
    expect(termoDaMencao("Oi @ju", 6)).toEqual({ inicio: 3, termo: "ju" });
    expect(termoDaMencao("ana@ju", 6)).toBeUndefined();
    expect(termoDaMencao("@", 1)).toEqual({ inicio: 0, termo: "" });
  });

  it("filtra sem acento e insere o nome com espaço", () => {
    expect(quemCombina(equipe, "jul").map((p) => p.id)).toEqual(["2"]);
    expect(inserirMencao("Oi @ju!", 3, 6, "Júlia Exemplo")).toEqual({
      texto: "Oi @Júlia Exemplo !",
      cursor: 18,
    });
  });

  it("só vale a menção que continua no texto", () => {
    expect(mencionadosNoTexto("Oi @Ana Exemplo", ["1", "2"], equipe)).toEqual(["1"]);
  });
});
