import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PesquisaProfunda } from "../api/pesquisas";
import { BuscarNatJus } from "./fontes-publicas";
import { PesquisaProfundaDoPedido } from "./pesquisa-profunda";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c10";
const NOTA = "https://www.cnj.jus.br/exemplo/nota-1";

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

const pesquisa: PesquisaProfunda = {
  id: "0192b6a0-7c1e-7e4f-9a55-3b9d1f2e8c50",
  pergunta: "Prazo da ação de cobrança (exemplo)",
  sigilosa: false,
  estado: "concluida",
  plano: ["Qual o prazo?"],
  passosFeitos: 1,
  relatorio: `O prazo é de um ano [2].\n\n## Fontes\n[1] CC, Art. 206\n[2] Notícia (exemplo) — ${NOTA}`,
  fontes: [
    { numero: 1, tipo: "legislacao", titulo: "CC, Art. 206", trecho: "Prescreve" },
    { numero: 2, tipo: "web", titulo: "Notícia (exemplo)", url: NOTA },
  ],
  webIndisponivel: false,
  custoCentavos: 1,
  criadaEm: "2026-12-26T13:00:00Z",
};

// spec 101: a pesquisa na web devolve só título e endereço, e cada fonte tem que abrir por link
describe("fontes da pesquisa na web sem trecho", () => {
  it("a pesquisa profunda dá o link de cada página, com o número citado no relatório", async () => {
    servidor.use(
      http.get("*/v1/pesquisas-profundas", () => HttpResponse.json({ itens: [pesquisa] })),
    );
    montar(<PesquisaProfundaDoPedido sigilosa={false} anexada="" aoAnexar={() => {}} />);
    fireEvent.click(await screen.findByRole("button", { name: pesquisa.pergunta }));
    const links = screen.getAllByRole("link");
    expect(links.map((l) => [l.textContent, l.getAttribute("href")])).toEqual([
      ["[2] Notícia (exemplo)", NOTA],
    ]);
    expect(links[0]?.closest("li")?.textContent).toBe("[2] Notícia (exemplo)");
  });

  it("o NatJus mostra só o link da nota e não guarda linha vazia no texto da fonte", async () => {
    let texto = "";
    servidor.use(
      http.get("*/v1/natjus/busca", () =>
        HttpResponse.json({
          resumo: "Nota favorável (exemplo).",
          resultados: [{ titulo: "Nota 1 (exemplo)", url: NOTA, trecho: "" }],
        }),
      ),
      http.post("*/v1/contatos/:id/documentos-minuta/texto", async ({ request }) => {
        const corpo = await request.json();
        texto = typeof corpo === "object" && corpo !== null ? String(corpo["texto"]) : "";
        return HttpResponse.json({}, { status: 201 });
      }),
    );
    montar(<BuscarNatJus contatoId={CONTATO} aoTerminar={() => {}} />);
    fireEvent.change(screen.getByLabelText(/Medicamento/), { target: { value: "exemplo" } });
    fireEvent.click(screen.getByRole("button", { name: "Buscar notas técnicas" }));
    const link = await screen.findByRole("link", { name: "Nota 1 (exemplo)" });
    expect(link.getAttribute("href")).toBe(NOTA);
    expect(link.parentElement?.children).toHaveLength(1);
    fireEvent.click(screen.getByRole("button", { name: "Usar como fonte" }));
    await waitFor(() =>
      expect(texto).toBe(
        `Nota 1 (exemplo)\n\nResumo da busca no e-NatJus:\nNota favorável (exemplo).\n\nFonte: ${NOTA}`,
      ),
    );
  });
});
