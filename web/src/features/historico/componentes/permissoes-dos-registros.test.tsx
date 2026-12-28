import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PermissaoDoRegistro } from "../api/tipos";
import { PermissoesDosRegistros } from "./permissoes-dos-registros";

const servidor = setupServer(
  http.get("*/v1/historico/fotografias/:id/permissoes/eventos", () =>
    HttpResponse.json({ itens: [] }),
  ),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-4000-8000-000000000001";
const registro: PermissaoDoRegistro = {
  idExterno: "exemplo1",
  espaco: { estado: "nao_identificada" },
  area: { estado: "nao_identificada" },
  cliente: { estado: "nao_identificada" },
  direcao: { estado: "liberada_admin" },
  visivelAEquipe: false,
};

function abrir() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PermissoesDosRegistros id={ID} />
    </QueryClientProvider>,
  );
}

describe("PermissoesDosRegistros", () => {
  it("envia a versão lida e mostra o aviso quando outra pessoa mudou (409)", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.get("*/v1/historico/fotografias/:id/permissoes", () =>
        HttpResponse.json({ itens: [registro], versaoPermissoes: 7 }),
      ),
      http.put("*/v1/historico/fotografias/:id/permissoes", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ title: "versão" }, { status: 409 });
      }),
    );
    abrir();
    expect(await screen.findByText("Não, só admin")).toBeTruthy();
    fireEvent.click(screen.getByLabelText("Selecionar exemplo1"));
    fireEvent.change(screen.getByLabelText("Estado: Área"), {
      target: { value: "liberada_admin" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gravar permissões" }));
    expect(await screen.findByText(/Outra pessoa mudou as permissões/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Recarregar permissões" })).toBeTruthy();
    expect(corpos).toEqual([
      { idsExternos: ["exemplo1"], versaoPermissoes: 7, area: { estado: "liberada_admin" } },
    ]);
  });

  it("identificada sem espaço escolhido não envia", async () => {
    servidor.use(
      http.get("*/v1/historico/fotografias/:id/permissoes", () =>
        HttpResponse.json({ itens: [registro], versaoPermissoes: 1 }),
      ),
      http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [] })),
    );
    abrir();
    fireEvent.click(await screen.findByLabelText("Selecionar exemplo1"));
    fireEvent.change(screen.getByLabelText("Estado: Espaço"), {
      target: { value: "identificada" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gravar permissões" }));
    expect(screen.getByRole("alert").textContent).toContain("Espaço: escolha na lista.");
  });
});
