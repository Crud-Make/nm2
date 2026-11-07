import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { A_FAZER, LISTA, PESSOA, TAREFA, TAREFA_2, espaco, tarefa } from "../../teste/dados";
import { VIS_QUADRO, apoio, consulta, grupo, vis, visualizacoes } from "../../teste/visualizacao";
import { PaginaDoNo } from "./pagina-do-no";

type PropsDaPagina = Parameters<typeof PaginaDoNo>[0];

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const base = [
  http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [espaco()] })),
  http.get("*/v1/eu", () =>
    HttpResponse.json({ id: PESSOA, nome: "Pessoa exemplo", email: "a@b.c", papel: "atendente" }),
  ),
  ...apoio,
];
const umaTarefa = [grupo(A_FAZER, "A fazer", [tarefa(TAREFA, "Protocolar petição", A_FAZER)])];

function montar(handlers: RequestHandler[], extra?: Partial<PropsDaPagina>) {
  servidor.use(...handlers, ...base);
  const aoTrocarVis = vi.fn();
  const aoCriarEmTodas = vi.fn();
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PaginaDoNo
        dono={{ tipo: "lista", id: LISTA }}
        titulo="Entrada"
        visId={undefined}
        tarefaAberta={undefined}
        linkDe={(id) => `/clicknm/listas/${LISTA}?vis=${id}`}
        aoTrocarVis={aoTrocarVis}
        aoCriarEmTodas={aoCriarEmTodas}
        aoAbrirTarefa={vi.fn()}
        {...extra}
      />
    </QueryClientProvider>,
  );
  return { aoTrocarVis, aoCriarEmTodas };
}

// guarda o corpo de cada pedido e responde sempre o mesmo
function corposDe(rota: string, metodo: "patch" | "post" | "put", resposta: object) {
  const corpos: unknown[] = [];
  const h = http[metodo](rota, async ({ request }) => {
    corpos.push(await request.json());
    return HttpResponse.json(resposta);
  });
  return { corpos, h };
}

describe("barra de visualizações", () => {
  it("fixadas primeiro; trocar de aba muda o ?vis=; quem não edita só copia o link", async () => {
    const quadro = vis({
      id: VIS_QUADRO,
      tipo: "quadro",
      nome: "Quadro",
      padrao: false,
      fixada: true,
    });
    const lista = vis({ podeEditar: false });
    const { aoTrocarVis } = montar([visualizacoes([lista, quadro]), consulta(umaTarefa)]);
    const abas = await screen.findAllByRole("tab");
    expect(abas.map((a) => a.textContent)).toEqual(["QuadroQuadro", "ListaLista"]);
    expect(screen.getByRole("tab", { name: /^Lista/ }).getAttribute("aria-selected")).toBe("true");
    fireEvent.click(abas[0]!);
    expect(aoTrocarVis).toHaveBeenCalledWith(VIS_QUADRO);
    fireEvent.click(screen.getByRole("button", { name: "Opções" }));
    const menu = screen.getByRole("dialog", { name: "Opções de Lista" });
    expect(within(menu).getByRole("button", { name: "Copiar link" })).toBeTruthy();
    expect(within(menu).queryByRole("button", { name: /Apagar/ })).toBeNull();
    expect(within(menu).queryByRole("button", { name: "Fixar" })).toBeNull();
  });

  it("apagar a padrão mostra o motivo do 422 perto", async () => {
    const apagar = http.delete("*/v1/clicknm/visualizacoes/:id", () =>
      HttpResponse.json(
        { title: "A visualização padrão não se apaga; marque outra como padrão antes" },
        { status: 422 },
      ),
    );
    montar([visualizacoes(), consulta(umaTarefa), apagar]);
    fireEvent.click(await screen.findByRole("button", { name: "Opções" }));
    fireEvent.click(screen.getByRole("button", { name: "Apagar visualização" }));
    fireEvent.click(screen.getByRole("button", { name: 'Confirmar: apagar "Lista"' }));
    expect(await screen.findByText(/marque outra como padrão antes/)).toBeTruthy();
  });

  it("cria um Quadro e abre a aba nova", async () => {
    const { corpos, h } = corposDe("*/v1/clicknm/visualizacoes", "post", vis({ id: VIS_QUADRO }));
    const { aoTrocarVis } = montar([visualizacoes(), consulta(umaTarefa), h]);
    fireEvent.click(await screen.findByRole("button", { name: "+ Visualização" }));
    fireEvent.click(screen.getByRole("radio", { name: "Quadro" }));
    fireEvent.click(screen.getByRole("button", { name: "Criar visualização" }));
    await waitFor(() => expect(aoTrocarVis).toHaveBeenCalledWith(VIS_QUADRO));
    expect(corpos).toEqual([
      { tipo: "quadro", nome: "Quadro", dono: { tipo: "lista", id: LISTA } },
    ]);
  });
});

