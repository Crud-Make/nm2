import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { cleanup, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import { PainelDoCaco } from "./painel-do-caco";

const memoria = (id: number, texto: string, dono: object) => ({
  id: `0193a5c0-0000-7000-8000-00000000000${id}`,
  tipo: "combinado",
  texto,
  criadaEm: "2026-03-12T12:00:00Z",
  atualizadaEm: "2026-03-12T12:00:00Z",
  podeEditar: true,
  ...dono,
});
const itens = [
  memoria(1, "Paga em 3 vezes", { clienteId: "c1", clienteNome: "Maria Souza" }),
  memoria(2, "Paga à vista", { clienteId: "c2", clienteNome: "Maria Souza" }),
  memoria(3, "Prefere tópicos", { usuarioId: "u1", usuarioNome: "Bia" }),
  memoria(4, "Fecha às 18h", { podeEditar: false }),
];

const servidor = setupServer(
  http.get("*/v1/eu", () => HttpResponse.json({ papel: "atendente" })),
  http.get("*/v1/caco/acoes", () => HttpResponse.json({ itens: [] })),
  http.get("*/v1/caco/memorias", () => HttpResponse.json({ itens })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "bypass" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

function montar() {
  render(
    <QueryClientProvider client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}>
      <PainelDoCaco />
    </QueryClientProvider>,
  );
}

const linha = async (texto: string) => {
  const li = (await screen.findByText(texto)).closest("li");
  if (li === null) throw new Error(`sem linha: ${texto}`);
  return within(li);
};

describe("PainelDoCaco", () => {
  it("diz de quem é cada memória, sem juntar clientes de mesmo nome", async () => {
    montar();
    await screen.findByText("Fecha às 18h");
    const grupos = screen
      .getAllByRole("heading", { level: 4 })
      .map((h) => [h.textContent, within(h.parentElement ?? h).getAllByRole("listitem").length]);
    expect(grupos).toEqual([
      ["Cliente: Maria Souza", 1],
      ["Cliente: Maria Souza", 1],
      ["Bia", 1],
      ["Escritório", 1],
    ]);
  });

  it("só mostra editar e apagar no que a pessoa pode mudar", async () => {
    montar();
    expect((await linha("Fecha às 18h")).queryAllByRole("button")).toHaveLength(0);
    const minha = await linha("Prefere tópicos");
    expect(minha.getAllByRole("button").map((b) => b.textContent)).toEqual(["Editar", "Apagar"]);
  });

  it("o 403 ao editar e ao apagar mostra o motivo do servidor", async () => {
    const motivo = "só a direção muda a memória do escritório";
    const recusar = () => HttpResponse.json({ title: motivo, status: 403 }, { status: 403 });
    servidor.use(http.patch("*/v1/caco/memorias/:id", recusar), http.delete("*/v1/caco/memorias/:id", recusar));
    vi.stubGlobal("confirm", () => true);
    montar();
    fireEvent.click((await linha("Prefere tópicos")).getByText("Apagar"));
    expect((await screen.findByRole("alert")).textContent).toBe(motivo);
    fireEvent.click((await linha("Paga à vista")).getByText("Editar"));
    fireEvent.click(screen.getByText("Salvar"));
    await waitFor(() => expect(screen.getAllByRole("alert").map((a) => a.textContent)).toEqual([motivo, motivo]));
    vi.unstubAllGlobals();
  });
});

const pesquisa = (id: number, resto: object) => ({
  id: `0193a5c0-0000-7000-8000-00000000001${id}`,
  origem: "chat",
  quem: "Bia",
  resultado: "ok",
  buscas: 1,
  fontes: [],
  durMs: 8400,
  custoCentavos: 2.5,
  criadaEm: "2026-03-12T12:00:00Z",
  ...resto,
});

function comoAdmin(responder: () => Response) {
  servidor.use(
    http.get("*/v1/eu", () => HttpResponse.json({ papel: "admin" })),
    http.get("*/v1/caco/config", () => HttpResponse.json({ ligado: false, horaInicio: 8, horaFim: 18 })),
    http.get("*/v1/caco/pesquisas", responder),
  );
}

const TITULO = "O que o Caco pesquisou na internet, em tribunais e em leis";

describe(TITULO, () => {
  it("quem não é administrador não vê nem consulta", async () => {
    const consultou = vi.fn(() => HttpResponse.json({ itens: [] }));
    servidor.use(http.get("*/v1/caco/pesquisas", consultou));
    montar();
    await screen.findByText("Fecha às 18h");
    expect(screen.queryByText(TITULO)).toBeNull();
    expect(consultou).not.toHaveBeenCalled();
  });

  it("mostra tema, quem, quando, resultado, tempo e custo; o endereço que não é http não vira link", async () => {
    const fontes = ["https://exemplo.gov.br/regra", "javascript:alert(1)"];
    comoAdmin(() => HttpResponse.json({ itens: [pesquisa(1, { tema: "carência do salário-maternidade", fontes })] }));
    montar();
    const l = await linha("carência do salário-maternidade");
    expect(screen.getByRole("heading", { name: TITULO })).toBeTruthy();
    expect(l.getByText(/Bia/).textContent?.replaceAll("\u00a0", " ")).toBe(
      "Bia · Chat · 12/03/2026 09:00 · Achou resposta · 8,4 s · US$ 0,025",
    );
    fireEvent.click(l.getByText("Fontes (2)"));
    const links = l.getAllByRole("link");
    expect(links.map((a) => a.getAttribute("href"))).toEqual(["https://exemplo.gov.br/regra"]);
    expect(links[0]?.getAttribute("target")).toBe("_blank");
    expect(links[0]?.getAttribute("rel")).toContain("noreferrer");
    expect(l.getByText("javascript:alert(1)")).toBeTruthy();
  });

  it("a recusada diz o motivo, a antiga diz que o tema não foi registrado e a que demorou não finge custo zero", async () => {
    const vazia = { durMs: 0, custoCentavos: 0 };
    comoAdmin(() =>
      HttpResponse.json({
        itens: [
          pesquisa(1, { ...vazia, resultado: "recusada", motivo: "limite" }),
          pesquisa(2, {}),
          pesquisa(3, { ...vazia, tema: "teto do INSS", resultado: "demorou", durMs: 25000 }),
        ],
      }),
    );
    montar();
    const recusada = await linha("O limite de pesquisas do escritório foi atingido");
    expect(recusada.getByText("Bia · Chat · 12/03/2026 09:00 · Não saiu para a internet")).toBeTruthy();
    expect(screen.getByText("Tema não registrado")).toBeTruthy();
    expect((await linha("teto do INSS")).getByText(/Passou do tempo · 25 s · custo não informado$/)).toBeTruthy();
  });

  it("a dos documentos diz de onde veio e os termos buscados, ou que eles não foram informados", async () => {
    comoAdmin(() =>
      HttpResponse.json({
        itens: [
          pesquisa(1, { origem: "producao", termos: ["prazo da ação de [PESSOA_0001]", "prescrição stj"] }),
          pesquisa(2, { origem: "minutonm", quem: "Agente de IA", resultado: "falhou" }),
        ],
      }),
    );
    montar();
    const daProducao = await linha("prazo da ação de [PESSOA_0001]; prescrição stj");
    expect(daProducao.getByText(/^Bia · Produção Jurídica · 12\/03\/2026 09:00 · Achou resposta/)).toBeTruthy();
    const doMinutoNM = await linha("Termos não informados");
    expect(doMinutoNM.getByText(/^Agente de IA · MinutoNM · 12\/03\/2026 09:00 · Não deu certo/)).toBeTruthy();
    expect(screen.queryByText("Tema não registrado")).toBeNull();
  });

  it("vazio e erro têm texto próprio", async () => {
    comoAdmin(() => HttpResponse.json({ itens: [] }));
    montar();
    expect(await screen.findByText("O Caco ainda não pesquisou na internet, em tribunais nem em leis.")).toBeTruthy();
    cleanup();
    comoAdmin(() => HttpResponse.json({ title: "erro", status: 500 }, { status: 500 }));
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain("Não foi possível ler as pesquisas.");
  });
});

describe("Consulta a tribunal e a leis, na mesma lista", () => {
  it("diz onde procurou e no que deu, sem gasto, e o tempo só quando foi medido", async () => {
    const consulta = (id: number, resto: object) => pesquisa(id, { origem: "tribunal", buscas: 0, custoCentavos: 0, ...resto });
    comoAdmin(() =>
      HttpResponse.json({
        itens: [
          consulta(1, { onde: "acórdãos do STJ", tema: "atraso voo", durMs: 1200 }),
          consulta(2, { onde: "leis", tema: "CLT, art. 482", resultado: "sem_fonte", durMs: 12 }),
          consulta(3, { onde: "súmulas", tema: "dano moral", durMs: 0 }),
          consulta(4, { onde: "acórdãos do STF", tema: "teto", resultado: "iniciada", durMs: 900 }),
          consulta(5, { onde: "informativos", resultado: "recusada", motivo: "sem_assunto", durMs: 0 }),
        ],
      }),
    );
    montar();
    await linha("atraso voo");
    const linhas = within(screen.getByRole("region", { name: TITULO })).getAllByRole("listitem");
    expect(linhas.map((li) => [...li.children].map((p) => p.textContent))).toEqual([
      ["atraso voo", "Bia · Busca em acórdãos do STJ · 12/03/2026 09:00 · Trouxe resultado · 1,2 s"],
      ["CLT, art. 482", "Bia · Busca em leis · 12/03/2026 09:00 · Não achou nada · 0,012 s"],
      ["dano moral", "Bia · Busca em súmulas · 12/03/2026 09:00 · Trouxe resultado"],
      ["teto", "Bia · Busca em acórdãos do STF · 12/03/2026 09:00 · A resposta saiu antes de a consulta acabar · 0,9 s"],
      ["Não deu para tirar do texto um assunto público para pesquisar", "Bia · Busca em informativos · 12/03/2026 09:00 · Não foi enviada"],
    ]);
  });
});
