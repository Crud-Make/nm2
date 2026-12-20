import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { BomDia } from "../api/bom-dia";
import { BomDiaDoCaco, linkDoRegistro } from "./bom-dia";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const base: BomDia = {
  saudacao: "Bom dia, Carlos",
  texto: "Identifiquei duas situações que precisam da sua atenção hoje.",
  situacoes: [
    { tipo: "valor_em_atraso", quantidade: 4, valorCentavos: 123456 },
    { tipo: "conversao_comercial", quantidade: 2, variacao: -20 },
  ],
  prioridades: [
    { ordem: 1, texto: "Cobrar as 4 parcelas atrasadas", situacao: "valor_em_atraso" },
    { ordem: 2, texto: "Definir advogado nos 3 contratos" },
  ],
  aprovadas: false,
  geradoEm: "2026-12-20T10:00:00Z",
  fontesSemDados: [],
};

function montar() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={qc}>
      <BomDiaDoCaco />
    </QueryClientProvider>,
  );
}

describe("Bom dia do Caco", () => {
  it("mostra situações com R$ e seta e abre os registros", async () => {
    servidor.use(
      http.get("*/v1/painel/bom-dia", () => HttpResponse.json(base)),
      http.get("*/v1/painel/bom-dia/situacoes/:tipo", () =>
        HttpResponse.json({ itens: [{ id: "0199a1f0-0000-7000-8000-000000000001", nome: "Parcela de Ana", motivo: "vencida há 3 dias", link: "/financeiro" }] }),
      ),
    );
    montar();
    expect(await screen.findByText("Bom dia, Carlos")).toBeTruthy();
    expect(screen.getByText(/R\$\s?1\.234,56/)).toBeTruthy();
    expect(screen.getByText(/↓ 20 p.p./)).toBeTruthy();
    fireEvent.click(screen.getByText(/R\$\s?1\.234,56/));
    const link = await screen.findByRole("link", { name: "Parcela de Ana" });
    expect(link.getAttribute("href")).toBe(
      "/financeiro?parcela=0199a1f0-0000-7000-8000-000000000001&busca=Parcela+de+Ana",
    );
  });

  it("sem situação diz nada pendente e fonte sem dados à parte", async () => {
    servidor.use(
      http.get("*/v1/painel/bom-dia", () =>
        HttpResponse.json({ ...base, situacoes: [], prioridades: [], texto: "", fontesSemDados: ["oportunidades_sem_acompanhamento"] }),
      ),
    );
    montar();
    expect(await screen.findByText("Nada pendente hoje.")).toBeTruthy();
    expect(screen.getByText("Fonte ainda sem dados: oportunidades sem acompanhamento há 48 h.")).toBeTruthy();
  });

  it("ajusta e aprova as prioridades", async () => {
    let corpo: unknown = null;
    servidor.use(
      http.get("*/v1/painel/bom-dia", () => HttpResponse.json(base)),
      http.put("*/v1/painel/bom-dia/prioridades", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ ...base, aprovadas: true });
      }),
    );
    montar();
    fireEvent.click(await screen.findByText("Ajustar"));
    fireEvent.click(screen.getAllByLabelText("Descer")[0] as HTMLElement);
    fireEvent.click(screen.getAllByText("Remover")[1] as HTMLElement);
    fireEvent.click(screen.getByText("Aprovar"));
    await waitFor(() =>
      expect(corpo).toEqual({ prioridades: [{ ordem: 1, texto: "Definir advogado nos 3 contratos" }] }),
    );
  });

  it("erro mostra tentar de novo", async () => {
    servidor.use(http.get("*/v1/painel/bom-dia", () => HttpResponse.json({}, { status: 500 })));
    montar();
    expect(await screen.findByText("O bom dia está indisponível agora.")).toBeTruthy();
  });
});

describe("linkDoRegistro", () => {
  const r = { id: "abc", nome: "Ana", link: "/x" };
  it("monta o link pelo tipo e id", () => {
    expect(linkDoRegistro("oportunidades_sem_acompanhamento", r)).toBe("/funil-vendas?contato=abc");
    expect(linkDoRegistro("contratos_sem_responsavel", r)).toBe("/funil-vendas?contato=abc");
    expect(linkDoRegistro("valor_em_atraso", r)).toBe("/financeiro?parcela=abc&busca=Ana");
    expect(linkDoRegistro("processos_revisao", r)).toBe("/processos?aberto=abc");
  });
});
