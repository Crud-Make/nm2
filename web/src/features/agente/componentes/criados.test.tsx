import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { BuscaDoAgente } from "../busca";
import { estadoInicial } from "../mocks/estado";
import { criarHandlersDoAgente } from "../mocks/handlers";
import { TelaDoAgente } from "./tela-do-agente";

const TRABALHISTA = "0199a1f0-0000-7000-8000-0000000000b1";
const NUMERO = "00000000-0000-4000-8000-0000000000a1";

const servidor = setupServer(
  http.get("*/v1/conhecimento/fontes", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/agentes/:papel/fontes-conhecimento", () => HttpResponse.json({ fonteIds: [] })),
  http.get("*/v1/whatsapp/numeros", () =>
    HttpResponse.json({ itens: [{ id: NUMERO, numeroExibido: "+55 11 90000-0001" }] }),
  ),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar(busca: BuscaDoAgente = {}, admin = true) {
  const aoMudar = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoAgente admin={admin} busca={busca} aoMudar={aoMudar} />
    </QueryClientProvider>,
  );
  return aoMudar;
}

const lista = () => screen.findByRole("list", { name: "Agentes criados" });
const botao = (nome: string) => screen.getByRole("button", { name: nome }) as HTMLButtonElement;
const escrever = (rotulo: string, valor: string) =>
  fireEvent.change(screen.getByLabelText(rotulo), { target: { value: valor } });

function preencherNovo(nome: string) {
  escrever("Nome", nome);
  escrever("Do que ele trata", "Cobrança de honorários atrasados");
  ["Quero pagar o boleto", "Perdi o boleto", "Posso parcelar?"].forEach((texto, i) =>
    escrever(`Exemplo ${i + 1}`, texto),
  );
}

describe("Agentes criados na lista", () => {
  it("lista os criados abaixo dos papéis, sem escrever IA", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    const itens = within(await lista()).getAllByRole("listitem");
    expect(itens.map((i) => i.querySelector("p")?.textContent)).toEqual(["Trabalhista", "Locação"]);
    expect(document.body.textContent).not.toMatch(/\bIA\b/);
  });

  it("sem criado, diz que não há; atendente não vê Novo agente", async () => {
    servidor.use(...criarHandlersDoAgente({ papeis: estadoInicial() }));
    montar({}, false);
    expect(await screen.findByText("Nenhum agente criado ainda.")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Novo agente" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Duplicar" })).toBeNull();
  });

  it("novo agente: só cria com o cadastro completo e abre o criado", async () => {
    servidor.use(...criarHandlersDoAgente({ papeis: estadoInicial() }));
    const aoMudar = montar();
    await screen.findByText("Nenhum agente criado ainda.");
    fireEvent.click(botao("Novo agente"));
    expect(botao("Criar agente").disabled).toBe(true);
    expect(screen.getByText("Dê um nome ao agente.")).toBeTruthy();
    preencherNovo("Cobrança");
    expect(botao("Criar agente").disabled).toBe(false);
    fireEvent.click(botao("Acrescentar exemplo"));
    expect(botao("Criar agente").disabled).toBe(true);
    fireEvent.click(botao("Remover exemplo 4"));
    fireEvent.click(botao("Criar agente"));
    await waitFor(() => expect(aoMudar).toHaveBeenCalledWith({ agente: expect.any(String) }));
  });

  it("nome repetido: mostra o motivo do servidor perto do formulário", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    await lista();
    fireEvent.click(botao("Novo agente"));
    preencherNovo("trabalhista");
    fireEvent.click(botao("Criar agente"));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Já existe um agente com esse nome",
    );
  });

  it("limite de 20: o 409 do servidor aparece como veio", async () => {
    servidor.use(
      http.post("*/v1/agentes", () =>
        HttpResponse.json({ status: 409, title: "Limite de 20 agentes" }, { status: 409 }),
      ),
      ...criarHandlersDoAgente(),
    );
    montar();
    await lista();
    fireEvent.click(botao("Novo agente"));
    preencherNovo("Cobrança");
    fireEvent.click(botao("Criar agente"));
    expect((await screen.findByRole("alert")).textContent).toBe("Limite de 20 agentes");
  });

  it("duplicar acrescenta a cópia na lista", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    fireEvent.click(within(await lista()).getAllByRole("button", { name: "Duplicar" })[0]!);
    expect(await screen.findByText("Cópia de Trabalhista")).toBeTruthy();
  });

  it("arquivar pede confirmação e recolhe o agente no fim", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar();
    fireEvent.click(within(await lista()).getAllByRole("button", { name: "Arquivar" })[0]!);
    expect(screen.getByText(/voltam ao Atendimento automático/)).toBeTruthy();
    fireEvent.click(botao("Arquivar Trabalhista"));
    expect(await screen.findByText("Arquivados (1)")).toBeTruthy();
    expect(within(await lista()).queryByText("Trabalhista")).toBeNull();
  });
});

describe("Página do agente criado", () => {
  it("mostra exemplos e instruções; edita o cadastro", async () => {
    servidor.use(...criarHandlersDoAgente());
    montar({ agente: TRABALHISTA });
    expect(await screen.findByText("Exemplo 1 de Trabalhista")).toBeTruthy();
    expect(screen.getByRole("switch", { name: "Trabalhista" })).toBeTruthy();
    expect(screen.getByText("Testar antes de publicar")).toBeTruthy();
    fireEvent.click(botao("Editar cadastro"));
    escrever("Nome", "Trabalhista e INSS");
    fireEvent.click(botao("Salvar cadastro"));
    expect(await screen.findByRole("switch", { name: "Trabalhista e INSS" })).toBeTruthy();
  });

  it("onde atende: escolhe um número e salva", async () => {
    let corpo: unknown;
    servidor.use(
      http.put("*/v1/agentes/:papel/numeros", async ({ request }) => {
        corpo = await request.json();
        return HttpResponse.json({ status: 500 }, { status: 500 });
      }),
      ...criarHandlersDoAgente(),
    );
    montar({ agente: TRABALHISTA });
    fireEvent.click(await screen.findByLabelText("Só onde eu escolher"));
    fireEvent.click(screen.getByLabelText("+55 11 90000-0001"));
    fireEvent.click(botao("Salvar onde atende"));
    expect((await screen.findByRole("alert")).textContent).toContain("Não foi possível salvar");
    expect(corpo).toEqual({ todos: false, numeros: [NUMERO], instagram: true });
  });

  it("agente arquivado ou inexistente: diz e volta para a lista", async () => {
    servidor.use(...criarHandlersDoAgente({ papeis: estadoInicial() }));
    const aoMudar = montar({ agente: TRABALHISTA });
    expect(await screen.findByText(/não existe mais ou foi arquivado/)).toBeTruthy();
    fireEvent.click(botao("Voltar para todos os agentes"));
    expect(aoMudar).toHaveBeenCalledWith({ agente: undefined });
  });
});
