import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import type { ReactNode } from "react";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Proposta } from "../api/propostas";
import { criarHandlersDePropostas } from "../mocks/handlers";
import { FaixaDePropostas } from "./faixa-de-propostas";
import { PropostaNoAviso } from "./proposta-no-aviso";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONVERSA = "0199a1f0-0000-7000-8000-0000000000c1";
const ID = "0199a1f0-0000-7000-8000-0000000000a1";
const OUTRA = "0199a1f0-0000-7000-8000-0000000000a2";
// id próprio: a chave da aprovação fica guardada por proposta durante o arquivo de teste
const OUTRA_PROPOSTA = "0199a1f0-0000-7000-8000-0000000000a3";
const MOTIVO = "Confirmar a audiência de 12/11 com o cliente";
const PRAZO = "Avisar a equipe do prazo de 12/11";
const ANA = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const QUANDO = "2026-11-01T14:30:00.000Z";
const FATO_MUDOU = "A pendência mudou ou foi resolvida antes da aprovação";

function proposta(parcial: Partial<Proposta> & Pick<Proposta, "id" | "status">): Proposta {
  return {
    regra: "audiencia_sem_confirmacao",
    motivo: MOTIVO,
    ferramenta: "responder_cliente",
    clienteId: "0199a1f0-0000-7000-8000-0000000000d1",
    conversaId: CONVERSA,
    criadaEm: "2026-11-01T14:00:00.000Z",
    ...parcial,
  };
}

function montar(ui: ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>);
}

function faixaCom(itens: Proposta[]) {
  servidor.use(...criarHandlersDePropostas(itens));
  montar(<FaixaDePropostas conversaId={CONVERSA} />);
}

describe("faixa no topo da conversa", () => {
  it("mostra o motivo e os botões, sem termo interno", async () => {
    faixaCom([proposta({ id: ID, status: "aberta" })]);
    expect(await screen.findByRole("region", { name: "Proposta do agente" })).toBeTruthy();
    expect(screen.getByText(MOTIVO)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Aprovar" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Recusar" })).toBeTruthy();
    expect(screen.queryByText(/Orquestrador|x-agente|audiencia_sem/)).toBeNull();
  });

  it("sem proposta desta conversa não ocupa a tela", async () => {
    faixaCom([proposta({ id: ID, status: "aberta", conversaId: OUTRA })]);
    await waitFor(() =>
      expect(screen.queryByRole("status", { name: "Lendo as propostas" })).toBeNull(),
    );
    expect(screen.queryByRole("region", { name: "Proposta do agente" })).toBeNull();
  });

  it("carregando mostra o esqueleto", async () => {
    servidor.use(http.get("*/v1/propostas", () => delay("infinite")));
    montar(<FaixaDePropostas conversaId={CONVERSA} />);
    expect(await screen.findByRole("status", { name: "Lendo as propostas" })).toBeTruthy();
  });

  it("erro diz o que houve e deixa tentar de novo", async () => {
    let falhou = true;
    servidor.use(
      http.get("*/v1/propostas", () =>
        falhou
          ? new HttpResponse(null, { status: 503 })
          : HttpResponse.json({ itens: [proposta({ id: ID, status: "aberta" })] }),
      ),
    );
    montar(<FaixaDePropostas conversaId={CONVERSA} />);
    expect(await screen.findByText("Não foi possível carregar as propostas.")).toBeTruthy();
    falhou = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText(MOTIVO)).toBeTruthy();
  });
});

