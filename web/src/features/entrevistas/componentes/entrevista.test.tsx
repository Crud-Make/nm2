import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { CandidatoDetalhe, Entrevista } from "../rotulos";
import { Cartao } from "./cartao";
import { Detalhe } from "./detalhe";

const ID = "00000000-0000-7000-8000-000000000010";
const BASE: CandidatoDetalhe = {
  id: ID,
  nome: "Maria Souza",
  whatsapp: "+5511999990000",
  vaga: "Estagiária",
  status: "registrado",
  assinatura: "aceita",
  fotoEnviada: false,
  criadoEm: "2026-11-01T15:00:00Z",
};
const ENTREVISTA: Entrevista = {
  id: "00000000-0000-7000-8000-000000000020",
  candidatoId: ID,
  inicio: "2026-11-10T17:00:00Z",
  fim: "2026-11-10T17:30:00Z",
  inicioPorExtenso: "10 de novembro de 2026, 14:00",
  linkReuniao: "https://meet.google.com/abc-defg-hij",
  temTranscricao: false,
  situacaoAvaliacao: "pendente",
  criadoEm: "2026-11-03T12:00:00Z",
};
const APROVADO = {
  id: "t2",
  nome: "convite_entrevista",
  idioma: "pt_BR",
  categoria: "utilidade" as const,
  situacao: "aprovado" as const,
  texto: "",
  variaveis: [],
};
const problema = (status: number, title: string) =>
  HttpResponse.json(
    { status, title },
    { status, headers: { "content-type": "application/problem+json" } },
  );

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function abrir(detalhe: CandidatoDetalhe) {
  const atual = { ...detalhe };
  servidor.use(http.get("*/v1/candidatos/:id", () => HttpResponse.json(atual)));
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <Detalhe id={ID} admin aoFechar={() => undefined} />
    </QueryClientProvider>,
  );
  return (proximo: Partial<CandidatoDetalhe>) => Object.assign(atual, proximo);
}

