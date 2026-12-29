import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDoConhecimento } from "../mocks/handlers";
import { criarHandlersDasPropostas, PROPOSTAS_DE_EXEMPLO } from "../mocks/propostas";
import { TelaDoConhecimento } from "./tela-do-conhecimento";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(admin = true) {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <TelaDoConhecimento admin={admin} />
    </QueryClientProvider>,
  );
}

const PERGUNTA = "Exemplo: quais documentos pedir na admissão?";
const revisar = async () =>
  fireEvent.click(await screen.findByRole("button", { name: `Revisar: ${PERGUNTA}` }));

describe("FilaDePropostas", () => {
  it("só a direção vê a fila, com a contagem", async () => {
    servidor.use(...criarHandlersDoConhecimento());
    montar(false);
    await screen.findByRole("button", { name: /Ver materiais/ });
    expect(screen.queryByText(/Propostas para o Caco/)).toBeNull();
    cleanup();
    montar();
    expect(await screen.findByText(PERGUNTA)).toBeTruthy();
    expect(screen.getByRole("heading", { name: /Propostas para o Caco/ }).textContent).toContain(
      "(1)",
    );
    expect(screen.getByText(/ensinado por Pessoa de Exemplo em 22\/10\/2026/)).toBeTruthy();
  });

  it("aprova com o texto ajustado, a data e a troca que a direção confirmou", async () => {
    let enviado: unknown;
    servidor.use(
      http.post("*/v1/conhecimento/propostas/:id/aprovar", async ({ request }) => {
        enviado = await request.clone().json();
      }),
      ...criarHandlersDoConhecimento(),
    );
    montar();
    await revisar();
    fireEvent.click(await screen.findByLabelText(/É o mesmo assunto/));
    fireEvent.change(screen.getByLabelText("Resposta que o Caco vai dar"), {
      target: { value: "Exemplo: RG, CPF e carteira." },
    });
    fireEvent.change(screen.getByLabelText("Vale até (opcional)"), {
      target: { value: "2099-12-31" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Aprovar para todo o escritório" }));
    expect(await screen.findByText("Nenhuma proposta espera sua decisão")).toBeTruthy();
    expect(enviado).toEqual({
      pergunta: PERGUNTA,
      resposta: "Exemplo: RG, CPF e carteira.",
      valeAte: "2099-12-31",
      substitui: "Exemplo: o que o novato traz?",
    });
    fireEvent.click(screen.getByRole("button", { name: "Ver histórico" }));
    expect(await screen.findByText(/decidido por Direção.*vale até 31\/12\/2099/)).toBeTruthy();
  });

  it("recusar exige o motivo, que fica no histórico", async () => {
    servidor.use(...criarHandlersDoConhecimento());
    montar();
    await revisar();
    fireEvent.click(await screen.findByRole("button", { name: "Recusar" }));
    const enviar = screen.getByRole("button", { name: "Recusar proposta" }) as HTMLButtonElement;
    expect(enviar.disabled).toBe(true);
    fireEvent.change(screen.getByLabelText("Por que recusar?"), {
      target: { value: "Falta o CPF." },
    });
    fireEvent.click(enviar);
    expect(await screen.findByText("Nenhuma proposta espera sua decisão")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Ver histórico" }));
    expect(await screen.findByText(/motivo: Falta o CPF\./)).toBeTruthy();
  });

  it("a vencida se renova e o erro da API aparece perto do botão", async () => {
    servidor.use(
      http.post("*/v1/conhecimento/propostas/:id/aprovar", () =>
        HttpResponse.json({ status: 409, title: "Esta proposta já foi decidida" }, { status: 409 }),
      ),
      ...criarHandlersDasPropostas([
        {
          ...PROPOSTAS_DE_EXEMPLO[0]!,
          estado: "vencida",
          resposta: "Exemplo: RG.",
          valeAte: "2026-10-30",
        },
      ]),
      ...criarHandlersDoConhecimento(),
    );
    montar();
    expect(await screen.findByText(/parou de responder.*valeu até 30\/10\/2026/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: `Renovar: ${PERGUNTA}` }));
    fireEvent.click(await screen.findByRole("button", { name: "Aprovar para todo o escritório" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Esta proposta já foi decidida");
  });

  it("falha ao ler a fila tem texto próprio", async () => {
    servidor.use(
      http.get("*/v1/conhecimento/propostas", () => new HttpResponse(null, { status: 500 })),
      ...criarHandlersDoConhecimento(),
    );
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("propostas da equipe");
  });
});
