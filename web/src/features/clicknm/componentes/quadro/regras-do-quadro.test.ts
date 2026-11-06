import { describe, expect, it } from "vitest";

import { A_FAZER, ANDAMENTO, TAREFA, TAREFA_2, tarefa } from "../../teste/dados";
import { acaoDoSoltar, deslocar, rotuloDoGrupo, type ColunaDaTarefa } from "./regras-do-quadro";

const colunas: ColunaDaTarefa[] = [
  {
    id: A_FAZER,
    rotulo: "A fazer",
    total: 2,
    itens: [tarefa(TAREFA, "Um", A_FAZER), tarefa(TAREFA_2, "Dois", A_FAZER)],
  },
  { id: ANDAMENTO, rotulo: "Em andamento", total: 0, itens: [] },
];

describe("regras do quadro", () => {
  it("traduz prioridade e prazo quando o rótulo vem vazio", () => {
    expect(rotuloDoGrupo("prioridade", "urgente", "")).toBe("Urgente");
    expect(rotuloDoGrupo("prazo", "esta_semana", "")).toBe("Esta semana");
    expect(rotuloDoGrupo("responsavel", "vazio", "")).toBe("Sem valor");
    expect(rotuloDoGrupo("status", A_FAZER, "A fazer")).toBe("A fazer");
  });

  it("deslocar move o cartão e os totais uma vez só, mesmo se a releitura já chegou", () => {
    const plano = acaoDoSoltar(
      "status",
      { itemId: TAREFA, deColunaId: A_FAZER, paraColunaId: ANDAMENTO },
      colunas,
      true,
    );
    expect(plano?.acao).toEqual({
      tipo: "status",
      movimento: { tarefaId: TAREFA, statusId: ANDAMENTO, posicao: undefined },
    });
    const depois = deslocar(colunas, plano!.deslocamento);
    expect(depois.map((c) => c.total)).toEqual([1, 1]);
    expect(depois[1]?.itens[0]?.statusId).toBe(ANDAMENTO);
    expect(deslocar(depois, plano!.deslocamento).map((c) => c.total)).toEqual([1, 1]);
  });

  it("não arrasta em outros agrupamentos nem soltando na mesma coluna sem cartão", () => {
    const soltura = { itemId: TAREFA, deColunaId: A_FAZER, paraColunaId: ANDAMENTO };
    expect(acaoDoSoltar("tag", soltura, colunas, true)).toBeUndefined();
    expect(
      acaoDoSoltar("status", { ...soltura, paraColunaId: A_FAZER }, colunas, true),
    ).toBeUndefined();
  });
});
