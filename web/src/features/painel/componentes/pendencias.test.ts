import { describe, expect, it } from "vitest";

import { pendenciasPorPessoa, prazosFatais, type Tarefa } from "./pendencias";

const t = (id: string, extra: Partial<Tarefa> = {}): Tarefa => ({
  tarefaId: id,
  titulo: id,
  status: "pendente",
  prazoFatal: false,
  ...extra,
});
const ana = { id: "a", nome: "Ana" };
const bia = { id: "b", nome: "Bia" };

describe("pendências", () => {
  it("separa prazo fatal vencido do que vence nas próximas 48 h, sem concluídas", () => {
    const agora = new Date("2026-12-22T15:00:00Z");
    const r = prazosFatais(
      [
        t("depois", { prazoFatal: true, prazo: "2026-12-23T10:00:00Z" }),
        t("vencida", { prazoFatal: true, prazo: "2026-12-22T09:00:00Z" }),
        t("feita", { prazoFatal: true, prazo: "2026-12-21T09:00:00Z", status: "concluida" }),
        t("comum", { prazo: "2026-12-22T16:00:00Z" }),
      ],
      agora,
    );
    expect(r.vencidos.map((x) => x.tarefaId)).toEqual(["vencida"]);
    expect(r.proximos.map((x) => x.tarefaId)).toEqual(["depois"]);
  });

  it("agrupa por pessoa, conta fatais, ordena por quantidade e as tarefas por prazo", () => {
    const grupos = pendenciasPorPessoa([
      t("a2", { responsavel: ana, prazo: "2026-12-30T10:00:00Z" }),
      t("b1", { responsavel: bia }),
      t("a1", { responsavel: ana, prazo: "2026-12-23T10:00:00Z", prazoFatal: true }),
      t("x", {}),
      t("a3", { responsavel: ana, status: "concluida" }),
    ]);
    expect(grupos.map((g) => [g.nome, g.tarefas.map((x) => x.tarefaId), g.fatais])).toEqual([
      ["Ana", ["a1", "a2"], 1],
      ["Bia", ["b1"], 0],
      ["Sem responsável", ["x"], 0],
    ]);
  });
});
