import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Informe } from "../api/informes";
import { InformeDaEquipe } from "./informe-da-equipe";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "0199a1f0-0000-7000-8000-000000000001";
const informe: Informe = {
  id: ID,
  texto: "Equipe: fazer com prioridade o habeas corpus do Fernando",
  autorNome: "Thiago",
  criadoEm: "2026-12-17T12:30:00Z",
};

function montar(admin: boolean) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  return render(
    <QueryClientProvider client={queryClient}>
      <InformeDaEquipe admin={admin} />
    </QueryClientProvider>,
  );
}

function listar(itens: Informe[]) {
  return http.get("*/v1/informes", () => HttpResponse.json(itens));
}

describe("InformeDaEquipe do atendente", () => {
  it("atendente lê o informe sem botões", async () => {
    servidor.use(listar([informe]));
    montar(false);
    expect(await screen.findByText(informe.texto)).toBeTruthy();
    expect(screen.getByText("Thiago · 17/12 09:30")).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("atendente sem informe não vê a faixa", async () => {
    let pediu = false;
    servidor.use(
      http.get("*/v1/informes", () => {
        pediu = true;
        return HttpResponse.json([]);
      }),
    );
    const { container } = montar(false);
    await waitFor(() => expect(pediu).toBe(true));
    await waitFor(() => expect(container.innerHTML).toBe(""));
  });
});

describe("InformeDaEquipe do admin", () => {
  it("admin publica o informe com Idempotency-Key", async () => {
    let corpo: unknown = null;
    let chave: string | null = null;
    servidor.use(
      listar([]),
      http.post("*/v1/informes", async ({ request }) => {
        corpo = await request.json();
        chave = request.headers.get("Idempotency-Key");
        return HttpResponse.json(informe, { status: 201 });
      }),
    );
    montar(true);
    expect(
      await screen.findByText("Nenhum informe para a equipe"),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Escrever informe" }));
    fireEvent.change(screen.getByLabelText("Texto do informe"), {
      target: { value: informe.texto },
    });
    expect(screen.getByText(`${informe.texto.length}/500`)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Publicar informe" }));
    await waitFor(() => expect(corpo).toEqual({ texto: informe.texto }));
    expect(chave).toMatch(/^[0-9a-f-]{36}$/);
    await waitFor(() =>
      expect(screen.queryByLabelText("Texto do informe")).toBeNull(),
    );
  });

  it("admin vê o 422 junto do campo", async () => {
    servidor.use(
      listar([]),
      http.post("*/v1/informes", () =>
        HttpResponse.json(
          { title: "texto inválido", status: 422 },
          { status: 422 },
        ),
      ),
    );
    montar(true);
    fireEvent.click(
      await screen.findByRole("button", { name: "Escrever informe" }),
    );
    fireEvent.change(screen.getByLabelText("Texto do informe"), {
      target: { value: "x" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Publicar informe" }));
    expect((await screen.findByRole("alert")).textContent).toContain(
      "de 1 a 500 caracteres",
    );
  });

  it("admin encerra depois de confirmar", async () => {
    let encerrado = "";
    servidor.use(
      listar([informe]),
      http.post("*/v1/informes/:id/encerrar", ({ params }) => {
        encerrado = String(params.id);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Encerrar" }));
    expect(screen.getByText("Encerrar este informe?")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Sim" }));
    await waitFor(() => expect(encerrado).toBe(ID));
  });

  it("admin vê o erro ao carregar com Tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/informes", () => new HttpResponse(null, { status: 503 })),
    );
    montar(true);
    expect(
      await screen.findByText("Não foi possível carregar os informes"),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
