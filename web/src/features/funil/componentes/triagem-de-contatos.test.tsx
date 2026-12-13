import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { ContatoParaTriar } from "../api/triagem";
import { TriagemDeContatos } from "./triagem-de-contatos";

const MARIA = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa1";
const SEM_NOME = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaa2";
const CONVERSA = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbb1";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function contatos(): ContatoParaTriar[] {
  return [
    {
      contatoId: MARIA,
      conversaId: CONVERSA,
      nome: "Maria Exemplo",
      telefone: "5500000000001",
      mensagens: 3,
      ultimaEm: new Date(Date.now() - 5 * 60_000).toISOString(),
      texto: "Quero saber da aposentadoria",
      palpite: "novo_caso",
    },
    {
      contatoId: SEM_NOME,
      conversaId: CONVERSA,
      nome: "",
      telefone: "5500000000002",
      mensagens: 1,
      ultimaEm: new Date().toISOString(),
      texto: "",
    },
  ];
}

function fila(total = 2) {
  return http.get("*/v1/funil/triagem", () => HttpResponse.json({ itens: contatos(), total }));
}

function montar() {
  const aoVer = vi.fn();
  const aoAvisar = vi.fn();
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TriagemDeContatos aoVerConversa={aoVer} aoAvisar={aoAvisar} />
    </QueryClientProvider>,
  );
  return { aoVer, aoAvisar };
}

async function abrir(total: string) {
  fireEvent.click(await screen.findByRole("button", { name: new RegExp(total) }));
}

describe("triagem de contatos", () => {
  it("mostra carregando e depois só a contagem, fechada", async () => {
    servidor.use(fila());
    montar();
    expect(screen.getByRole("status").textContent).toContain("Carregando a triagem");
    expect(await screen.findByText("2 contatos esperando triagem")).toBeTruthy();
    expect(screen.queryByText("Maria Exemplo")).toBeNull();
  });

  it("aberta lista última mensagem, sem texto e o palpite", async () => {
    servidor.use(fila());
    montar();
    await abrir("2 contatos");
    expect(screen.getByText("Maria Exemplo")).toBeTruthy();
    expect(screen.getByText("Quero saber da aposentadoria")).toBeTruthy();
    expect(screen.getByText("parece caso novo")).toBeTruthy();
    expect(screen.getByText("5500000000002")).toBeTruthy();
    expect(screen.getByText("Sem texto — só arquivo ou áudio")).toBeTruthy();
  });

  it("vazio diz que ninguém espera", async () => {
    servidor.use(http.get("*/v1/funil/triagem", () => HttpResponse.json({ itens: [], total: 0 })));
    montar();
    await abrir("0 contatos");
    expect(screen.getByText("Ninguém esperando triagem.")).toBeTruthy();
  });

  it("erro oferece tentar de novo", async () => {
    let falhar = true;
    servidor.use(
      http.get("*/v1/funil/triagem", () =>
        falhar
          ? HttpResponse.json({ title: "x" }, { status: 500 })
          : HttpResponse.json({ itens: [], total: 0 }),
      ),
    );
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("carregar a triagem");
    falhar = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("0 contatos esperando triagem")).toBeTruthy();
  });
});

