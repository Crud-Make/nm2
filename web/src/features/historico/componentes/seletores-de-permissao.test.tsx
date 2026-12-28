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
const ESPACO = "00000000-0000-4000-8000-0000000000e1";
const CLIENTE = "00000000-0000-4000-8000-0000000000c1";
const registro: PermissaoDoRegistro = {
  idExterno: "exemplo1",
  espaco: { estado: "nao_identificada" },
  area: { estado: "nao_identificada" },
  cliente: { estado: "nao_identificada" },
  direcao: { estado: "liberada_admin" },
  visivelAEquipe: false,
};
const espaco = { id: ESPACO, nome: "Exemplo Jurídico", cor: "#001b7f", privado: false };
const arvore = { espacos: [{ ...espaco, padrao: false, membros: [], pastas: [], listas: [] }] };
const carteira = (busca: string | null) => ({
  itens:
    busca === "exemplo"
      ? [
          {
            id: CLIENTE,
            nome: "Cliente Exemplo",
            area: "civel",
            status: "em_andamento",
            processos: 0,
          },
        ]
      : [],
  total: busca === "exemplo" ? 1 : 0,
  pagina: 1,
  porPagina: 50,
});

function abrir(corpos: unknown[], buscas: (string | null)[] = []) {
  servidor.use(
    http.get("*/v1/historico/fotografias/:id/permissoes", () =>
      HttpResponse.json({ itens: [registro], versaoPermissoes: 3 }),
    ),
    http.get("*/v1/clicknm/arvore", () => HttpResponse.json(arvore)),
    http.get("*/v1/clientes", ({ request }) => {
      const url = new URL(request.url);
      buscas.push(url.searchParams.get("busca"));
      expect(url.searchParams.get("porPagina")).toBe("50");
      return HttpResponse.json(carteira(url.searchParams.get("busca")));
    }),
    http.put("*/v1/historico/fotografias/:id/permissoes", async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json({ atualizados: 1, versaoPermissoes: 4 });
    }),
  );
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PermissoesDosRegistros id={ID} />
    </QueryClientProvider>,
  );
}

describe("seletores do painel de permissões", () => {
  it("o seletor de espaço mostra o nome e envia o id", async () => {
    const corpos: unknown[] = [];
    abrir(corpos);
    fireEvent.click(await screen.findByLabelText("Selecionar exemplo1"));
    fireEvent.change(screen.getByLabelText("Estado: Espaço"), {
      target: { value: "identificada" },
    });
    const seletor = await screen.findByLabelText("Espaço do NM");
    expect(screen.getByRole("option", { name: "Exemplo Jurídico" })).toBeTruthy();
    fireEvent.change(seletor, { target: { value: ESPACO } });
    fireEvent.click(screen.getByRole("button", { name: "Gravar permissões" }));
    expect(await screen.findByText("1 registro(s) atualizados.")).toBeTruthy();
    expect(corpos).toEqual([
      {
        idsExternos: ["exemplo1"],
        versaoPermissoes: 3,
        espaco: { estado: "identificada", espacoId: ESPACO },
      },
    ]);
  });

  it("a busca de cliente consulta a carteira e envia o id escolhido", async () => {
    const corpos: unknown[] = [];
    const buscas: (string | null)[] = [];
    abrir(corpos, buscas);
    fireEvent.click(await screen.findByLabelText("Selecionar exemplo1"));
    fireEvent.change(screen.getByLabelText("Estado: Cliente"), {
      target: { value: "identificada" },
    });
    expect(await screen.findByText("Nenhum cliente com esse nome ou documento.")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Buscar cliente"), { target: { value: "exemplo" } });
    fireEvent.click(await screen.findByRole("button", { name: "Cliente Exemplo" }));
    expect(screen.getByText("Cliente Exemplo")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Gravar permissões" }));
    expect(await screen.findByText("1 registro(s) atualizados.")).toBeTruthy();
    expect(buscas).toEqual([null, "exemplo"]);
    expect(corpos).toEqual([
      {
        idsExternos: ["exemplo1"],
        versaoPermissoes: 3,
        cliente: { estado: "identificada", clienteId: CLIENTE },
      },
    ]);
  });
});