describe("agendar", () => {
  it("manda início, fim e link e passa a agendado", async () => {
    let corpo: unknown;
    const trocar = abrir(BASE);
    servidor.use(
      http.post("*/v1/candidatos/:id/entrevistas", async ({ request }) => {
        corpo = await request.json();
        trocar({ status: "agendado", entrevistas: [ENTREVISTA] });
        return HttpResponse.json(ENTREVISTA, { status: 201 });
      }),
      http.get("*/v1/templates", () => HttpResponse.json({ itens: [] })),
    );
    fireEvent.change(await screen.findByLabelText("Data"), { target: { value: "2026-11-10" } });
    fireEvent.change(screen.getByLabelText("Início"), { target: { value: "14:00" } });
    fireEvent.change(screen.getByLabelText("Fim"), { target: { value: "14:30" } });
    fireEvent.change(screen.getByLabelText("Link da reunião"), {
      target: { value: "https://meet.google.com/abc-defg-hij" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Agendar entrevista" }));
    expect(await screen.findByText("10 de novembro de 2026, 14:00")).toBeTruthy();
    expect(corpo).toEqual({
      inicio: "2026-11-10T14:00:00-03:00",
      fim: "2026-11-10T14:30:00-03:00",
      linkReuniao: "https://meet.google.com/abc-defg-hij",
    });
  });

  it("link sem https não sai do navegador", async () => {
    abrir(BASE);
    fireEvent.change(await screen.findByLabelText("Data"), { target: { value: "2026-11-10" } });
    fireEvent.change(screen.getByLabelText("Início"), { target: { value: "14:00" } });
    fireEvent.change(screen.getByLabelText("Fim"), { target: { value: "14:30" } });
    fireEvent.change(screen.getByLabelText("Link da reunião"), {
      target: { value: "http://x.invalid" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Agendar entrevista" }));
    expect(await screen.findByText("O link da reunião começa com https://")).toBeTruthy();
  });
});

describe("convite", () => {
  const agendado = { ...BASE, status: "agendado" as const, entrevistas: [ENTREVISTA] };

  it("sem template aprovado mostra como criar", async () => {
    abrir(agendado);
    servidor.use(
      http.get("*/v1/templates", () =>
        HttpResponse.json({
          itens: [
            {
              id: "t1",
              nome: "em_analise",
              idioma: "pt_BR",
              categoria: "utilidade",
              situacao: "em_analise",
              texto: "",
              variaveis: [],
            },
          ],
        }),
      ),
    );
    expect(await screen.findByText(/Nenhum template aprovado/)).toBeTruthy();
  });

  it("envia o template escolhido; 409 mostra a orientação do servidor", async () => {
    abrir(agendado);
    servidor.use(
      http.get("*/v1/templates", () =>
        HttpResponse.json({
          itens: [
            {
              id: "t2",
              nome: "convite_entrevista",
              idioma: "pt_BR",
              categoria: "utilidade",
              situacao: "aprovado",
              texto: "",
              variaveis: [],
            },
          ],
        }),
      ),
      http.post("*/v1/entrevistas/:id/convite", () =>
        problema(409, "Crie o template convite_entrevista em Templates"),
      ),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Enviar convite" }));
    expect(await screen.findByText("Crie o template convite_entrevista em Templates")).toBeTruthy();
  });

  it("falhou mostra o motivo e tentar de novo volta à fila", async () => {
    let corpo: unknown;
    const trocar = abrir({
      ...agendado,
      entrevistas: [
        { ...ENTREVISTA, convite: { situacao: "falhou", motivo: "credencial da Meta inválida" } },
      ],
    });
    servidor.use(
      http.get("*/v1/templates", () => HttpResponse.json({ itens: [APROVADO] })),
      http.post("*/v1/entrevistas/:id/convite", async ({ request }) => {
        corpo = await request.json();
        trocar({ entrevistas: [{ ...ENTREVISTA, convite: { situacao: "na_fila" } }] });
        return HttpResponse.json({ situacao: "na_fila" }, { status: 202 });
      }),
    );
    expect(await screen.findByText(/credencial da Meta inválida/)).toBeTruthy();
    fireEvent.click(await screen.findByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Convite na fila de envio.")).toBeTruthy();
    expect(corpo).toEqual({ template: "convite_entrevista" });
  });
});

describe("transcrição e avaliação", () => {
  it("grava o texto colado; vazio é barrado antes", async () => {
    let corpo: unknown;
    abrir({
      ...BASE,
      status: "agendado",
      entrevistas: [{ ...ENTREVISTA, convite: { situacao: "enviado" } }],
    });
    servidor.use(
      http.post("*/v1/entrevistas/:id/transcricao", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ ...ENTREVISTA, temTranscricao: true });
      }),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Gravar transcrição" }));
    expect(screen.getByText("Cole a transcrição ou escolha um arquivo.")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Transcrição"), {
      target: { value: "Entrevistador: oi" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Gravar transcrição" }));
    await waitFor(() => expect(corpo).toEqual({ transcricao: "Entrevistador: oi" }));
  });

  it("avaliação pronta é sugestão, com os botões de decisão ao lado", async () => {
    abrir({
      ...BASE,
      status: "entrevistado",
      notaGeral: 8.5,
      entrevistas: [
        {
          ...ENTREVISTA,
          temTranscricao: true,
          situacaoAvaliacao: "pronta",
          avaliacao: {
            notaGeral: 8.5,
            recomendacao: "contratar",
            resumo: "Boa conversa",
            pontosFortes: ["Clareza"],
            perguntasNaoRespondidas: ["Pretensão salarial"],
          },
        },
      ],
    });
    expect(await screen.findByText("Contratar")).toBeTruthy();
    expect(screen.getByText(/Sugestão da IA/)).toBeTruthy();
    expect(screen.getByText("Pretensão salarial")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Aprovar candidato" })).toBeTruthy();
  });

  it("pedir avaliação mostra a fila; falhou avisa", async () => {
    abrir({
      ...BASE,
      status: "entrevistado",
      entrevistas: [{ ...ENTREVISTA, temTranscricao: true, situacaoAvaliacao: "falhou" }],
    });
    servidor.use(
      http.post("*/v1/entrevistas/:id/avaliacao", () =>
        problema(429, "Limite de avaliações por hora"),
      ),
    );
    expect(await screen.findByText(/A avaliação falhou/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Pedir avaliação" }));
    expect(await screen.findByText("Limite de avaliações por hora")).toBeTruthy();
  });
});

describe("cartão", () => {
  it("mostra a nota geral", () => {
    render(<Cartao candidato={{ ...BASE, notaGeral: 7 }} aoAbrir={() => undefined} />);
    expect(screen.getByLabelText("Nota geral").textContent).toBe("7");
  });
});
