import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { PedidoDeStatus } from "../api/status";
import { A_FAZER, ANDAMENTO, ESPACO, FEITO, LISTA, STATUS, espaco, lista } from "../teste/dados";
import { EditorDeStatus } from "./editor-de-status";

const servidor = setupServer(
  http.get("*/v1/clicknm/modelos-status", () =>
    HttpResponse.json({ itens: [{ id: "m1", nome: "Kanban", deFabrica: true, itens: STATUS }] }),
  ),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  const aoFechar = vi.fn();
  render(
    <QueryClientProvider client={queryClient}>
      <EditorDeStatus no={{ tipo: "espaco", espaco: espaco() }} aoFechar={aoFechar} />
    </QueryClientProvider>,
  );
  return { aoFechar };
}

const proprios = { herdado: false, donoTipo: "espaco", donoId: ESPACO, itens: STATUS };

describe("editor de status", () => {
  it("tirar um status pede o destino das tarefas e mostra o que falta no 422", async () => {
    const pedidos: PedidoDeStatus[] = [];
    let respostas = 0;
    servidor.use(
      http.get("*/v1/clicknm/espacos/:id/status", () => HttpResponse.json(proprios)),
      http.put("*/v1/clicknm/espacos/:id/status", async ({ request }) => {
        pedidos.push((await request.json()) as PedidoDeStatus);
        respostas += 1;
        if (respostas === 1) {
          return HttpResponse.json(
            { status: 422, title: "Faltou o destino de status com tarefa", faltam: [ANDAMENTO] },
            { status: 422 },
          );
        }
        return HttpResponse.json(proprios);
      }),
    );
    const { aoFechar } = montar();
    fireEvent.click(await screen.findByRole("button", { name: "Tirar Em andamento" }));
    fireEvent.click(screen.getByRole("button", { name: "Escolher destino das tarefas" }));
    const destino = await screen.findByRole("combobox", {
      name: "Destino das tarefas de Em andamento",
    });
    fireEvent.change(destino, { target: { value: FEITO } });
    fireEvent.click(screen.getByRole("button", { name: "Gravar status" }));
    expect(await screen.findByText("Faltou o destino de status com tarefa")).toBeTruthy();
    expect(destino.getAttribute("aria-invalid")).toBe("true");
    fireEvent.click(screen.getByRole("button", { name: "Gravar status" }));
    await vi.waitFor(() => expect(aoFechar).toHaveBeenCalled());
    expect(pedidos[0]).toEqual({
      proprios: true,
      status: [
        { id: A_FAZER, nome: "A fazer", cor: "#6b7280", grupo: "nao_iniciado" },
        { id: FEITO, nome: "Concluído", cor: "#6b7280", grupo: "fechado" },
      ],
      mapa: [{ deStatusId: ANDAMENTO, paraStatusId: FEITO }],
    });
  });

  it("sem status em Fechado não grava e diz por quê", async () => {
    servidor.use(http.get("*/v1/clicknm/espacos/:id/status", () => HttpResponse.json(proprios)));
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Tirar Concluído" }));
    fireEvent.click(screen.getByRole("button", { name: "Escolher destino das tarefas" }));
    expect(await screen.findByText("Fechado precisa de ao menos um status")).toBeTruthy();
  });

  it("lista que herda mostra Herdar do pai marcado e os status do pai", async () => {
    servidor.use(
      http.get("*/v1/clicknm/listas/:id/status", () =>
        HttpResponse.json({ ...proprios, herdado: true }),
      ),
      http.get("*/v1/clicknm/espacos/:id/status", () => HttpResponse.json(proprios)),
    );
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <EditorDeStatus no={{ tipo: "lista", lista: lista(LISTA, "Entrada") }} aoFechar={vi.fn()} />
      </QueryClientProvider>,
    );
    const herdar = await screen.findByRole("radio", { name: "Herdar do pai" });
    expect((herdar as HTMLInputElement).checked).toBe(true);
    expect(screen.getByText(/A fazer, Em andamento, Concluído/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Gravar status" }).hasAttribute("disabled")).toBe(
      true,
    );
  });
});

describe("editor de status: limite de andamento", () => {
  it("grava o limite de andamento por status e recusa fora de 1 a 999", async () => {
    const pedidos: PedidoDeStatus[] = [];
    servidor.use(
      http.get("*/v1/clicknm/espacos/:id/status", () => HttpResponse.json(proprios)),
      http.put("*/v1/clicknm/espacos/:id/status", async ({ request }) => {
        pedidos.push((await request.json()) as PedidoDeStatus);
        return HttpResponse.json(proprios);
      }),
    );
    const { aoFechar } = montar();
    const limite = await screen.findByRole("spinbutton", {
      name: "Limite de andamento de Em andamento",
    });
    fireEvent.change(limite, { target: { value: "0" } });
    fireEvent.click(screen.getByRole("button", { name: "Gravar status" }));
    expect(await screen.findByText(/O limite de andamento vai de 1 a 999/)).toBeTruthy();
    fireEvent.change(limite, { target: { value: "3" } });
    fireEvent.click(screen.getByRole("button", { name: "Gravar status" }));
    await vi.waitFor(() => expect(aoFechar).toHaveBeenCalled());
    expect(pedidos[0]?.status?.find((s) => s.id === ANDAMENTO)?.limiteAndamento).toBe(3);
    expect(pedidos[0]?.status?.find((s) => s.id === A_FAZER)).not.toHaveProperty("limiteAndamento");
  });
});
