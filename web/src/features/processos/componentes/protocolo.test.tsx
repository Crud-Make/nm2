import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { ProtocoloLido } from "../api/protocolo";
import { RevisarProtocolo } from "./revisar-protocolo";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const lido: ProtocoloLido = {
  numeroCnj: "0001234-56.2024.8.05.0001",
  area: "Trabalhista",
  parteContraria: "Empresa X",
  dataProtocolo: "2026-11-03",
  tipoMovimentacao: "Petição inicial",
  resumo: "Inicial protocolada",
  providencias: ["Acompanhar despacho"],
  confianca: "alta",
  observacoes: null,
};

function montar(aoGravar: (id: string, jaExistia: boolean) => void) {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <RevisarProtocolo lido={lido} aoGravar={aoGravar} aoOutro={() => {}} aoCancelar={() => {}} />
    </QueryClientProvider>,
  );
}

describe("protocolo inteligente (spec 055-B)", () => {
  it("preenche com o que a IA leu e só grava ao confirmar", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      http.post("*/v1/processos", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ id: "p1" }, { status: 200 });
      }),
      http.post("*/v1/processos/p1/movimentacoes", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ id: "m1" }, { status: 201 });
      }),
    );
    const gravados: [string, boolean][] = [];
    montar((id, existia) => gravados.push([id, existia]));
    expect(screen.getByLabelText("Número do processo")).toHaveProperty(
      "value",
      "0001234-56.2024.8.05.0001",
    );
    expect(screen.getByText("Leitura confiável")).toBeTruthy();
    expect(corpos).toHaveLength(0);
    fireEvent.click(screen.getByRole("button", { name: "Confirmar e gravar" }));
    await waitFor(() => expect(gravados).toEqual([["p1", true]]));
    expect(corpos[0]).toMatchObject({ numeroCnj: "00012345620248050001", area: "Trabalhista" });
    expect(corpos[1]).toMatchObject({ dataMovimento: "2026-11-03" });
    expect((corpos[1] as { texto: string }).texto).toContain("- Acompanhar despacho");
  });
});