describe("decidir na triagem", () => {
  it("É lead grava a decisão e avisa", async () => {
    const corpos: unknown[] = [];
    servidor.use(
      fila(),
      http.post("*/v1/contatos/:id/triagem", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ contatoId: MARIA, triagem: "lead", etapaId: CONVERSA });
      }),
    );
    const { aoAvisar } = montar();
    await abrir("2 contatos");
    fireEvent.click(screen.getAllByRole("button", { name: "É lead" })[0]!);
    await waitFor(() =>
      expect(aoAvisar).toHaveBeenCalledWith({ tipo: "ok", texto: "Maria Exemplo entrou no funil" }),
    );
    expect(corpos).toEqual([{ decisao: "lead" }]);
  });

  it("decisão já tomada não finge sucesso", async () => {
    servidor.use(
      fila(),
      http.post("*/v1/contatos/:id/triagem", () =>
        HttpResponse.json({ contatoId: MARIA, triagem: "lead", etapaId: CONVERSA }),
      ),
    );
    const { aoAvisar } = montar();
    await abrir("2 contatos");
    fireEvent.click(screen.getAllByRole("button", { name: "Não é lead" })[0]!);
    await waitFor(() =>
      expect(aoAvisar).toHaveBeenCalledWith({
        tipo: "erro",
        texto: "Maria Exemplo já tinha sido classificado e continua como estava",
      }),
    );
  });

  it("ver conversa e paginação de 50", async () => {
    const paginas: (string | null)[] = [];
    servidor.use(
      http.get("*/v1/funil/triagem", ({ request }) => {
        paginas.push(new URL(request.url).searchParams.get("pagina"));
        return HttpResponse.json({ itens: contatos(), total: 60 });
      }),
    );
    const { aoVer } = montar();
    await abrir("60 contatos");
    fireEvent.click(screen.getByRole("button", { name: "Ver conversa de Maria Exemplo" }));
    expect(aoVer).toHaveBeenCalledWith(CONVERSA);
    expect(screen.getByText("1 de 2")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Próxima" }));
    await waitFor(() => expect(paginas).toContain("2"));
  });

  it("volta para a página que existe quando a fila encolhe", async () => {
    const paginas: (string | null)[] = [];
    let total = 51;
    servidor.use(
      http.get("*/v1/funil/triagem", ({ request }) => {
        const pagina = new URL(request.url).searchParams.get("pagina");
        paginas.push(pagina);
        const itens = pagina === "2" && total <= 50 ? [] : contatos();
        return HttpResponse.json({ itens, total });
      }),
      http.post("*/v1/contatos/:id/triagem", () => {
        total = 50;
        return HttpResponse.json({ contatoId: MARIA, triagem: "lead", etapaId: CONVERSA });
      }),
    );
    montar();
    await abrir("51 contatos");
    fireEvent.click(screen.getByRole("button", { name: "Próxima" }));
    expect(await screen.findByText("2 de 2")).toBeTruthy();
    fireEvent.click(screen.getAllByRole("button", { name: "É lead" })[0]!);
    expect(await screen.findByText("50 contatos esperando triagem")).toBeTruthy();
    await waitFor(() => expect(paginas.at(-1)).toBe("1"));
    expect(await screen.findByText("Maria Exemplo")).toBeTruthy();
  });
});

describe("não é lead no cartão", () => {
  it("o menu do cartão manda nao_lead e avisa sem desfazer", async () => {
    const { TelaDoFunil } = await import("./tela-do-funil");
    const etapa = {
      id: CONVERSA,
      chave: "lead_novo",
      rotulo: "Lead novo",
      descricao: "",
      ordem: 0,
      ativa: true,
      propria: false,
    };
    const cartao = {
      contatoId: MARIA,
      nome: "Maria Exemplo",
      telefone: "1",
      etapaId: CONVERSA,
      etapaDesde: new Date().toISOString(),
    };
    const corpos: unknown[] = [];
    servidor.use(
      http.get("*/v1/funil/triagem", () => HttpResponse.json({ itens: [], total: 0 })),
      http.get("*/v1/funil", () =>
        HttpResponse.json({ colunas: [{ etapa, total: 1, cartoes: [cartao] }], perdidos: [] }),
      ),
      http.post("*/v1/contatos/:id/triagem", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ contatoId: MARIA, triagem: "nao_lead" });
      }),
    );
    const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
    render(
      <QueryClientProvider client={queryClient}>
        <TelaDoFunil
          aoVerConversa={vi.fn()}
          template={() => null}
          ligacoes={() => null}
          reunioes={() => null}
        />
      </QueryClientProvider>,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Ações de Maria Exemplo" }));
    fireEvent.click(screen.getByRole("menuitem", { name: "Não é lead" }));
    expect(
      await screen.findByText("Maria Exemplo saiu do funil — a conversa continua no WhatsApp"),
    ).toBeTruthy();
    expect(corpos).toEqual([{ decisao: "nao_lead" }]);
    expect(screen.queryByRole("button", { name: "Desfazer" })).toBeNull();
  });
});
