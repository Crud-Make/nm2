import { describe, expect, it } from "vitest";

import { prazosFatais, type Tarefa } from "./pendencias";

const t = (id: string, extra: Partial<Tarefa> = {}): Tarefa => ({
  tarefaId: id,
  titulo: id,
  status: "pendente",
  prazoFatal: false,
  ...extra,
});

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
});
