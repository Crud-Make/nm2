import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, within } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { VersaoAgente } from "../api/agentes";
import { estadoInicial, type EstadoDoPapel } from "../mocks/estado";
import { criarHandlersDoAgente } from "../mocks/handlers";
import { TelaDoAgente } from "./tela-do-agente";

// a seção de materiais (spec 022) lê a base; aqui ela vem vazia
const servidor = setupServer(
  http.get("*/v1/conhecimento/fontes", () => HttpResponse.json({ itens: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoAgente admin={admin} busca={{}} aoMudar={() => {}} />
    </QueryClientProvider>,
  );
}

// o Atendimento vem primeiro: o primeiro de cada controle repetido é dele
function primeiro<T>(lista: T[]): T {
  const item = lista[0];
  if (item === undefined) throw new Error("lista vazia");
  return item;
}
const instrucoes = async () => primeiro(await screen.findAllByLabelText("Instruções"));
const botao = (nome: string | RegExp) => primeiro(screen.getAllByRole("button", { name: nome }));
const escrever = (campo: HTMLElement, texto: string) =>
  fireEvent.change(campo, { target: { value: texto } });

const versao = (numero: number, status: VersaoAgente["status"], texto: string) => ({
  numero,
  status,
  instrucoes: texto,
  palavras: [],
  criadaEm: "2026-10-20T13:00:00Z",
  vetosPorTipo: [],
  ...(status !== "rascunho" && { publicadaEm: "2026-10-20T13:00:00Z", publicadaPor: "Ana" }),
});

// Atendimento com a 2 atendendo, a 1 substituída e um rascunho 3
function comHistorico(): EstadoDoPapel[] {
  const [atendimento, operador] = estadoInicial();
  if (atendimento === undefined || operador === undefined) throw new Error("estado sem papéis");
  const versoes = [
    versao(3, "rascunho", "Texto do rascunho em andamento."),
    versao(2, "publicada", "Texto da versão dois que atende."),
    versao(1, "superada", "Texto da versão um, antiga."),
  ];
  return [{ ...atendimento, versoes }, operador];
}

describe("Editor do agente", () => {
  it("salvar cria o rascunho e a versão publicada segue atendendo", async () => {
    let corpo: unknown;
    servidor.use(
      http.put("*/v1/agentes/:papel/rascunho", async ({ request }) => {
        corpo = await request.clone().json();
        return undefined;
      }),
      ...criarHandlersDoAgente({ latencia: 200 }),
    );
    montar(true);
    const campo = await instrucoes();
    expect(botao("Salvar rascunho").hasAttribute("disabled")).toBe(true);
    escrever(campo, "Atenda com cordialidade e peça o número do processo.");
    expect(screen.getByText("52 / 20.000")).toBeTruthy();
    expect(screen.getByText("Salve o rascunho antes de publicar.")).toBeTruthy();
    fireEvent.click(botao("Salvar rascunho"));
    expect(await screen.findByText("Salvando…")).toBeTruthy();
    expect(await screen.findByText("Rascunho da versão 2 ainda não publicado")).toBeTruthy();
    expect(screen.getAllByText(/Atende agora com a versão 1/)).toHaveLength(4);
    expect(corpo).toEqual({
      instrucoes: "Atenda com cordialidade e peça o número do processo.",
      palavras: [],
    });
  });

  it("texto fora da régua não salva, e o 400 do servidor aparece perto do botão", async () => {
    servidor.use(
      http.put("*/v1/agentes/:papel/rascunho", () =>
        HttpResponse.json(
          { status: 400, title: "instrucoes: de 10 a 20000 caracteres" },
          { status: 400 },
        ),
      ),
      ...criarHandlersDoAgente(),
    );
    montar(true);
    const campo = await instrucoes();
    escrever(campo, "curto");
    expect(screen.getByText("Escreva pelo menos 10 caracteres.")).toBeTruthy();
    expect(campo.getAttribute("aria-invalid")).toBe("true");
    expect(botao("Salvar rascunho").hasAttribute("disabled")).toBe(true);
    escrever(campo, "x".repeat(20_001));
    expect(screen.getByText("Passou do limite de 20.000 caracteres.")).toBeTruthy();
    escrever(campo, "Texto com tamanho certo.");
    fireEvent.click(botao("Salvar rascunho"));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Instruções: de 10 a 20000 caracteres",
    );
  });
});

describe("Publicar e palavras", () => {
  it("publicar bloqueado mostra o motivo do servidor e não deixa clicar", async () => {
    servidor.use(...criarHandlersDoAgente({ semCanal: true }));
    montar(true);
    await instrucoes();
    expect(screen.getAllByText("Não há rascunho para publicar")).toHaveLength(4);
    escrever(await instrucoes(), "Instruções novas para o atendimento.");
    fireEvent.click(botao("Salvar rascunho"));
    expect(await screen.findByText("Conecte um canal antes de publicar")).toBeTruthy();
    expect(botao("Publicar versão 2").hasAttribute("disabled")).toBe(true);
  });

  it("publicar liberado troca a versão que atende", async () => {
    servidor.use(...criarHandlersDoAgente({ latencia: 10 }));
    montar(true);
    escrever(await instrucoes(), "Instruções novas para o atendimento.");
    fireEvent.click(botao("Salvar rascunho"));
    fireEvent.click(await screen.findByRole("button", { name: "Publicar versão 2" }));
    expect(await screen.findByText("Publicando…")).toBeTruthy();
    expect(
      await screen.findByText(/Atende agora com a versão 2, .* por Pessoa de exemplo/),
    ).toBeTruthy();
    expect(screen.queryByText(/Rascunho da versão/)).toBeNull();
  });

  it("o 409 da conferência do servidor mostra o motivo perto do botão", async () => {
    servidor.use(
      http.post("*/v1/agentes/:papel/publicar", async () => {
        await delay(10);
        return HttpResponse.json(
          { status: 409, title: "Conecte um canal antes de publicar" },
          { status: 409 },
        );
      }),
      ...criarHandlersDoAgente({ papeis: comHistorico() }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Publicar versão 3" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Conecte um canal antes de publicar",
    );
    expect(screen.getByText("Rascunho da versão 3 ainda não publicado")).toBeTruthy();
  });

  it("palavras: as fixas não saem; as do escritório entram e saem e vão com o rascunho", async () => {
    let corpo: unknown;
    servidor.use(
      http.put("*/v1/agentes/:papel/rascunho", async ({ request }) => {
        corpo = await request.clone().json();
        return undefined;
      }),
      ...criarHandlersDoAgente(),
    );
    montar(true);
    const fixas = await screen.findByRole("list", { name: "Palavras fixas" });
    expect(within(fixas).getByText("audiência")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Remover audiência" })).toBeNull();
    const nova = screen.getByLabelText("Nova palavra");
    escrever(nova, "Audiencia!");
    fireEvent.click(botao("Acrescentar palavra"));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Essa já está entre as palavras fixas.",
    );
    escrever(nova, "divórcio");
    fireEvent.click(botao("Acrescentar palavra"));
    escrever(nova, "pensão");
    fireEvent.click(botao("Acrescentar palavra"));
    fireEvent.click(screen.getByRole("button", { name: "Remover pensão" }));
    expect(screen.getByText("1 de 20")).toBeTruthy();
    fireEvent.click(botao("Salvar rascunho"));
    expect(await screen.findByText("Rascunho da versão 2 ainda não publicado")).toBeTruthy();
    expect(corpo).toEqual({
      instrucoes: "Instruções de exemplo do atendimento (modo de exemplo).",
      palavras: ["divórcio"],
    });
  });
});

describe("Palavras como o servidor compara", () => {
  it("'boa-fé' e 'Boa fe' são a mesma palavra", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar(true);
    const nova = await screen.findByLabelText("Nova palavra");
    escrever(nova, "boa-fé");
    fireEvent.click(botao("Acrescentar palavra"));
    escrever(nova, "Boa fe");
    fireEvent.click(botao("Acrescentar palavra"));
    expect((await screen.findByRole("alert")).textContent).toBe("Essa palavra já está na lista.");
  });
});

describe("Histórico e atendente", () => {
  it("reverter avisa que descarta o rascunho e publica a versão escolhida", async () => {
    servidor.use(...criarHandlersDoAgente({ papeis: comHistorico(), latencia: 10 }));
    montar(true);
    fireEvent.click(
      primeiro(await screen.findAllByRole("button", { name: "Ver histórico de versões" })),
    );
    const versoes = await screen.findByRole("list", { name: "Versões" });
    expect(within(versoes).getAllByText("Publicada em 20/10/2026 10:00 por Ana")).toHaveLength(2);
    fireEvent.click(within(versoes).getByRole("button", { name: "Ver texto da versão 1" }));
    expect(within(versoes).getByText("Texto da versão um, antiga.")).toBeTruthy();
    expect(within(versoes).queryByRole("button", { name: "Voltar para a versão 2" })).toBeNull();
    fireEvent.click(within(versoes).getByRole("button", { name: "Voltar para a versão 1" }));
    expect(screen.getByText(/rascunho atual, se houver, será descartado/)).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Confirmar volta à versão 1" }));
    // o rascunho 3 foi descartado: a cópia da 1 ocupa o número seguinte e já atende
    expect(await screen.findByText(/Atende agora com a versão 3/)).toBeTruthy();
    expect(screen.queryByText(/Rascunho da versão/)).toBeNull();
    expect(await instrucoes()).toHaveProperty("value", "Texto da versão um, antiga.");
  });

  it("atendente vê instruções, palavras e histórico, sem editar nem reverter", async () => {
    servidor.use(...criarHandlersDoAgente({ papeis: comHistorico() }));
    montar(false);
    expect(await screen.findByText("Texto da versão dois que atende.")).toBeTruthy();
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(
      screen.queryByRole("button", { name: /Salvar|Publicar|Acrescentar|Remover/ }),
    ).toBeNull();
    expect(screen.queryByRole("region", { name: "Testar antes de publicar" })).toBeNull();
    fireEvent.click(primeiro(screen.getAllByRole("button", { name: "Ver histórico de versões" })));
    expect(await screen.findByText("Versão 1")).toBeTruthy();
    expect(screen.queryByRole("button", { name: /Voltar para a versão/ })).toBeNull();
  });
});
