import { describe, expect, it } from "vitest";

import type { ItemChecklist } from "./api/tipos";
import { arvoreDoChecklist } from "./checklist";

const item = (id: string, ordem: string, paiId?: string): ItemChecklist => ({
  id,
  checklistId: "c",
  texto: id,
  feito: false,
  ordem,
  paiId,
});

describe("árvore do checklist", () => {
  it("ordena pela chave e põe o filho embaixo do pai", () => {
    const ramos = arvoreDoChecklist([item("b", "a1"), item("a", "a0"), item("a2", "b", "a")]);
    expect(ramos.map((r) => r.item.id)).toEqual(["a", "b"]);
    expect(ramos[0]?.filhos.map((f) => f.id)).toEqual(["a2"]);
  });

  it("filho cujo pai não veio fica no primeiro nível", () => {
    expect(arvoreDoChecklist([item("x", "a0", "sumiu")]).map((r) => r.item.id)).toEqual(["x"]);
  });
});
