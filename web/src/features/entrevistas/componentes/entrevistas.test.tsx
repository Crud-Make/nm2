import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Candidato, CandidatoDetalhe } from "../rotulos";
import { TelaDeEntrevistas } from "./tela-de-entrevistas";

const MARIA: Candidato = {
  id: "00000000-0000-7000-8000-000000000010",
  nome: "Maria Souza",
  email: "maria@exemplo.invalid",
  whatsapp: "+5511999990000",
  vaga: "Estagiária",
  status: "registrado",
  assinatura: "pendente",
  fotoEnviada: false,
  criadoEm: "2026-11-01T15:00:00Z",
};

const DETALHE: CandidatoDetalhe = {
  ...MARIA,
  fotoEnviada: true,
  linkExpiraEm: "2026-11-08T15:00:00Z",
  fotoUrl: "/v1/candidatos/00000000-0000-7000-8000-000000000010/foto",
  analise: {
    situacao: "pronta",
    nomeLegivel: true,
    nomeExtraido: "Maria Sousa",
    assinaturaPresente: true,
    assinaturaAutentica: false,
    confianca: 99,
    observacoes: "Traço contínuo",
  },
};

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(admin = false) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDeEntrevistas admin={admin} />
    </QueryClientProvider>,
  );
}

function lista(itens: Candidato[]) {
  return http.get("*/v1/candidatos", ({ request }) => {
    const status = new URL(request.url).searchParams.get("status");
    const visiveis = status === null ? itens : itens.filter((item) => item.status === status);
    return HttpResponse.json({ itens: visiveis });
  });
}

describe("lista de candidatos", () => {
  it("mostra nome, vaga, celular e status Registrado", async () => {
    servidor.use(lista([MARIA]));
    montar();
    expect(await screen.findByRole("heading", { name: "Entrevistas" })).toBeTruthy();
    const cartao = await screen.findByRole("button", { name: /Maria Souza/ });
    expect(within(cartao).getByText("Estagiária")).toBeTruthy();
    expect(within(cartao).getByText("Registrado")).toBeTruthy();
    expect(within(cartao).getByText("maria@exemplo.invalid")).toBeTruthy();
  });

  it("vazio tem texto próprio", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByText("Nenhum candidato")).toBeTruthy();
  });

  it("erro oferece tentar de novo", async () => {
    servidor.use(http.get("*/v1/candidatos", () => new HttpResponse(null, { status: 503 })));
    montar();
    expect(await screen.findByRole("alert")).toBeTruthy();
    servidor.use(lista([MARIA]));
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Maria Souza")).toBeTruthy();
  });

  it("filtra por status no servidor", async () => {
    servidor.use(lista([MARIA]));
    montar();
    await screen.findByText("Maria Souza");
    fireEvent.change(screen.getByLabelText("Status"), { target: { value: "aprovado" } });
    expect(await screen.findByText("Nenhum candidato encontrado")).toBeTruthy();
  });

  it("cadastra e mostra o link uma vez", async () => {
    servidor.use(
      lista([]),
      http.post("*/v1/candidatos", () =>
        HttpResponse.json(
          { ...MARIA, link: "/interview/tokendeteste", linkExpiraEm: "2026-11-08T15:00:00Z" },
          { status: 201 },
        ),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Cadastrar candidato" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Maria Souza" } });
    fireEvent.change(screen.getByLabelText("Vaga"), { target: { value: "Estagiária" } });
    fireEvent.change(screen.getByLabelText("Celular"), { target: { value: "11999990000" } });
    fireEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Cadastrar candidato" }),
    );
    const link = (await screen.findByRole("textbox", {
      name: "Link do candidato",
    })) as HTMLInputElement;
    expect(link.value).toContain("/interview/tokendeteste");
    expect(screen.getByText(/aparece só agora/)).toBeTruthy();
  });

  it("celular inválido mostra o aviso do servidor", async () => {
    servidor.use(
      lista([]),
      http.post("*/v1/candidatos", () =>
        HttpResponse.json(
          { status: 422, title: "WhatsApp fora do Brasil ou sem DDD" },
          { status: 422, headers: { "content-type": "application/problem+json" } },
        ),
      ),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Cadastrar candidato" }));
    fireEvent.change(screen.getByLabelText("Nome"), { target: { value: "Maria Souza" } });
    fireEvent.change(screen.getByLabelText("Vaga"), { target: { value: "Estagiária" } });
    fireEvent.change(screen.getByLabelText("Celular"), { target: { value: "999" } });
    fireEvent.click(
      within(screen.getByRole("dialog")).getByRole("button", { name: "Cadastrar candidato" }),
    );
    expect(await screen.findByText("WhatsApp fora do Brasil ou sem DDD")).toBeTruthy();
  });
});

