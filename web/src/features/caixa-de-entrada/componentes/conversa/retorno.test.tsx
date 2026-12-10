import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { components } from "@/api/esquema";

import { handlersDeRetorno } from "../../mocks/retorno";
import { RetornoDaConversa } from "./retorno-da-conversa";

type Retorno = components["schemas"]["Retorno"];

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

const RETORNO: Retorno = {
  id: "r-1",
  conversaId: "c-maria",
  motivo: "Ver se o cliente recebeu o termo de rescisão",
  prometido: "Te chamo dia 30 para saber se chegou.",
  // 12:00 UTC = 09:00 em São Paulo
  paraQuando: "2026-10-30T12:00:00Z",
  agendadoPor: "agente",
  criadoEm: "2026-10-29T15:00:00Z",
};

function montar(conversaId: string) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <RetornoDaConversa conversaId={conversaId} />
    </QueryClientProvider>,
  );
}

function servirRetorno(
  retorno: Retorno,
  cancelar: (corpo: unknown) => Promise<Response>,
) {
  servidor.use(
    http.get("*/v1/conversas/:id/retorno", () => HttpResponse.json(retorno)),
    http.post("*/v1/conversas/:id/retorno/cancelar", async ({ request }) =>
      cancelar(await request.json()),
    ),
  );
}

async function pedirCancelamento(motivo: string) {
  fireEvent.click(
    await screen.findByRole("button", { name: "Cancelar retorno" }),
  );
  fireEvent.change(screen.getByLabelText("Por que cancelar"), {
    target: { value: motivo },
  });
  fireEvent.click(
    screen.getByRole("button", { name: "Confirmar cancelamento" }),
  );
}

describe("RetornoDaConversa", () => {
  it("mostra data no fuso do escritório, motivo e quem agendou", async () => {
    servirRetorno(RETORNO, async () => HttpResponse.json(RETORNO));
    montar("c-maria");
    expect(
      await screen.findByText("Retorno agendado para 30/10/2026 às 09:00"),
    ).toBeTruthy();
    expect(
      screen.getByRole("region", { name: "Retorno agendado" }).textContent,
    ).toContain("— Ver se o cliente recebeu o termo de rescisão");
    expect(screen.getByText("agendado pelo agente")).toBeTruthy();
  });

  it("mostra o nome de quem da equipe agendou", async () => {
    servirRetorno({ ...RETORNO, agendadoPor: "Ana" }, async () =>
      HttpResponse.json(RETORNO),
    );
    montar("c-maria");
    expect(await screen.findByText("agendado por Ana")).toBeTruthy();
  });

  it("sem retorno: nada aparece", async () => {
    servidor.use(...handlersDeRetorno({}));
    montar("c-maria");
    await screen.findByText("Lendo o retorno agendado");
    await delay(20);
    expect(screen.queryByText("Lendo o retorno agendado")).toBeNull();
    expect(screen.queryByRole("region")).toBeNull();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("carregando e erro com tentar de novo", async () => {
    let falhar = true;
    servidor.use(
      http.get("*/v1/conversas/:id/retorno", async () => {
        await delay(10);
        return falhar
          ? new HttpResponse(null, { status: 503 })
          : HttpResponse.json(RETORNO);
      }),
    );
    montar("c-maria");
    expect(screen.getByRole("status").textContent).toBe(
      "Lendo o retorno agendado",
    );
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível ler o retorno agendado.",
    );
    falhar = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(
      await screen.findByText("Retorno agendado para 30/10/2026 às 09:00"),
    ).toBeTruthy();
  });
});

describe("Cancelar o retorno", () => {
  it("cancela com o motivo e a faixa some", async () => {
    let corpoEnviado: unknown;
    servirRetorno(RETORNO, async (corpo) => {
      corpoEnviado = corpo;
      await delay(20);
      return HttpResponse.json({
        ...RETORNO,
        canceladoEm: "2026-10-29T16:00:00Z",
      });
    });
    montar("c-maria");
    await pedirCancelamento("  Cliente já mandou o termo  ");
    const botao = await screen.findByRole("button", { name: "Cancelando…" });
    expect(botao.hasAttribute("disabled")).toBe(true);
    await delay(40);
    expect(corpoEnviado).toEqual({ motivo: "Cliente já mandou o termo" });
    expect(
      screen.queryByRole("region", { name: "Retorno agendado" }),
    ).toBeNull();
  });

  it("sem motivo não confirma; desistir mantém o retorno", async () => {
    servirRetorno(RETORNO, async () => HttpResponse.json(RETORNO));
    montar("c-maria");
    fireEvent.click(
      await screen.findByRole("button", { name: "Cancelar retorno" }),
    );
    const confirmar = screen.getByRole("button", {
      name: "Confirmar cancelamento",
    });
    expect(confirmar.hasAttribute("disabled")).toBe(true);
    fireEvent.click(screen.getByRole("button", { name: "Manter retorno" }));
    expect(screen.queryByLabelText("Por que cancelar")).toBeNull();
    expect(
      screen.getByRole("button", { name: "Cancelar retorno" }),
    ).toBeTruthy();
  });

  it("falha ao cancelar: erro perto do campo e o retorno continua", async () => {
    servirRetorno(RETORNO, async () => new HttpResponse(null, { status: 503 }));
    montar("c-maria");
    await pedirCancelamento("Não precisa mais");
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Não foi possível cancelar o retorno. Tente de novo.",
    );
    expect(
      screen.getByText("Retorno agendado para 30/10/2026 às 09:00"),
    ).toBeTruthy();
  });

  it("retorno que já saiu (404): relê e a faixa some", async () => {
    let lido = 0;
    servidor.use(
      http.get("*/v1/conversas/:id/retorno", () => {
        lido += 1;
        return lido === 1
          ? HttpResponse.json(RETORNO)
          : new HttpResponse(null, { status: 204 });
      }),
      http.post("*/v1/conversas/:id/retorno/cancelar", () =>
        HttpResponse.json(
          { status: 404, title: "sem retorno" },
          { status: 404 },
        ),
      ),
    );
    montar("c-maria");
    await pedirCancelamento("Não precisa mais");
    await delay(30);
    expect(lido).toBe(2);
    expect(
      screen.queryByRole("region", { name: "Retorno agendado" }),
    ).toBeNull();
  });
});
