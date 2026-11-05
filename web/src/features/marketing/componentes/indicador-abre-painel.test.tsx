import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { TelaDeMarketing } from "./tela-de-marketing";

const ANA = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c01";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function Painel(p: { contatoId: string; aoFechar: () => void }) {
  return (
    <div role="dialog" aria-label="painel">
      {p.contatoId}
      <button type="button" onClick={p.aoFechar}>
        Fechar
      </button>
    </div>
  );
}

function montar() {
  servidor.use(
    http.get("*/v1/conteudos-marketing", () => HttpResponse.json({ itens: [], total: 0 })),
    http.get("*/v1/marketing/indicadores", () =>
      HttpResponse.json({
        itens: [
          {
            nome: "Ana Souza",
            indicadorContatoId: ANA,
            tipoIndicador: "cliente",
            indicacoes: 2,
            fecharam: 1,
            ultima: "2026-10-20T12:00:00Z",
          },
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
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeMarketing euId="0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c09" admin={false} painel={Painel} />
    </QueryClientProvider>,
  );
  fireEvent.click(screen.getByRole("tab", { name: "Indicações" }));
}

describe("037-C: indicador abre o painel do contato", () => {
  it("indicador com contato abre e fecha o painel", async () => {
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Ana Souza" }));
    expect(screen.getByRole("dialog", { name: "painel" }).textContent).toContain(ANA);
    fireEvent.click(screen.getByRole("button", { name: "Fechar" }));
    expect(screen.queryByRole("dialog", { name: "painel" })).toBeNull();
  });

  it("indicador só com nome livre não abre nada", async () => {
    montar();
    expect(await screen.findByText("Sindicato Rural")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Sindicato Rural" })).toBeNull();
  });
});

describe("037-C: De onde vêm abre o painel do indicador", () => {
  it("detalhe com contatoId abre; nome livre e fonte não", async () => {
    servidor.use(
      http.get("*/v1/conteudos-marketing", () => HttpResponse.json({ itens: [], total: 0 })),
      http.get("*/v1/marketing/origem", () =>
        HttpResponse.json({
          dias: 90,
          total: 3,
          chegouDireto: 0,
          grupos: [
            {
              grupo: "indicacao",
              contatos: 2,
              fecharam: 1,
              paradosLeadNovo: 0,
              detalhes: [
                { nome: "Ana Souza", contatos: 1, contatoId: ANA },
                { nome: "Dona Cida", contatos: 1 },
              ],
            },
            {
              grupo: "link",
              contatos: 1,
              fecharam: 0,
              paradosLeadNovo: 0,
              detalhes: [{ nome: "Site do escritório", contatos: 1 }],
            },
          ],
        }),
      ),
    );
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <TelaDeMarketing
          euId="0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c09"
          admin={false}
          painel={Painel}
        />
      </QueryClientProvider>,
    );
    fireEvent.click(screen.getByRole("tab", { name: "De onde vêm" }));
    fireEvent.click(await screen.findByRole("button", { name: "Ana Souza" }));
    expect(screen.getByRole("dialog", { name: "painel" }).textContent).toContain(ANA);
    expect(screen.queryByRole("button", { name: "Dona Cida" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Site do escritório" })).toBeNull();
  });
});
