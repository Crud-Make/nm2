import { describe, expect, it } from "vitest";

import { diasQueFaltam, formatarMedida, listaDaRota, nomeDoModelo, textoDosDias } from "./sprints";

describe("regras das sprints", () => {
  it("monta a prévia do nome com as datas em dd/mm", () => {
    expect(nomeDoModelo("Sprint {N} ({INICIO} – {FIM})", 3, "2026-11-09", "2026-11-15")).toBe(
      "Sprint 3 (09/11 – 15/11)",
    );
  });

  it("conta os dias que faltam com o de hoje", () => {
    expect(diasQueFaltam("2026-11-15", "2026-11-09")).toBe(7);
    expect(textoDosDias("2026-11-15", "2026-11-15")).toBe("último dia");
    expect(textoDosDias("2026-11-15", "2026-11-16")).toBe("terminou");
  });

  it("formata a medida em horas ou pontos", () => {
    expect(formatarMedida(150, "estimativa")).toBe("2h 30m");
    expect(formatarMedida(13, "pontos")).toBe("13 pontos");
    expect(formatarMedida(1, "pontos")).toBe("1 ponto");
  });

  it("lê a lista da rota do aviso", () => {
    const id = "e0000000-0000-4000-8000-000000000003";
    expect(listaDaRota(`/clicknm/listas/${id}`)).toBe(id);
    expect(listaDaRota("/clicknm/tarefas/x")).toBeUndefined();
    expect(listaDaRota(undefined)).toBeUndefined();
  });
});
