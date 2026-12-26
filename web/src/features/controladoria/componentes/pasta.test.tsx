import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type HttpHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { Pasta } from "../api/pasta";
import { abaDaBusca } from "./mais-detalhes";
import { TelaDaPasta } from "./tela-da-pasta";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-4000-8000-000000000101";
const CONTATO = "00000000-0000-4000-8000-000000000201";

function exemplo(extra: Partial<Pasta> = {}): Pasta {
  return {
    id: ID,
    nome: "Cliente Exemplo",
    area: "previdenciario",
    status: "falta_documento",
    urgencia: "normal",
    contatos: [],
    criadoEm: "2026-10-01T12:00:00Z",
    atualizadoEm: "2026-10-01T12:00:00Z",
    ...extra,
  };
}

// a Visão 360º abre junto e lê barema, anexos e tarefas da pasta
const daVisao = [
  http.get("*/v1/clientes/:id/barema", () =>
    HttpResponse.json({ recebidos: 0, total: 0, itens: [] }),
  ),
  http.get("*/v1/clientes/:id/anexos", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/tarefas", () => HttpResponse.json({ itens: [], total: 0 })),
  http.get("*/v1/processos", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/audiencias", () =>
    HttpResponse.json({ itens: [], total: 0, pagina: 1, porPagina: 20 }),
  ),
  http.get("*/v1/documentos-producao", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/listas/:tipo", () => HttpResponse.json([])),
  http.get("*/v1/usuarios", () => HttpResponse.json({ itens: [] })),
];

const abrirDetalhes = async () => {
  await screen.findByRole("tablist");
};

function montar(handlers: HttpHandler[], aba?: string) {
  servidor.use(...handlers, ...daVisao);
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDaPasta
        admin={false}
        gestor={false}
        caco={() => null}
        id={ID}
        aba={aba}
        ligacoes={() => null}
        minutas={({ contatoId }) => <p>minutas de {contatoId}</p>}
        escanear={() => null}
        conversa={<p>conversa da equipe</p>}
        aoVoltar={() => undefined}
        aoAbrirProcesso={() => undefined}
        aoAbrirAudiencia={() => undefined}
        aoAbrirConversa={() => undefined}
      />
    </QueryClientProvider>,
  );
}

const verPasta = (pasta: Pasta) =>
  http.get("*/v1/clientes/:id", () => HttpResponse.json(pasta));

describe("pasta do cliente", () => {
  it("mostra o nome no título e as abas fechadas em Mais detalhes (spec 074, cenário 6)", async () => {
    montar([verPasta(exemplo())]);
    const nome = await screen.findByLabelText("Nome do cliente");
    expect((nome as HTMLInputElement).value).toBe("Cliente Exemplo");
    expect(screen.getByText("conversa da equipe")).toBeTruthy();
    await abrirDetalhes();
    const abas = screen.getAllByRole("tab").map((a) => a.textContent);
    expect(abas).toEqual([
      "Barema",
      "Dados pessoais",
      "Processos",
      "Agenda",
      "Tarefas",
      "Produção Jurídica",
      "Financeiro",
      "WhatsApp",
      "MinutoNM",
      "Pendências",
      "Histórico",
    ]);
    // fechado até a pessoa escolher a aba (Thiago, 14/12)
    expect(screen.queryByRole("tabpanel")).toBeNull();
    fireEvent.click(screen.getByRole("tab", { name: "Agenda" }));
    expect(await screen.findByText("Nenhuma audiência marcada.")).toBeTruthy();
  });

  it("404 mostra pasta não encontrada", async () => {
    montar([
      http.get("*/v1/clientes/:id", () =>
        HttpResponse.json(
          { status: 404, title: "não encontrado" },
          { status: 404 },
        ),
      ),
    ]);
    expect(await screen.findByText("Pasta não encontrada")).toBeTruthy();
  });

  it("a aba MinutoNM mostra as minutas de cada contato ligado, vindas da rota", async () => {
    montar([
      verPasta(
        exemplo({
          contatos: [{ id: CONTATO, nome: "Maria", canal: "whatsapp" }],
        }),
      ),
    ]);
    await abrirDetalhes();
    fireEvent.click(screen.getByRole("tab", { name: "MinutoNM" }));
    expect(screen.getByText(`minutas de ${CONTATO}`)).toBeTruthy();
  });

  it("a aba MinutoNM sem contato ligado diz o que fazer", async () => {
    montar([verPasta(exemplo())]);
    await abrirDetalhes();
    fireEvent.click(screen.getByRole("tab", { name: "MinutoNM" }));
    expect(screen.getByText("Nenhum contato ligado")).toBeTruthy();
  });
});

describe("gravação da pasta", () => {
  it("grava ao sair do campo e não grava nome vazio", async () => {
    const corpos: unknown[] = [];
    montar([
      verPasta(exemplo()),
      http.patch("*/v1/clientes/:id", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(exemplo({ profissao: "Pedreiro" }));
      }),
    ]);
    await abrirDetalhes();
    fireEvent.click(screen.getByRole("tab", { name: "Dados pessoais" }));
    const nome = screen.getByLabelText("Nome completo");
    fireEvent.change(nome, { target: { value: "  " } });
    fireEvent.blur(nome);
    expect(screen.getByText("O nome não pode ficar vazio")).toBeTruthy();
    const profissao = screen.getByLabelText("Profissão");
    fireEvent.change(profissao, { target: { value: "Pedreiro" } });
    fireEvent.blur(profissao);
    await waitFor(() => expect(corpos).toEqual([{ profissao: "Pedreiro" }]));
  });

  it("422 deixa o texto no campo e mostra o erro em português", async () => {
    montar([
      verPasta(exemplo()),
      http.patch("*/v1/clientes/:id", () =>
        HttpResponse.json(
          { status: 422, title: "CPF/CNPJ inválido" },
          { status: 422 },
        ),
      ),
    ]);
    await abrirDetalhes();
    fireEvent.click(screen.getByRole("tab", { name: "Dados pessoais" }));
    const cpf = screen.getByLabelText("CPF/CNPJ");
    fireEvent.change(cpf, { target: { value: "12345678900" } });
    fireEvent.blur(cpf);
    expect(
      await screen.findByText("Não salvou: CPF/CNPJ inválido"),
    ).toBeTruthy();
    expect((cpf as HTMLInputElement).value).toBe("12345678900");
  });

  it("contato já em outra pasta mostra o aviso do 409", async () => {
    montar([
      verPasta(exemplo()),
      http.get("*/v1/contatos", () =>
        HttpResponse.json({
          itens: [{ id: CONTATO, nome: "Maria", canal: "whatsapp" }],
        }),
      ),
      http.put("*/v1/clientes/:id/contatos/:contatoId", () =>
        HttpResponse.json({ status: 409, title: "conflito" }, { status: 409 }),
      ),
    ]);
    await abrirDetalhes();
    fireEvent.click(screen.getByRole("tab", { name: "Dados pessoais" }));
    fireEvent.change(screen.getByLabelText("Buscar contato para ligar"), {
      target: { value: "Mar" },
    });
    fireEvent.click(await screen.findByRole("button", { name: /Maria/ }));
    expect(
      await screen.findByText("Este contato já está em outra pasta"),
    ).toBeTruthy();
  });

  it("trocar o status pela bolinha manda o PATCH", async () => {
    const corpos: unknown[] = [];
    montar([
      verPasta(exemplo()),
      http.patch("*/v1/clientes/:id", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(exemplo({ status: "concluido" }));
      }),
    ]);
    fireEvent.click(
      await screen.findByRole("button", { name: /Trocar status/ }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Concluído" }));
    await waitFor(() => expect(corpos).toEqual([{ status: "concluido" }]));
  });
});

describe("pasta aberta pelo painel (spec 096)", () => {
  it("?aba=barema abre a pasta já no barema e rola até as abas", async () => {
    const rolar = vi.fn();
    Element.prototype.scrollIntoView = rolar;
    montar([verPasta(exemplo())], "barema");
    const aba = await screen.findByRole("tab", { name: "Barema" });
    expect(aba.getAttribute("aria-selected")).toBe("true");
    expect(screen.getByRole("tabpanel", { name: "Barema" })).toBeTruthy();
    expect(rolar).toHaveBeenCalled();
    expect(abaDaBusca("pendencias")).toBe("Pendências");
    expect(abaDaBusca("producao-juridica")).toBe("Produção Jurídica");
    expect(abaDaBusca("qualquer")).toBeNull();
  });
});
