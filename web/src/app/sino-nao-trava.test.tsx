import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { CentralDeAvisos, Sino, type Aviso } from "@/features/avisos";
import { MarcacoesParaVoce } from "@/features/chat";

import { decisaoDaProposta } from "./juntar-propostas";

const avisos: Aviso[] = [
  {
    id: "7d1c2b9e-0a51-4c3f-9a7e-1f0d2c3b4a51",
    tipo: "conhecimento_sem_chave",
    gravidade: "critico",
    titulo: "Base de conhecimento sem chave",
    status: "aberto",
    criadoEm: new Date().toISOString(),
    destino: { rotulo: "O suporte da plataforma já foi avisado", semPermissao: false },
  },
  {
    id: "2f6a8e41-5b3d-4c7a-8e9f-0a1b2c3d4e5f",
    tipo: "aviso_caco",
    gravidade: "informacao",
    titulo: "Avisos do Caco",
    status: "aberto",
    criadoEm: new Date().toISOString(),
    destino: { rota: "/chat", rotulo: "Abrir o chat", semPermissao: false },
  },
];

const servidor = setupServer(
  http.get("*/v1/avisos/contagem", () => HttpResponse.json({ abertos: avisos.length })),
  http.get("*/v1/eu", () =>
    HttpResponse.json({
      id: "u1",
      nome: "Ana",
      email: "ana@x.com",
      papel: "admin",
      escritorio: "e",
    }),
  ),
  http.get("*/v1/avisos", () => HttpResponse.json({ itens: avisos })),
  http.get("*/v1/chat/mencoes", () => HttpResponse.json({ itens: [], total: 0 })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const montar = (ui: React.ReactNode) =>
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      {ui}
    </QueryClientProvider>,
  );

describe("sino e Central de avisos não travam", () => {
  it("abre o painel do sino com as marcações", async () => {
    montar(
      <Sino
        aoAbrir={() => undefined}
        topo={() => <MarcacoesParaVoce aoAbrir={() => undefined} />}
      />,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Avisos: 2 abertos" }));
    const texto = await screen.findByText("Ninguém te marcou desde a última leitura.");
    const painel = screen.getByRole("dialog", { name: "Avisos" });
    // fora do cabeçalho, direto no body, fixo sob o botão
    expect(painel.parentElement).toBe(document.body);
    expect(painel.className).toContain("fixed");
    fireEvent.mouseDown(texto);
    expect(screen.getByRole("dialog", { name: "Avisos" })).toBeTruthy();
    fireEvent.mouseDown(document.body);
    expect(screen.queryByRole("dialog", { name: "Avisos" })).toBeNull();
  });

  it("lista conhecimento_sem_chave e aviso_caco", async () => {
    montar(<CentralDeAvisos aoAbrir={() => undefined} decisaoDaProposta={decisaoDaProposta} />);
    expect(
      await screen.findByText("Base de conhecimento sem chave", { selector: "p" }),
    ).toBeTruthy();
    expect(screen.getByText("Avisos do Caco", { selector: "p" })).toBeTruthy();
  });
});
