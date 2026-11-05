import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { MetaFinanceira } from "../api/metas";
import type { PainelFinanceiro } from "../api/painel";
import { painelZerado } from "../mocks/painel";
import { MetaDoPeriodo } from "./meta-do-periodo";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const META_ID = "11111111-1111-4111-8111-111111111111";
const painel: PainelFinanceiro = {
  ...painelZerado,
  recebidoCentavos: 580000,
  meta: {
    id: META_ID,
    valorAlvoCentavos: 1000000,
    faltaCentavos: 420000,
    faltaPorDiaUtilCentavos: 46667,
  },
};
const tarefa = (id: string, dono: string, concluida = false) => ({
  id,
  responsavel: { id: dono, nome: dono === "eu" ? "Ana" : "Bruno" },
  descricao: `tarefa ${id}`,
  valorEsperadoCentavos: null,
  concluida,
  concluidaEm: null,
  ordem: 0,
});
const meta: MetaFinanceira = {
  id: META_ID,
  periodo: "mensal",
  inicio: "2026-11-01",
  valorAlvoCentavos: 1000000,
  observacao: null,
  tarefas: [tarefa("t1", "eu"), tarefa("t2", "outro", true)],
};

function montar(p: PainelFinanceiro, admin: boolean) {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <MetaDoPeriodo painel={p} admin={admin} euId="eu" />
    </QueryClientProvider>,
  );
}

describe("meta do período", () => {
  it("mostra o progresso, o falta por dia útil e quem faz o quê", async () => {
    servidor.use(http.get("*/v1/metas-financeiras", () => HttpResponse.json({ itens: [meta] })));
    montar(painel, false);
    expect(screen.getByText("58%")).toBeTruthy();
    expect(screen.getByText("R$ 466,67")).toBeTruthy();
    expect(await screen.findByText("1 de 2 feitas")).toBeTruthy();
    const [minha, alheia] = screen.getAllByRole("checkbox");
    expect(minha?.hasAttribute("disabled")).toBe(false);
    expect(alheia?.hasAttribute("disabled")).toBe(true);
    expect(screen.queryByRole("button", { name: "Definir meta" })).toBeNull();
  });

  it("marca a própria tarefa e avisa no 403", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.get("*/v1/metas-financeiras", () => HttpResponse.json({ itens: [meta] })),
      http.patch("*/v1/tarefas-meta/t1", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ title: "proibido" }, { status: 403 });
      }),
    );
    montar(painel, false);
    await screen.findByText("1 de 2 feitas");
    fireEvent.click(screen.getAllByRole("checkbox")[0] as HTMLElement);
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Só o responsável ou o administrador marca esta tarefa.",
    );
    expect(corpos).toEqual([{ concluida: true }]);
  });

  it("sem meta, o admin define com valor e tarefa sugerida", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.get("*/v1/metas-financeiras", () => HttpResponse.json({ itens: [] })),
      http.get("*/v1/usuarios", () =>
        HttpResponse.json({ itens: [{ id: "eu", nome: "Ana", papel: "admin", email: "a@x" }] }),
      ),
      http.put("*/v1/metas-financeiras", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(meta);
      }),
    );
    montar({ ...painelZerado, meta: null }, true);
    expect(screen.getByText(/Nenhuma meta para este período/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Definir meta" }));
    fireEvent.change(await screen.findByPlaceholderText("R$ 30.000,00"), {
      target: { value: "3000000" },
    });
    fireEvent.click(screen.getByRole("button", { name: "+ Cobrar as parcelas em atraso" }));
    fireEvent.click(screen.getByRole("button", { name: "Salvar meta" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({
      periodo: "mensal",
      valorAlvoCentavos: 3000000,
      observacao: null,
      tarefas: [
        {
          id: null,
          responsavelId: null,
          descricao: "Cobrar as parcelas em atraso",
          valorEsperadoCentavos: null,
        },
      ],
    });
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
  });
});