describe("aprovar", () => {
  it("envia a pergunta e mostra quem decidiu", async () => {
    faixaCom([proposta({ id: ID, status: "aberta" })]);
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar" }));
    expect(await screen.findByText("Aprovada — pergunta enviada ao cliente")).toBeTruthy();
    expect(screen.getByText(/Ana Lima, 01\/11\/2026/)).toBeTruthy();
    expect(screen.getByText(/11:30/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Aprovar" })).toBeNull();
  });

  it("aprovar prazo avisa a equipe", async () => {
    faixaCom([
      proposta({
        id: ID,
        status: "aberta",
        regra: "prazo_vencendo",
        ferramenta: "avisar_prazo_vencendo",
        motivo: PRAZO,
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar" }));
    expect(await screen.findByText("Aprovada — aviso de prazo aberto para a equipe")).toBeTruthy();
  });

  it("a decidida sai das abertas e a outra fica", async () => {
    faixaCom([
      proposta({ id: ID, status: "aberta" }),
      proposta({ id: OUTRA, status: "aberta", motivo: PRAZO, ferramenta: "avisar_prazo_vencendo" }),
    ]);
    const [primeiro] = await screen.findAllByRole("button", { name: "Aprovar" });
    fireEvent.click(primeiro ?? document.body);
    expect(await screen.findByText("Aprovada — pergunta enviada ao cliente")).toBeTruthy();
    expect(screen.getAllByRole("button", { name: "Aprovar" })).toHaveLength(1);
    expect(screen.getByText(PRAZO)).toBeTruthy();
  });
});

describe("recusar e fato mudado", () => {
  it("recusar abre o motivo, até 300, e fecha", async () => {
    let corpo: unknown;
    const aberta = proposta({ id: ID, status: "aberta" });
    faixaCom([aberta]);
    servidor.use(
      http.post("*/v1/propostas/:id/recusar", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({
          ...aberta,
          status: "recusada",
          decididaPor: ANA,
          decididaEm: QUANDO,
        });
      }),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Recusar" }));
    const campo = screen.getByRole("textbox", { name: "Motivo da recusa" });
    expect(campo.getAttribute("maxlength")).toBe("300");
    fireEvent.change(campo, { target: { value: "não faz sentido" } });
    fireEvent.click(screen.getByRole("button", { name: "Recusar" }));
    expect(await screen.findByText("Recusada")).toBeTruthy();
    expect(corpo).toEqual({ motivo: "não faz sentido" });
    expect(screen.queryByRole("button", { name: "Aprovar" })).toBeNull();
  });

  it("recusar sem motivo também fecha", async () => {
    faixaCom([proposta({ id: ID, status: "aberta" })]);
    fireEvent.click(await screen.findByRole("button", { name: "Recusar" }));
    fireEvent.click(screen.getByRole("button", { name: "Recusar" }));
    expect(await screen.findByText("Recusada")).toBeTruthy();
  });

  it("fato mudado fecha como não se aplica, com o motivo da API", async () => {
    const aberta = proposta({ id: ID, status: "aberta" });
    faixaCom([aberta]);
    servidor.use(
      http.post("*/v1/propostas/:id/aprovar", () =>
        HttpResponse.json({
          ...aberta,
          status: "nao_se_aplica",
          motivoRecusa: FATO_MUDOU,
          decididaPor: ANA,
          decididaEm: QUANDO,
        }),
      ),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar" }));
    expect(await screen.findByText(`Não se aplica — ${FATO_MUDOU}`)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Aprovar" })).toBeNull();
  });
});

describe("conflito, envio e falha", () => {
  it("409 avisa que outra pessoa decidiu e recarrega a lista", async () => {
    const aberta = proposta({ id: ID, status: "aberta" });
    let leituras = 0;
    servidor.use(
      http.get("*/v1/propostas", ({ request }) => {
        leituras += 1;
        const url = new URL(request.url);
        const cabe = aberta.status === url.searchParams.get("status");
        const dela = aberta.conversaId === url.searchParams.get("conversaId");
        return HttpResponse.json({ itens: cabe && dela ? [aberta] : [] });
      }),
      http.post("*/v1/propostas/:id/aprovar", () => {
        aberta.status = "aprovada";
        return HttpResponse.json({ status: 409, title: "proposta já decidida" }, { status: 409 });
      }),
    );
    montar(<FaixaDePropostas conversaId={CONVERSA} />);
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar" }));
    const antes = leituras;
    expect(await screen.findByText("Outra pessoa já decidiu esta proposta")).toBeTruthy();
    await waitFor(() => expect(leituras).toBeGreaterThan(antes));
    expect(screen.queryByRole("button", { name: "Aprovar" })).toBeNull();
  });

  it("enquanto envia, os botões ficam desabilitados", async () => {
    faixaCom([proposta({ id: ID, status: "executando" })]);
    expect(await screen.findByText("Enviando…")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Aprovar" }).hasAttribute("disabled")).toBe(true);
    expect(screen.getByRole("button", { name: "Recusar" }).hasAttribute("disabled")).toBe(true);
  });

  it("falha ao decidir fica junto dos botões", async () => {
    faixaCom([proposta({ id: ID, status: "aberta" })]);
    servidor.use(
      http.post("*/v1/propostas/:id/aprovar", () => new HttpResponse(null, { status: 503 })),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar" }));
    expect(
      await screen.findByText("Não foi possível decidir esta proposta; tente de novo"),
    ).toBeTruthy();
    expect(screen.getByRole("button", { name: "Aprovar" })).toBeTruthy();
  });

  it("repetir Aprovar depois de erro manda a mesma Idempotency-Key", async () => {
    const chaves: (string | null)[] = [];
    faixaCom([proposta({ id: OUTRA_PROPOSTA, status: "aberta" })]);
    servidor.use(
      http.post("*/v1/propostas/:id/aprovar", ({ request }) => {
        chaves.push(request.headers.get("Idempotency-Key"));
        return new HttpResponse(null, { status: 503 });
      }),
    );
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar" }));
    await screen.findByText("Não foi possível decidir esta proposta; tente de novo");
    fireEvent.click(screen.getByRole("button", { name: "Aprovar" }));
    await waitFor(() => expect(chaves).toHaveLength(2));
    expect(chaves[0]).not.toBeNull();
    expect(chaves[1]).toBe(chaves[0]);
  });
});

describe("proposta no aviso", () => {
  it("mostra aprovar e recusar quando a proposta está aberta", async () => {
    servidor.use(...criarHandlersDePropostas([proposta({ id: ID, status: "aberta" })]));
    montar(<PropostaNoAviso id={ID} />);
    expect(await screen.findByRole("button", { name: "Aprovar" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Recusar" })).toBeTruthy();
  });

  it("não inventa botão se a proposta não está na lista", async () => {
    servidor.use(...criarHandlersDePropostas([]));
    montar(<PropostaNoAviso id={ID} />);
    await waitFor(() =>
      expect(screen.queryByRole("status", { name: "Lendo a proposta" })).toBeNull(),
    );
    expect(screen.queryByRole("button", { name: "Aprovar" })).toBeNull();
  });
});
