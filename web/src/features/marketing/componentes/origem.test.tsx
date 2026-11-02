import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { TelaDeMarketing } from "./tela-de-marketing";

const ANA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(aba: "De onde vêm" | "Indicações") {
  servidor.use(
    http.get("*/v1/conteudos-marketing", () => HttpResponse.json({ itens: [], total: 0 })),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeMarketing euId="0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c09" admin={false} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("tab", { name: aba }));
}

const origem = {
  dias: 90,
  total: 5,
  chegouDireto: 2,
  grupos: [
    { grupo: "direto", contatos: 2, fecharam: 0, paradosLeadNovo: 2, detalhes: [] },
    {
      grupo: "indicacao",
      contatos: 3,
      fecharam: 1,
      paradosLeadNovo: 0,
      detalhes: [{ nome: "Dr. Paulo", contatos: 3 }],
    },
  ],
};

describe("aba De onde vêm", () => {
  it("mostra o esqueleto enquanto carrega", () => {
    servidor.use(http.get("*/v1/marketing/origem", () => new Promise(() => {})));
    montar("De onde vêm");
    expect(screen.getByRole("status", { name: "Carregando origem dos contatos" })).toBeTruthy();
  });

  it("mostra grupos e o ponto cego; o período pede outros dias", async () => {
    const pedidos: string[] = [];
    servidor.use(
      http.get("*/v1/marketing/origem", ({ request }) => {
        pedidos.push(new URL(request.url).searchParams.get("dias") ?? "");
        return HttpResponse.json(origem);
      }),
    );
    montar("De onde vêm");
    expect(await screen.findByText(/2 de 5 pessoas chegaram sem que se saiba/)).toBeTruthy();
    expect(screen.getByText("Dr. Paulo")).toBeTruthy();
    expect(screen.getByText("mandou mensagem no número")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Último ano" }));
    await waitFor(() => expect(pedidos).toEqual(["90", "365"]));
  });

  it("vazio e erro", async () => {
    servidor.use(
      http.get("*/v1/marketing/origem", () =>
        HttpResponse.json({ dias: 90, total: 0, chegouDireto: 0, grupos: [] }),
      ),
    );
    montar("De onde vêm");
    expect(await screen.findByText("Nenhum contato novo neste período.")).toBeTruthy();
    servidor.use(http.get("*/v1/marketing/origem", () => new HttpResponse(null, { status: 500 })));
    fireEvent.click(screen.getByRole("button", { name: "Últimos 30 dias" }));
    expect(await screen.findByText("Não foi possível ler de onde vêm os contatos.")).toBeTruthy();
  });
});

describe("aba Indicações", () => {
  it("ranking vazio", async () => {
    servidor.use(http.get("*/v1/marketing/indicadores", () => HttpResponse.json({ itens: [] })));
    montar("Indicações");
    expect(await screen.findByText("Nenhuma indicação registrada ainda.")).toBeTruthy();
  });

  it("registra indicação com nome livre e mostra o 409", async () => {
    let enviado: unknown;
    servidor.use(
      http.get("*/v1/marketing/indicadores", () =>
        HttpResponse.json({
          itens: [
            {
              nome: "Sindicato Rural",
              tipoIndicador: "sindicato",
              indicacoes: 4,
              fecharam: 2,
              ultima: "2026-10-20T12:00:00Z",
            },
          ],
        }),
      ),
      http.get("*/v1/contatos", () =>
        HttpResponse.json({ itens: [{ id: ANA, nome: "Ana Souza", canal: "whatsapp" }] }),
      ),
      http.post("*/v1/indicacoes", async ({ request }) => {
        enviado = await request.json();
        return HttpResponse.json(
          { title: "Este contato já tem indicação registrada", status: 409 },
          { status: 409 },
        );
      }),
    );
    montar("Indicações");
    expect(await screen.findByText("Sindicato Rural")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Registrar indicação" }));
    fireEvent.change(screen.getByLabelText("Quem foi indicado"), { target: { value: "An" } });
    fireEvent.click(await screen.findByRole("button", { name: "Ana Souza" }));
    const registrar = screen.getByRole("button", { name: "Registrar" });
    expect(registrar.hasAttribute("disabled")).toBe(true);
    fireEvent.change(screen.getByLabelText("Ou o nome de quem indicou"), {
      target: { value: "Dr. Paulo" },
    });
    fireEvent.click(registrar);
    expect(await screen.findByRole("alert")).toHaveProperty(
      "textContent",
      "Este contato já tem indicação registrada",
    );
    expect(enviado).toEqual({
      indicadoContatoId: ANA,
      indicadorNome: "Dr. Paulo",
      tipoIndicador: "cliente",
    });
  });
});
