import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { ParecerDaLigacao } from "./parecer-da-ligacao";
import { prazoDoDia } from "./sugerir-tarefa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const parecer = { oQueFoiPrometido: [{ oQue: "Mandar a cópia do laudo", quando: "sexta" }] };

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <ParecerDaLigacao parecer={parecer} />
    </QueryClientProvider>,
  );
}

describe("SugerirTarefa", () => {
  it("nada vira tarefa sem o clique: sem chamada à API ao abrir o parecer", () => {
    montar();
    expect(screen.getByRole("button", { name: "Criar tarefa" })).toBeTruthy();
  });

  it("aceita a sugestão com a promessa e o prazo escolhido", async () => {
    let corpo: unknown;
    let chave: string | null = null;
    servidor.use(
      http.post("*/v1/tarefas", async ({ request }) => {
        corpo = await request.json();
        chave = request.headers.get("Idempotency-Key");
        return HttpResponse.json({ id: "t1" }, { status: 201 });
      }),
    );
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Criar tarefa" }));
    expect(screen.getByLabelText<HTMLInputElement>("Descrição da tarefa").value).toBe(
      "Mandar a cópia do laudo",
    );
    fireEvent.change(screen.getByLabelText("Prazo da tarefa"), { target: { value: "2026-11-06" } });
    fireEvent.click(screen.getByRole("button", { name: "Criar" }));
    expect(await screen.findByText("Tarefa criada")).toBeTruthy();
    expect(corpo).toEqual({
      descricao: "Mandar a cópia do laudo",
      prazo: prazoDoDia("2026-11-06"),
    });
    expect(chave).toBeTruthy();
  });

  it("erro deixa tentar de novo", async () => {
    servidor.use(http.post("*/v1/tarefas", () => new HttpResponse(null, { status: 503 })));
    montar();
    fireEvent.click(screen.getByRole("button", { name: "Criar tarefa" }));
    fireEvent.click(screen.getByRole("button", { name: "Criar" }));
    expect(await screen.findByText("Não consegui criar a tarefa. Tente de novo.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Criar" })).toBeTruthy();
  });

  it("sem data, a tarefa vai sem prazo", () => {
    expect(prazoDoDia("")).toBeUndefined();
  });
});
