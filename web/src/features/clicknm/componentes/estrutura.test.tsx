import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { ESPACO, PASTA, espaco } from "../teste/dados";
import { semTempo } from "../teste/tempo";
import { TelaDoClickNM } from "./tela-do-clicknm";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const arvore = http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] }));

function montar(handlers: RequestHandler[]) {
  servidor.use(...handlers, ...semTempo);
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDoClickNM
        aberto={undefined}
        visId={undefined}
        tarefaId={undefined}
        podeConfigurar
        linkDe={() => ""}
        aoAbrir={vi.fn()}
        aoTrocarVis={vi.fn()}
        aoAbrirTarefa={vi.fn()}
        aoIrParaTarefa={vi.fn()}
      />
    </QueryClientProvider>,
  );
}

async function abrirMenu(nome: string) {
  fireEvent.click(await screen.findByRole("button", { name: `Mais ações de ${nome}` }));
  return screen.getByRole("dialog", { name: `Ações de ${nome}` });
}

const funcoes = (sprints: boolean, estimativa: boolean) => [
  {
    chave: "estimativa",
    nome: "Estimativa",
    ligada: estimativa,
    herdada: !estimativa,
    dependeDe: [],
  },
  { chave: "sprints", nome: "Sprints", ligada: sprints, herdada: false, dependeDe: ["estimativa"] },
];

describe("funções do nó", () => {
  it("ligar Sprints avisa que liga a Estimativa junto e mostra o que a API mudou", async () => {
    const corpos: unknown[] = [];
    montar([
      arvore,
      http.get("*/v1/clicknm/pastas/:id/funcoes", () =>
        HttpResponse.json({ funcoes: funcoes(false, false) }),
      ),
      http.put("*/v1/clicknm/pastas/:id/funcoes", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ funcoes: funcoes(true, true), ligouTambem: ["estimativa"] });
      }),
    ]);
    fireEvent.click(
      within(await abrirMenu("Pasta exemplo")).getByRole("button", { name: "Funções" }),
    );
    expect(await screen.findByRole("tab", { name: "Funções", selected: true })).toBeTruthy();
    expect(await screen.findAllByText("Vem do espaço")).toHaveLength(1);
    expect(screen.getByText("Própria")).toBeTruthy();
    fireEvent.click(screen.getByRole("switch", { name: "Sprints" }));
    expect(screen.getByText("Ligar Sprints liga também: Estimativa.")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Ligar Sprints e Estimativa" }));
    expect(await screen.findByText("Ligou também: Estimativa.")).toBeTruthy();
    expect(corpos).toEqual([{ sprints: true }]);
  });
});

