import { describe, expect, it } from "vitest";

import { posicaoAoSoltar } from "./regras";

describe("posicaoAoSoltar", () => {
  it("soltar no primeiro põe no começo, sem depoisDeId", () => {
    expect(posicaoAoSoltar(["a", "b", "c"], "c", "a")).toEqual({
      posicao: {},
      ordem: ["c", "a", "b"],
    });
  });

  it("soltar no meio aponta o vizinho anterior", () => {
    expect(posicaoAoSoltar(["a", "b", "c"], "a", "c")).toEqual({
      posicao: { depoisDeId: "b" },
      ordem: ["b", "a", "c"],
    });
  });

  it("soltar em si mesmo ou fora dos irmãos não muda nada", () => {
    expect(posicaoAoSoltar(["a", "b"], "a", "a")).toBeUndefined();
    expect(posicaoAoSoltar(["a", "b"], "a", "z")).toBeUndefined();
  });
});
