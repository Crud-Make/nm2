import { describe, expect, it } from "vitest";

import { agruparTarefas, posicaoAoSoltar } from "./regras";
import { A_FAZER, ANDAMENTO, FEITO, STATUS, tarefa } from "./teste/dados";

describe("agruparTarefas", () => {
  it("segue a ordem dos grupos e deixa de fora status sem tarefa", () => {
    const grupos = agruparTarefas(STATUS, [
      tarefa("t1", "Uma", FEITO),
      tarefa("t2", "Duas", A_FAZER),
    ]);
    expect(grupos.map((g) => [g.status.nome, g.tarefas.length])).toEqual([
      ["A fazer", 1],
      ["Concluído", 1],
    ]);
    expect(grupos.some((g) => g.status.id === ANDAMENTO)).toBe(false);
  });
});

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
