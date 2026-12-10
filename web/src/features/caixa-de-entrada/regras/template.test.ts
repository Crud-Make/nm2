import { describe, expect, it } from "vitest";

import type { Template } from "@/api/tipos";

import { previaDoTemplate, variaveisCompletas } from "./template";

const t: Template = {
  id: "t1",
  nome: "aviso",
  idioma: "pt_BR",
  categoria: "utilidade",
  situacao: "aprovado",
  texto: "{{1}}, sua audiência é em {{2}}.",
  variaveis: [{ nome: "1" }, { nome: "2" }],
};

describe("template", () => {
  it("prévia troca só o que foi preenchido", () => {
    expect(previaDoTemplate(t, { "1": "Maria" })).toBe(
      "Maria, sua audiência é em {{2}}.",
    );
  });
  it("completo só com todas as variáveis", () => {
    expect(variaveisCompletas(t, { "1": "Maria", "2": " " })).toBe(false);
    expect(variaveisCompletas(t, { "1": "Maria", "2": "12/11" })).toBe(true);
  });
});