describe("detalhe e decisão", () => {
  function abrir(admin: boolean, detalhe: CandidatoDetalhe = DETALHE) {
    const atual = { ...detalhe };
    servidor.use(
      lista([MARIA]),
      http.get("*/v1/candidatos/:id", () => HttpResponse.json(atual)),
      http.get("*/v1/candidatos/:id/foto", () => new HttpResponse(null, { status: 204 })),
    );
    montar(admin);
    return {
      atual,
      substituir(proximo: CandidatoDetalhe) {
        Object.assign(atual, proximo);
      },
    };
  }

  it("mostra a sugestão e os dois nomes, sem aprovar sozinho", async () => {
    abrir(false);
    fireEvent.click(await screen.findByText("Maria Souza"));
    expect(await screen.findByText("Maria Sousa")).toBeTruthy();
    expect(screen.getByText("Os nomes diferem. O cadastro não muda sozinho.")).toBeTruthy();
    expect(screen.getByText("99%")).toBeTruthy();
    expect(screen.getByText("Pendente")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Aceitar assinatura" })).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Aprovar candidato" })).toBeNull();
  });

  it("aceitar a assinatura é um botão da equipe", async () => {
    const estado = abrir(false);
    let decisao = "";
    servidor.use(
      http.post("*/v1/candidatos/:id/assinatura", async ({ request }) => {
        const corpo = (await request.json()) as { decisao: "aceita" | "recusada" };
        decisao = corpo.decisao;
        estado.substituir({ ...DETALHE, assinatura: corpo.decisao });
        return HttpResponse.json(estado.atual);
      }),
    );
    fireEvent.click(await screen.findByText("Maria Souza"));
    fireEvent.click(await screen.findByRole("button", { name: "Aceitar assinatura" }));
    expect(await screen.findByText("Aceita")).toBeTruthy();
    expect(decisao).toBe("aceita");
    expect(screen.queryByRole("button", { name: "Aceitar assinatura" })).toBeNull();
  });

  it("mostra o motivo real quando a análise não foi feita", async () => {
    abrir(false, {
      ...DETALHE,
      analise: {
        situacao: "nao_analisada",
        observacoes: "O limite do mês da IA acabou; confira a assinatura a olho.",
      },
    });
    fireEvent.click(await screen.findByText("Maria Souza"));
    expect(await screen.findByText(/O limite do mês da IA acabou/)).toBeTruthy();
  });

  it("só admin aprova ou rejeita o candidato", async () => {
    const estado = abrir(true);
    let decisao = "";
    servidor.use(
      http.post("*/v1/candidatos/:id/decisao", async ({ request }) => {
        const corpo = (await request.json()) as { decisao: "aprovado" | "rejeitado" };
        decisao = corpo.decisao;
        estado.substituir({ ...DETALHE, status: corpo.decisao });
        return HttpResponse.json(estado.atual);
      }),
    );
    fireEvent.click(await screen.findByText("Maria Souza"));
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar candidato" }));
    await waitFor(() => expect(decisao).toBe("aprovado"));
    expect(screen.queryByRole("button", { name: "Aprovar candidato" })).toBeNull();
    expect(screen.getAllByText("Aprovado").length).toBeGreaterThan(1);
  });
});
