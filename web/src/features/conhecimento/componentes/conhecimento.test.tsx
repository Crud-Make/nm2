import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { criarHandlersDoConhecimento } from "../mocks/handlers";
import { TelaDoConhecimento } from "./tela-do-conhecimento";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoConhecimento admin={admin} />
    </QueryClientProvider>,
  );
}

const abrirLista = async () =>
  fireEvent.click(await screen.findByRole("button", { name: /Ver materiais/ }));

const problema = (status: number, title: string) =>
  http.post("*/v1/conhecimento/fontes", () => HttpResponse.json({ status, title }, { status }));

describe("TelaDoConhecimento", () => {
  it("lista com estado em frase e motivo; quem não é admin não vê ações", async () => {
    servidor.use(...criarHandlersDoConhecimento());
    montar(false);
    await abrirLista();
    expect(await screen.findByText("Pronta para o Caco")).toBeTruthy();
    expect(screen.getByText(/versão com texto selecionável/)).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Novo material" })).toBeNull();
    expect(screen.queryByRole("button", { name: /^Arquivar/ })).toBeNull();
  });

  it("vazio e erro têm texto próprio", async () => {
    servidor.use(...criarHandlersDoConhecimento({ materiais: [] }));
    montar(true);
    expect(await screen.findByText("Nenhum material ainda")).toBeTruthy();
    cleanup();
    servidor.use(
      http.get("*/v1/conhecimento/fontes", () => new HttpResponse(null, { status: 500 })),
    );
    montar(true);
    expect((await screen.findByRole("alert")).textContent).toContain("materiais do escritório");
  });

  it("cola um FAQ, mostra o formato e o material entra lendo", async () => {
    servidor.use(...criarHandlersDoConhecimento({ materiais: [] }));
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Novo material" }));
    expect(screen.getByText(/## Pergunta:/)).toBeTruthy();
    const salvar = screen.getByRole("button", {
      name: "Salvar material",
    }) as HTMLButtonElement;
    expect(salvar.disabled).toBe(true);
    fireEvent.change(screen.getByLabelText("Nome"), {
      target: { value: "FAQ" },
    });
    fireEvent.change(screen.getByLabelText("Perguntas"), {
      target: { value: "## Pergunta: a\n## Resposta: b" },
    });
    fireEvent.click(salvar);
    await abrirLista();
    expect(await screen.findByText("Lendo o material…")).toBeTruthy();
  });

  it("mostra a frase do 422 da API perto do formulário", async () => {
    servidor.use(
      problema(422, "O FAQ não tem nenhuma pergunta."),
      ...criarHandlersDoConhecimento({ materiais: [] }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Novo material" }));
    fireEvent.change(screen.getByLabelText("Nome"), {
      target: { value: "FAQ" },
    });
    fireEvent.change(screen.getByLabelText("Perguntas"), {
      target: { value: "texto solto" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar material" }));
    expect((await screen.findByRole("alert")).textContent).toBe("O FAQ não tem nenhuma pergunta.");
  });

  it("indexar de novo aparece quando falhou e arquivar tira da lista", async () => {
    const falhou = {
      id: "f1",
      nome: "Tabela",
      tipo: "documento" as const,
      estado: "falhou" as const,
      criadaEm: "2026-10-20T13:00:00Z",
      atualizadaEm: "2026-10-20T13:00:00Z",
      restritaDirecao: false,
      areas: [],
      situacao: "nao_validada" as const,
    };
    servidor.use(...criarHandlersDoConhecimento({ materiais: [falhou] }));
    montar(true);
    fireEvent.click(
      await abrirLista().then(() =>
        screen.findByRole("button", { name: "Indexar de novo Tabela" }),
      ),
    );
    expect(await screen.findByText("Lendo o material…")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Arquivar Tabela" }));
    fireEvent.click(screen.getByRole("button", { name: "Arquivar material" }));
    await waitFor(() => expect(screen.queryByText("Tabela")).toBeNull());
  });
});

describe("Situação do material", () => {
  const faq = "Exemplo: FAQ do escritório";
  const abrir = async () => {
    await abrirLista();
    fireEvent.click(screen.getByRole("button", { name: `Mudar situação de ${faq}` }));
  };

  it("quem não é admin vê a situação e não muda", async () => {
    servidor.use(...criarHandlersDoConhecimento());
    montar(false);
    await abrirLista();
    expect(screen.getByText("Oficial")).toBeTruthy();
    expect(screen.getByText("Não validada")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Mudar situação/ })).toBeNull();
  });

  it("admin marca com data; oficial avisa que vai em toda pergunta", async () => {
    servidor.use(...criarHandlersDoConhecimento());
    montar(true);
    await abrir();
    expect(screen.queryByLabelText(/Vale/)).toBeNull();
    const campo = screen.getByLabelText("Situação");
    fireEvent.change(campo, { target: { value: "oficial" } });
    expect(screen.getByText(/toda pergunta da equipe/)).toBeTruthy();
    fireEvent.change(campo, { target: { value: "historica" } });
    fireEvent.change(screen.getByLabelText("Valeu até (opcional)"), {
      target: { value: "2026-03-10" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar situação" }));
    expect(await screen.findByText("Histórica, valeu até 10/03/2026")).toBeTruthy();
  });

  it("erro da API fica junto do formulário", async () => {
    servidor.use(
      http.patch("*/v1/conhecimento/fontes/:id", () =>
        HttpResponse.json({ status: 422, title: "A data não pode ser futura." }, { status: 422 }),
      ),
      ...criarHandlersDoConhecimento(),
    );
    montar(true);
    await abrir();
    fireEvent.change(screen.getByLabelText("Situação"), {
      target: { value: "historica" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar situação" }));
    expect((await screen.findByRole("alert")).textContent).toBe("A data não pode ser futura.");
  });
});

describe("Testar a busca", () => {
  it("busca sem resultado diz que a base não tem a resposta e mostra a melhor nota", async () => {
    servidor.use(
      http.post("*/v1/conhecimento/busca", () =>
        HttpResponse.json({ itens: [], limiar: 0.4, melhorNota: 0.31 }),
      ),
      ...criarHandlersDoConhecimento(),
    );
    montar(false);
    fireEvent.change(await screen.findByLabelText("Pergunta do cliente"), {
      target: { value: "Quanto custa?" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Buscar trechos" }));
    expect(await screen.findByText(/A base não tem essa resposta.*0,31/)).toBeTruthy();
  });

  it("só por palavra avisa que a busca por significado parou e esconde a nota", async () => {
    const itens = [{ conteudo: "RG e CPF", nota: 0, fonte: "FAQ" }];
    servidor.use(
      http.post("*/v1/conhecimento/busca", () =>
        HttpResponse.json({ itens, limiar: 0.4, soPorPalavra: true }),
      ),
      ...criarHandlersDoConhecimento(),
    );
    montar(false);
    fireEvent.change(await screen.findByLabelText("Pergunta do cliente"), {
      target: { value: "Documentos?" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Buscar trechos" }));
    expect(await screen.findByText("RG e CPF")).toBeTruthy();
    expect(screen.getByText(/busca por significado está parada.*chave da OpenAI/)).toBeTruthy();
    expect(screen.queryByText(/^nota /)).toBeNull();
  });

  it("busca com resultado normal mostra a nota, sem aviso", async () => {
    servidor.use(...criarHandlersDoConhecimento());
    montar(false);
    fireEvent.change(await screen.findByLabelText("Pergunta do cliente"), {
      target: { value: "Documentos?" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Buscar trechos" }));
    expect(await screen.findByText("nota 0,82")).toBeTruthy();
    expect(screen.queryByText(/busca por significado/)).toBeNull();
  });

  it("busca com 503 diz que falta a chave ou o crédito", async () => {
    servidor.use(
      http.post("*/v1/conhecimento/busca", () => new HttpResponse(null, { status: 503 })),
      ...criarHandlersDoConhecimento(),
    );
    montar(false);
    fireEvent.change(await screen.findByLabelText("Pergunta do cliente"), {
      target: { value: "Prazo?" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Buscar trechos" }));
    expect((await screen.findByRole("alert")).textContent).toMatch(/falta a chave.*sem crédito/);
  });
});
