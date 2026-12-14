import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Mensagem, Processo } from "../api/abas-ligadas";
import type { Pasta } from "../api/pasta";
import { AbaProcessos } from "./aba-processos";
import { AbaWhatsApp } from "./aba-whatsapp";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "00000000-0000-4000-8000-000000000201";
const OUTRO = "00000000-0000-4000-8000-000000000202";
const CONVERSA = "00000000-0000-4000-8000-000000000301";
const QUANDO = "2026-10-01T12:00:00Z";

const pasta = (contatos: Pasta["contatos"]): Pasta => ({
  id: "00000000-0000-4000-8000-000000000101",
  nome: "Cliente Exemplo",
  area: "previdenciario",
  status: "em_andamento",
  urgencia: "normal",
  contatos,
  criadoEm: QUANDO,
  atualizadoEm: QUANDO,
});
const maria = { id: CONTATO, nome: "Maria Souza", canal: "whatsapp" };

const processo = (extra: Partial<Processo>): Processo => ({
  id: "00000000-0000-4000-8000-000000000401",
  numeroCnj: "00012345620248260001",
  situacao: "ativo",
  segredoJustica: false,
  ligadoPor: "equipe",
  ...extra,
});

function montar(handlers: HttpHandler[], tela: ReactNode) {
  servidor.use(...handlers);
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>{tela}</QueryClientProvider>,
  );
}

describe("aba Processos (cenário 36)", () => {
  it("lista os processos do contato ligado, prazo mais próximo primeiro", async () => {
    let filtro: string | null = null;
    montar(
      [
        http.get("*/v1/processos", ({ request }) => {
          filtro = new URL(request.url).searchParams.get("cliente");
          return HttpResponse.json({
            itens: [
              processo({
                id: "00000000-0000-4000-8000-000000000402",
                numeroCnj: "222",
                proximoPrazo: "2026-12-01",
              }),
              processo({ numeroCnj: "111", proximoPrazo: "2026-11-10" }),
            ],
          });
        }),
      ],
      <AbaProcessos pasta={pasta([maria])} aoAbrir={() => undefined} />,
    );
    const linhas = await screen.findAllByRole("listitem");
    expect(linhas[0]?.textContent).toContain("111");
    expect(linhas[1]?.textContent).toContain("222");
    expect(filtro).toBe("00000000-0000-4000-8000-000000000101");
  });

  it("vazio", async () => {
    montar(
      [http.get("*/v1/processos", () => HttpResponse.json({ itens: [] }))],
      <AbaProcessos pasta={pasta([maria])} aoAbrir={() => undefined} />,
    );
    expect(
      await screen.findByText("Nenhum processo deste cliente"),
    ).toBeTruthy();
  });

  it("mostra erro com tentar de novo", async () => {
    montar(
      [
        http.get(
          "*/v1/processos",
          () => new HttpResponse(null, { status: 500 }),
        ),
      ],
      <AbaProcessos pasta={pasta([maria])} aoAbrir={() => undefined} />,
    );
    expect(await screen.findByRole("button", { name: /tentar/i })).toBeTruthy();
  });

  it("sem contato ligado não chama a API", () => {
    montar([], <AbaProcessos pasta={pasta([])} aoAbrir={() => undefined} />);
    expect(screen.getByText("Nenhum contato ligado")).toBeTruthy();
  });
});

describe("aba WhatsApp (cenário 37)", () => {
  const msg = (extra: Partial<Mensagem>): Mensagem => ({
    id: "00000000-0000-4000-8000-000000000501",
    direcao: "recebida",
    tipo: "texto",
    status: "recebida",
    enviadaEm: QUANDO,
    ...extra,
  });

  it("mostra só a conversa do contato ligado, em ordem", async () => {
    montar(
      [
        http.get("*/v1/conversas", () =>
          HttpResponse.json({
            itens: [
              {
                id: CONVERSA,
                canal: "whatsapp",
                contato: { id: CONTATO, nome: "Maria Souza" },
              },
              {
                id: "00000000-0000-4000-8000-000000000302",
                canal: "whatsapp",
                contato: { id: OUTRO, nome: "Maria Souza Lima" },
              },
            ].map((c) => ({
              ...c,
              previa: "",
              ultimaMensagemEm: QUANDO,
              naoLidas: 0,
              atendimento: "ia",
              etiquetas: [],
              tipoContato: "cliente",
            })),
          }),
        ),
        http.get("*/v1/conversas/:id/mensagens", ({ params }) => {
          expect(params.id).toBe(CONVERSA);
          return HttpResponse.json({
            itens: [
              msg({
                id: "00000000-0000-4000-8000-000000000502",
                texto: "Segunda",
                enviadaEm: "2026-10-02T12:00:00Z",
                direcao: "enviada",
                autor: "ia",
              }),
              msg({ texto: "Primeira", autor: "cliente" }),
            ],
          });
        }),
      ],
      <AbaWhatsApp
        pasta={pasta([maria])}
        aoAbrirConversa={() => undefined}
        aoIrParaDados={() => undefined}
      />,
    );
    const itens = await screen.findAllByRole("listitem");
    expect(itens).toHaveLength(2);
    expect(itens[0]?.textContent).toContain("Primeira");
    expect(itens[1]?.textContent).toContain("Agente");
  });

  it("vazio quando o contato não tem conversa", async () => {
    montar(
      [http.get("*/v1/conversas", () => HttpResponse.json({ itens: [] }))],
      <AbaWhatsApp
        pasta={pasta([maria])}
        aoAbrirConversa={() => undefined}
        aoIrParaDados={() => undefined}
      />,
    );
    expect(
      await screen.findByText("Nenhuma conversa com os contatos desta pasta"),
    ).toBeTruthy();
  });

  it("erro com tentar de novo refaz a busca", async () => {
    let chamadas = 0;
    montar(
      [
        http.get(
          "*/v1/conversas",
          () => (chamadas++, new HttpResponse(null, { status: 500 })),
        ),
      ],
      <AbaWhatsApp
        pasta={pasta([maria])}
        aoAbrirConversa={() => undefined}
        aoIrParaDados={() => undefined}
      />,
    );
    fireEvent.click(await screen.findByRole("button", { name: /tentar/i }));
    await screen.findByRole("button", { name: /tentar/i });
    expect(chamadas).toBeGreaterThan(1);
  });
});