describe("menu do nó", () => {
  it("apagar com conteúdo mostra a contagem e só apaga tudo com confirmar", async () => {
    const urls: string[] = [];
    montar([
      arvore,
      http.delete("*/v1/clicknm/pastas/:id", ({ request }) => {
        urls.push(new URL(request.url).search);
        if (urls.length === 1) {
          return HttpResponse.json(
            { title: "Tem conteúdo", pastas: 0, listas: 1, tarefas: 3 },
            { status: 409 },
          );
        }
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    const menu = await abrirMenu("Pasta exemplo");
    fireEvent.click(within(menu).getByRole("button", { name: "Apagar" }));
    fireEvent.click(within(menu).getByRole("button", { name: "Apagar Pasta exemplo" }));
    expect(await within(menu).findByText(/há 0 pastas, 1 lista, 3 tarefas/)).toBeTruthy();
    fireEvent.click(within(menu).getByRole("button", { name: "Apagar com o conteúdo" }));
    await vi.waitFor(() => expect(urls).toEqual(["", "?confirmar=true"]));
  });

  it("o espaço padrão não apaga e diz por quê", async () => {
    montar([
      arvore,
      http.delete("*/v1/clicknm/espacos/:id", () =>
        HttpResponse.json({ title: "O espaço padrão não pode ser apagado" }, { status: 422 }),
      ),
    ]);
    const menu = await abrirMenu("Equipe");
    fireEvent.click(within(menu).getByRole("button", { name: "Apagar" }));
    fireEvent.click(within(menu).getByRole("button", { name: "Apagar Equipe" }));
    expect(await within(menu).findByText("O espaço padrão não pode ser apagado")).toBeTruthy();
  });

  it("duplicar manda o copiar tarefas e arquivar usa a rota do nó", async () => {
    const pedidos: string[] = [];
    montar([
      arvore,
      http.post("*/v1/clicknm/pastas/:id/duplicar", async ({ request }) => {
        pedidos.push(JSON.stringify(await request.json()));
        return HttpResponse.json(espaco().pastas[0], { status: 201 });
      }),
      http.put("*/v1/clicknm/pastas/:id/arquivar", ({ params }) => {
        pedidos.push(`arquivar ${String(params.id)}`);
        return HttpResponse.json({ id: PASTA, arquivadoEm: "2026-11-08T12:00:00Z" });
      }),
    ]);
    let menu = await abrirMenu("Pasta exemplo");
    fireEvent.click(within(menu).getByRole("button", { name: "Duplicar" }));
    fireEvent.click(within(menu).getByLabelText("Copiar as tarefas"));
    fireEvent.click(within(menu).getByRole("button", { name: "Duplicar pasta" }));
    await vi.waitFor(() => expect(screen.queryByRole("dialog")).toBeNull());
    menu = await abrirMenu("Pasta exemplo");
    fireEvent.click(within(menu).getByRole("button", { name: "Arquivar" }));
    await vi.waitFor(() => expect(pedidos).toEqual(['{"comTarefas":true}', `arquivar ${PASTA}`]));
  });
});

describe("árvore com arquivados", () => {
  it("só pede os arquivados quando a pessoa marca, e marca o nó", async () => {
    const pedidos: string[] = [];
    montar([
      http.get("*/v1/clicknm/arvore", ({ request }) => {
        const search = new URL(request.url).search;
        pedidos.push(search);
        const arquivadoEm = search === "" ? null : "2026-11-01T12:00:00Z";
        return HttpResponse.json({ espacos: [espaco({ arquivadoEm })] });
      }),
    ]);
    fireEvent.click(await screen.findByRole("checkbox", { name: "Mostrar arquivados" }));
    expect(await screen.findByText("Arquivado")).toBeTruthy();
    expect(pedidos).toEqual(["", "?incluirArquivados=true"]);
  });
});

describe("lixeira", () => {
  it("lista o que foi apagado com o prazo e restaura pela rota certa", async () => {
    const restaurados: string[] = [];
    const item = (tipo: string, id: string, nome: string, diasRestantes: number) => ({
      tipo,
      id,
      nome,
      apagadoEm: "2026-11-01T15:00:00Z",
      diasRestantes,
    });
    montar([
      arvore,
      http.get("*/v1/clicknm/lixeira", () =>
        HttpResponse.json({
          itens: [
            item("pasta", PASTA, "Pasta velha", 23),
            item("campo", ESPACO, "Valor da causa", 0),
          ],
        }),
      ),
      http.post("*/v1/clicknm/:tipo/:id/restaurar", ({ params }) => {
        restaurados.push(String(params.tipo));
        return HttpResponse.json({ id: String(params.id) });
      }),
    ]);
    fireEvent.click(await screen.findByRole("button", { name: "Lixeira" }));
    expect(await screen.findByText("restam 23 dias")).toBeTruthy();
    expect(screen.getByText("apaga hoje")).toBeTruthy();
    expect(screen.getAllByText("Apagado em 01/11/2026")).toHaveLength(2);
    fireEvent.click(screen.getByRole("button", { name: "Restaurar Pasta velha" }));
    fireEvent.click(screen.getByRole("button", { name: "Restaurar Valor da causa" }));
    await vi.waitFor(() => expect(restaurados.sort()).toEqual(["campos", "pastas"]));
  });

  it("vazia diz isso", async () => {
    montar([arvore, http.get("*/v1/clicknm/lixeira", () => HttpResponse.json({ itens: [] }))]);
    fireEvent.click(await screen.findByRole("button", { name: "Lixeira" }));
    expect(await screen.findByText("A lixeira está vazia.")).toBeTruthy();
  });
});

describe("criar de um template", () => {
  it("a lista nova leva o modeloEstruturaId escolhido", async () => {
    const corpos: unknown[] = [];
    montar([
      arvore,
      http.get("*/v1/clicknm/modelos-estrutura", () =>
        HttpResponse.json({
          itens: [
            { id: PASTA, nome: "Contencioso", tipo: "lista", criadoEm: "2026-11-01T12:00:00Z" },
          ],
        }),
      ),
      http.post("*/v1/clicknm/listas", async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(espaco().listas[0], { status: 201 });
      }),
    ]);
    const espacoNaBarra = await screen.findByRole("region", { name: "Equipe" });
    const criar = within(espacoNaBarra)
      .getAllByRole("button", { name: /Criar lista/ })
      .at(-1);
    if (criar === undefined) throw new Error("sem o botão de criar lista do espaço");
    fireEvent.click(criar);
    const template = await screen.findByRole("combobox", { name: "Começar de um template" });
    await within(template).findByRole("option", { name: "Contencioso" });
    fireEvent.change(template, { target: { value: PASTA } });
    fireEvent.change(screen.getByRole("textbox", { name: "Nome" }), {
      target: { value: "Prazos" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Criar lista" }));
    await vi.waitFor(() =>
      expect(corpos[0]).toMatchObject({
        nome: "Prazos",
        espacoId: ESPACO,
        modeloEstruturaId: PASTA,
      }),
    );
  });
});