describe("+ Visualização fora da lista", () => {
  it("o nó sem nenhuma mostra o vazio e ainda oferece o + Visualização", async () => {
    const { corpos, h } = corposDe("*/v1/clicknm/visualizacoes", "post", vis({ id: VIS_QUADRO }));
    const dono = { tipo: "espaco", id: LISTA } as const;
    const { aoTrocarVis } = montar([visualizacoes([]), h], { dono });
    expect(await screen.findByText("Nenhuma visualização aqui ainda")).toBeTruthy();
    expect(screen.queryByRole("button", { name: "Opções" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "+ Visualização" }));
    fireEvent.click(screen.getByRole("button", { name: "Criar visualização" }));
    await waitFor(() => expect(aoTrocarVis).toHaveBeenCalledWith(VIS_QUADRO));
    expect(corpos).toEqual([{ tipo: "lista", nome: "Lista", dono }]);
  });

  it("criada em Minhas tarefas nasce com o filtro responsável = eu e abre em Todas", async () => {
    const { corpos, h } = corposDe("*/v1/clicknm/visualizacoes", "post", vis({ id: VIS_QUADRO }));
    const minhas = vis({ nome: "Minhas tarefas", minhas: true, padrao: false });
    const { aoTrocarVis, aoCriarEmTodas } = montar(
      [visualizacoes([minhas]), consulta(umaTarefa), h],
      {
        dono: { tipo: "escritorio" },
        recorte: "minhas",
      },
    );
    fireEvent.click(await screen.findByRole("button", { name: "+ Visualização" }));
    fireEvent.click(screen.getByRole("button", { name: "Criar visualização" }));
    await waitFor(() => expect(aoCriarEmTodas).toHaveBeenCalledWith(VIS_QUADRO));
    expect(aoTrocarVis).not.toHaveBeenCalled();
    expect(corpos[0]).toMatchObject({
      dono: { tipo: "escritorio" },
      config: {
        filtros: {
          ligacao: "e",
          condicoes: [{ campo: "responsavel", operador: "e", valores: ["eu"] }],
        },
      },
    });
  });
});

describe("barra de ferramentas", () => {
  it("o filtro mudado consulta pela config local e salva com o botão", async () => {
    const consultas: unknown[] = [];
    const { corpos, h } = corposDe("*/v1/clicknm/visualizacoes/:id", "patch", vis());
    montar([visualizacoes(), consulta(umaTarefa, consultas), h]);
    fireEvent.click(await screen.findByRole("button", { name: "Filtro" }));
    fireEvent.click(screen.getByRole("button", { name: "+ Condição" }));
    fireEvent.click(await screen.findByRole("checkbox", { name: "A fazer" }));
    const condicao = { campo: "status", operador: "e", valores: [A_FAZER] };
    await waitFor(() =>
      expect(consultas.at(-1)).toMatchObject({ config: { filtros: { condicoes: [condicao] } } }),
    );
    fireEvent.click(screen.getByRole("button", { name: "Salvar visualização" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({
      config: { filtros: { ligacao: "e", condicoes: [condicao] } },
    });
  });

  it("salvar sozinho grava sem botão", async () => {
    const { corpos, h } = corposDe("*/v1/clicknm/visualizacoes/:id", "patch", vis());
    montar([visualizacoes([vis({ salvarSozinho: true })]), consulta(umaTarefa), h]);
    fireEvent.click(await screen.findByRole("checkbox", { name: "Incluir fechadas" }));
    expect(screen.queryByRole("button", { name: "Salvar visualização" })).toBeNull();
    await waitFor(() => expect(corpos).toHaveLength(1), { timeout: 3000 });
    expect(corpos[0]).toMatchObject({ config: { incluirFechadas: true } });
  });
});

describe("Lista", () => {
  it("carregar mais pagina só o grupo", async () => {
    const consultas: { grupo?: string; pagina?: number }[] = [];
    const muitas = [grupo(A_FAZER, "A fazer", [tarefa(TAREFA, "Protocolar petição", A_FAZER)], 60)];
    montar([visualizacoes(), consulta(muitas, consultas)]);
    fireEvent.click(await screen.findByRole("button", { name: "Carregar mais (59)" }));
    await waitFor(() => expect(consultas.at(-1)).toMatchObject({ grupo: A_FAZER, pagina: 1 }));
  });

  it("na ordem manual, arrastar manda o PUT lugar com a posição", async () => {
    const { corpos, h } = corposDe(
      "*/v1/clicknm/tarefas/:id/lugar",
      "put",
      tarefa(TAREFA, "x", A_FAZER),
    );
    const duas = [
      grupo(A_FAZER, "A fazer", [
        tarefa(TAREFA, "Protocolar petição", A_FAZER),
        tarefa(TAREFA_2, "Juntar procuração", A_FAZER),
      ]),
    ];
    montar([visualizacoes(), consulta(duas), h]);
    const linhas = await screen.findAllByRole("row");
    const [primeira, segunda] = linhas.filter((l) => l.getAttribute("draggable") === "true");
    fireEvent.dragStart(segunda!);
    fireEvent.dragOver(primeira!);
    fireEvent.drop(primeira!);
    await waitFor(() => expect(corpos).toEqual([{ statusId: A_FAZER, posicao: {} }]));
  });
});
