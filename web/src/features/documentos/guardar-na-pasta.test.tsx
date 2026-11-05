import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { GuardarNaPasta } from "./componentes/guardar-na-pasta";

const PASTA = "11111111-1111-4111-8111-111111111111";
const ITEM = "22222222-2222-4222-8222-222222222222";
const ANEXO = "33333333-3333-4333-8333-333333333333";
const pasta = {
  id: PASTA,
  nome: "Maria Souza",
  cpfCnpj: "12345678900",
  area: "civel",
  status: "falta_documento",
  processos: 0,
  barema: { recebidos: 0, total: 1, percentual: 0 },
};
const barema = {
  recebidos: 0,
  total: 1,
  percentual: 0,
  itens: [
    {
      id: ITEM,
      modelo: "Base",
      rotulo: "RG",
      ordem: 1,
      status: "pendente",
      atualizadoEm: "2026-11-04T00:00:00Z",
    },
  ],
};

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(aoAbrirPasta = vi.fn()) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <GuardarNaPasta
        arquivo={new Blob(["%PDF"], { type: "application/pdf" })}
        nomeSugerido="Escaneado.pdf"
        origem="scanner"
        aoAbrirPasta={aoAbrirPasta}
      />
    </QueryClientProvider>,
  );
  return aoAbrirPasta;
}

const handlersBase = () => [
  http.get("*/v1/clientes", () => HttpResponse.json({ itens: [pasta], total: 1 })),
  http.get("*/v1/clientes/:id/barema", () => HttpResponse.json(barema)),
];

describe("Guardar na pasta", () => {
  it("guarda o anexo e marca o item do barema em duas chamadas", async () => {
    const marcado = vi.fn();
    servidor.use(
      ...handlersBase(),
      http.post("*/v1/clientes/:id/anexos", () =>
        HttpResponse.json({ id: ANEXO }, { status: 201 }),
      ),
      http.patch("*/v1/itens-barema/:id", async ({ request, params }) => {
        marcado(params.id, await request.json());
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const aoAbrir = montar();
    fireEvent.click(await screen.findByText("Maria Souza"));
    fireEvent.click(await screen.findByRole("button", { name: "RG" }));
    fireEvent.click(screen.getByRole("button", { name: "Guardar na pasta de Maria" }));
    expect(await screen.findByText(/foi marcado no barema/)).toBeTruthy();
    expect(marcado).toHaveBeenCalledWith(ITEM, { status: "recebido" });
    fireEvent.click(screen.getByRole("button", { name: "Abrir a pasta" }));
    expect(aoAbrir).toHaveBeenCalledWith(PASTA);
  });

  it("anexo guardado e item que falhou: avisa para marcar na pasta", async () => {
    servidor.use(
      ...handlersBase(),
      http.post("*/v1/clientes/:id/anexos", () =>
        HttpResponse.json({ id: ANEXO }, { status: 201 }),
      ),
      http.patch("*/v1/itens-barema/:id", () => new HttpResponse(null, { status: 503 })),
    );
    montar();
    fireEvent.click(await screen.findByText("Maria Souza"));
    fireEvent.click(await screen.findByRole("button", { name: "RG" }));
    fireEvent.click(screen.getByRole("button", { name: "Guardar na pasta de Maria" }));
    expect(await screen.findByText("O item “RG” não foi marcado. Marque na pasta.")).toBeTruthy();
  });

  it("erro ao guardar mostra a mensagem e deixa tentar de novo", async () => {
    servidor.use(
      ...handlersBase(),
      http.post("*/v1/clientes/:id/anexos", () => new HttpResponse(null, { status: 413 })),
    );
    montar();
    fireEvent.click(await screen.findByText("Maria Souza"));
    fireEvent.click(screen.getByRole("button", { name: "Guardar na pasta de Maria" }));
    expect((await screen.findByRole("alert")).textContent).toBe("O arquivo passou de 100 MB.");
  });

  it("sem pasta no escritório, mostra o vazio e o botão fica travado", async () => {
    servidor.use(http.get("*/v1/clientes", () => HttpResponse.json({ itens: [], total: 0 })));
    montar();
    expect(await screen.findByText(/Nenhuma pasta de cliente ainda/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Escolha a pasta do cliente" })).toHaveProperty(
      "disabled",
      true,
    );
  });
});
