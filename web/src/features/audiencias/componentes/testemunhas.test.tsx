import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Testemunha } from "../api/testemunhas";
import {
  contatoDeExemplo,
  detalheDeExemplo,
  handlersBasicos,
  testemunhaDeExemplo,
} from "../teste/dados";
import { PaginaDaAudiencia } from "./pagina-da-audiencia";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = detalheDeExemplo.id;
const T = testemunhaDeExemplo;

function abrir(itens: Testemunha[] | "erro") {
  let detalhes = 0;
  servidor.use(
    http.get(`*/v1/audiencias/${ID}`, () => {
      detalhes += 1;
      return HttpResponse.json(detalheDeExemplo);
    }),
    http.get(`*/v1/audiencias/${ID}/testemunhas`, () =>
      itens === "erro" ? new HttpResponse(null, { status: 500 }) : HttpResponse.json({ itens }),
    ),
    http.get(`*/v1/testemunhas/${T.id}/contatos`, () =>
      HttpResponse.json({ itens: [contatoDeExemplo] }),
    ),
    ...handlersBasicos(),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaDaAudiencia id={ID} aoVoltar={() => undefined} />
    </QueryClientProvider>,
  );
  return { detalhes: () => detalhes };
}

async function irParaAba() {
  fireEvent.click(await screen.findByRole("tab", { name: "Testemunhas" }));
}

describe("aba Testemunhas (033-B)", () => {
  it("sem testemunha mostra o vazio do NM ONE", async () => {
    abrir([]);
    await irParaAba();
    expect(await screen.findByText("Nenhuma testemunha cadastrada")).toBeTruthy();
    expect(screen.getByText("Testemunhas: 0/0 confirmadas")).toBeTruthy();
  });

  it("erro ao listar oferece tentar de novo", async () => {
    abrir("erro");
    await irParaAba();
    expect(await screen.findByText(/Não foi possível carregar as testemunhas/)).toBeTruthy();
  });

  it("nome é obrigatório e o cadastro manda Idempotency-Key", async () => {
    let corpo: unknown;
    let chave: string | null = null;
    abrir([]);
    servidor.use(
      http.post(`*/v1/audiencias/${ID}/testemunhas`, async ({ request }) => {
        chave = request.headers.get("Idempotency-Key");
        corpo = await request.json();
        return HttpResponse.json(T, { status: 201 });
      }),
    );
    await irParaAba();
    fireEvent.click(await screen.findByRole("button", { name: /Nova Testemunha/ }));
    fireEvent.click(screen.getByRole("button", { name: "Cadastrar" }));
    expect(await screen.findByText("Informe o nome da testemunha")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Nome *"), {
      target: { value: " Testemunha Exemplo " },
    });
    fireEvent.change(screen.getByLabelText("Forma de participação"), {
      target: { value: "presencial" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Cadastrar" }));
    await waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    expect(chave).toBeTruthy();
    expect(corpo).toMatchObject({
      nome: "Testemunha Exemplo",
      formaParticipacao: "presencial",
      cpf: null,
    });
  });

  it("trocar o status grava e recarrega o semáforo da audiência", async () => {
    let corpo: unknown;
    const tela = abrir([T]);
    servidor.use(
      http.patch(`*/v1/testemunhas/${T.id}`, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ ...T, status: "confirmada" });
      }),
    );
    await irParaAba();
    fireEvent.click(await screen.findByRole("button", { name: /Testemunha Exemplo/ }));
    const antes = tela.detalhes();
    fireEvent.change(screen.getByLabelText("Status de Testemunha Exemplo"), {
      target: { value: "confirmada" },
    });
    await waitFor(() => expect(tela.detalhes()).toBeGreaterThan(antes));
    expect(corpo).toEqual({ status: "confirmada" });
    expect(screen.getByRole("button", { name: "Agendar orientação" })).toHaveProperty(
      "disabled",
      true,
    );
  });
});

describe("cartão da testemunha (033-B)", () => {
  it("histórico mostra autor e registra novo contato", async () => {
    let corpo: unknown;
    abrir([T]);
    servidor.use(
      http.post(`*/v1/testemunhas/${T.id}/contatos`, async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json(contatoDeExemplo, { status: 201 });
      }),
    );
    await irParaAba();
    fireEvent.click(await screen.findByRole("button", { name: /Testemunha Exemplo/ }));
    expect(await screen.findByText("Atendeu e pediu retorno amanhã")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Tipo de contato"), { target: { value: "email" } });
    fireEvent.change(screen.getByLabelText("Resumo do contato"), {
      target: { value: "Mandou e-mail" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Registrar" }));
    await waitFor(() => expect(corpo).toEqual({ tipo: "email", resumo: "Mandou e-mail" }));
  });

  it("remover pede a confirmação do NM ONE antes de apagar", async () => {
    let removeu = false;
    abrir([T]);
    servidor.use(
      http.delete(`*/v1/testemunhas/${T.id}`, () => {
        removeu = true;
        return new HttpResponse(null, { status: 204 });
      }),
    );
    await irParaAba();
    fireEvent.click(await screen.findByRole("button", { name: /Testemunha Exemplo/ }));
    fireEvent.click(screen.getByRole("button", { name: "Remover Testemunha Exemplo" }));
    expect(screen.getByText("Remover Testemunha Exemplo da lista de testemunhas?")).toBeTruthy();
    expect(removeu).toBe(false);
    fireEvent.click(screen.getByRole("button", { name: "Remover" }));
    await waitFor(() => expect(removeu).toBe(true));
  });
});
