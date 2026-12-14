import { describe, expect, it } from "vitest";

import { consultaDoArroba, inserirMencao, opcoesDoArroba, TODOS } from "./mencao";

const EQUIPE = [
  { id: "eu", nome: "Thiago Nunes" },
  { id: "a", nome: "Ana Lima" },
  { id: "b", nome: "Álvaro Souza" },
  { id: "c", nome: "Bia Ana" },
];

describe("lista do @ (spec 070, item 9)", () => {
  it("abre no @ depois de espaço e lê o termo até o cursor", () => {
    expect(consultaDoArroba("oi @an", 6)).toEqual({ inicio: 3, termo: "an" });
    expect(consultaDoArroba("@", 1)).toEqual({ inicio: 0, termo: "" });
    expect(consultaDoArroba("email@an", 8)).toBeUndefined();
    expect(consultaDoArroba("oi @ana ", 8)).toBeUndefined();
  });

  it("filtra por palavra do nome sem acento, tira quem escreve e inclui @todos", () => {
    expect(opcoesDoArroba(EQUIPE, "", "eu").map((o) => o.id)).toEqual(["a", "b", "c", "todos"]);
    expect(opcoesDoArroba(EQUIPE, "an", "eu").map((o) => o.id)).toEqual(["a", "c"]);
    expect(opcoesDoArroba(EQUIPE, "alv", "eu").map((o) => o.marca)).toEqual(["Álvaro"]);
    expect(opcoesDoArroba(EQUIPE, "to", "eu")).toEqual([TODOS]);
  });

  it("insere @PrimeiroNome com espaço e põe o cursor depois", () => {
    const [ana] = opcoesDoArroba(EQUIPE, "an", "eu");
    expect(inserirMencao("oi @an tudo", 3, 6, ana!)).toEqual({ texto: "oi @Ana  tudo", cursor: 8 });
  });
});
