import { act, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it, vi } from "vitest";

import type { Bloqueio, Conflito, Importacao, Previa } from "../../api/importacoes";
import {
  BASE,
  ID,
  RELATORIO,
  abrir,
  bloqueios,
  clicar,
  conflitos,
  importacao,
  ligarServidor,
  lista,
  uma,
} from "../../teste/importacao";

const montar = ligarServidor();

const PREVIA: Previa = {
  feitaEm: "2026-11-06T13:20:00Z",
  gestoresSemAcesso: ["Gestora de exemplo", "Gestor de exemplo"],
  itens: [
    { tipo: "espaco", novos: 1, aAtualizar: 0, semMudanca: 0, bloqueados: 0, pendentes: 0 },
    { tipo: "tarefa", novos: 1100, aAtualizar: 18, semMudanca: 7, bloqueados: 12, pendentes: 3 },
  ],
};

const aguardando = (previa: Previa = PREVIA) => importacao({ estado: "aguardando", previa });

const bloqueio = (extra: Partial<Bloqueio>): Bloqueio => ({
  tipo: "lista",
  idExterno: "l1",
  motivo: "privado",
  espaco: "Previdenciário de exemplo",
  tarefas: 12,
  url: "https://app.clickup.com/x/l1",
  ...extra,
});

const conflito = (extra?: Partial<Conflito>): Conflito => ({
  id: "c0000000-0000-4000-8000-000000000001",
  idExterno: "t1",
  tarefaId: "d0000000-0000-4000-8000-000000000001",
  titulo: "Protocolar recurso de exemplo",
  apagadaNoNm: false,
  campos: [{ campo: "prazo", noNm: "10/11/2026", noClickUp: "" }],
  url: "https://app.clickup.com/t/t1",
  detectadoEm: "2026-11-06T13:20:00Z",
  ...extra,
});

describe("prévia antes de gravar", () => {
  it("conta, para na prévia sem confirmar sozinha e só grava depois da confirmação", async () => {
    vi.useFakeTimers({ shouldAdvanceTime: true });
    let agora: Importacao = importacao({ progresso: { fase: "previa", tipos: {} } });
    let confirmou = 0;
    montar([
      http.get(BASE, () => HttpResponse.json({ itens: [agora] })),
      http.get(`${BASE}/${ID}`, () => HttpResponse.json(agora)),
      http.post(`${BASE}/:id/confirmar`, () => {
        confirmou += 1;
        agora = importacao({ estado: "na_fila", previa: PREVIA });
        return HttpResponse.json(agora, { status: 202 });
      }),
    ]);
    await abrir();
    await screen.findByText("Contando o que entra…");
    screen.getByText(/Nada é gravado nesta etapa/);
    agora = aguardando();
    await act(() => vi.advanceTimersByTimeAsync(3_000));
    await screen.findByText("Nada foi gravado ainda.");
    await act(() => vi.advanceTimersByTimeAsync(9_000));
    expect(confirmou).toBe(0);
    await clicar("Importar agora");
    screen.getByText("Gravar no NM 1.119 itens: 1.101 novos e 18 a atualizar?");
    expect(confirmou).toBe(0);
    expect(screen.queryByText(/Na fila: começa/)).toBeNull();
    await clicar("Confirmar e importar");
    await screen.findByText("Na fila: começa em instantes.");
    expect(confirmou).toBe(1);
    expect(screen.queryByRole("region", { name: "Prévia" })).toBeNull();
  });

  it("mostra as contagens por tipo e os gestores que passam a ver", async () => {
    montar([lista([aguardando()]), uma(aguardando())]);
    await abrir();
    const linha = await screen.findByRole("row", { name: /Tarefas/ });
    const celulas = within(linha).getAllByRole("cell");
    expect(celulas.map((c) => c.textContent)).toEqual([
      "1.1181.100 novos, 18 a atualizar",
      "7",
      "12",
      "3",
    ]);
    screen.getByText("Gestora de exemplo, Gestor de exemplo");
    screen.getByText(/vão ver os espaços importados, embora não tenham acesso no ClickUp/);
  });

  it("diz que os Docs e as ligações às pastas ficam fora da contagem", async () => {
    montar([lista([aguardando()]), uma(aguardando())]);
    await abrir();
    const previa = await screen.findByRole("region", { name: "Prévia" });
    within(previa).getByText(/não inclui os Docs nem as ligações às pastas dos clientes/);
  });

  // o espaço aberto depois, a pasta corrigida e o Doc novo não aparecem na contagem, mas entram ao importar
  it("contagem zerada ainda deixa importar, dizendo o que falta fazer", async () => {
    let confirmou = 0;
    const vazia = aguardando({
      ...PREVIA,
      itens: [
        { tipo: "tarefa", novos: 0, aAtualizar: 0, semMudanca: 9, bloqueados: 1, pendentes: 0 },
      ],
    });
    montar([
      lista([vazia]),
      uma(vazia),
      http.post(`${BASE}/:id/confirmar`, () => {
        confirmou += 1;
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
    ]);
    await abrir();
    await clicar("Importar agora");
    screen.getByText(/Nenhum item novo ou mudado.*Ligar às pastas dos clientes e trazer os Docs\?/);
    await clicar("Confirmar e importar");
    await screen.findByText("Na fila: começa em instantes.");
    expect(confirmou).toBe(1);
  });
});

describe("erro ao confirmar a prévia", () => {
  it.each([
    [409, /não está mais à espera de confirmação/],
    [422, /O administrador precisa trocar o token/],
    [500, /Não foi possível começar a importação/],
  ])("erro %i ao confirmar é dito perto do botão", async (status, texto) => {
    montar([
      lista([aguardando()]),
      uma(aguardando()),
      http.post(`${BASE}/:id/confirmar`, () =>
        HttpResponse.json({ status, title: "erro" }, { status }),
      ),
    ]);
    await abrir();
    await clicar("Importar agora");
    await clicar("Confirmar e importar");
    await screen.findByText(texto);
  });
});

describe("bloqueados e pendentes", () => {
  it("agrupa por motivo, sem nome, com o espaço, as tarefas junto e o link", async () => {
    const muitos = Array.from({ length: 12 }, (_, n) =>
      bloqueio({ idExterno: `t${n}`, tipo: "tarefa", motivo: "nao_verificado", tarefas: 0 }),
    );
    montar([
      lista([aguardando()]),
      uma(aguardando()),
      bloqueios(
        [
          bloqueio({}),
          bloqueio({ tipo: "espaco", idExterno: "e9", motivo: "gestor_sem_acesso", espaco: "" }),
          ...muitos,
        ],
        900,
      ),
    ]);
    await abrir();
    const privados = await screen.findByRole("group", { name: /privados no ClickUp$/ });
    expect(within(privados).getByRole("listitem").textContent).toContain(
      "Lista no espaço Previdenciário de exemplo · 12 tarefas ficam de fora junto",
    );
    const link = within(privados).getByRole("link", { name: "Abrir no ClickUp" });
    expect(link.getAttribute("href")).toBe("https://app.clickup.com/x/l1");
    screen.getByRole("group", { name: /gestor sem acesso/ });
    screen.getByText(/O nome não aparece porque nem todos aqui têm acesso/);
    screen.getByText("Mostrando 14 de 900.");
    const pendentes = screen.getByRole("group", { name: /não disse se é privado/ });
    expect(within(pendentes).getAllByRole("listitem")).toHaveLength(10);
    await clicar("Mostrar mais 2");
    expect(within(pendentes).getAllByRole("listitem")).toHaveLength(12);
  });

  it("o Doc bloqueado diz só que é um Doc, onde está e abre o Doc no ClickUp", async () => {
    const concluida = importacao({ estado: "concluida", relatorio: RELATORIO });
    const doc = (extra: Partial<Bloqueio>) => bloqueio({ tipo: "doc", tarefas: 0, ...extra });
    montar([
      lista([concluida]),
      uma(concluida),
      bloqueios([
        doc({ idExterno: "d1", url: "https://app.clickup.com/w1/v/dc/d1" }),
        // sem o espaço: ele também está bloqueado ou não se sabe o lugar
        doc({ idExterno: "d2", motivo: "nao_verificado", espaco: "" }),
      ]),
    ]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    const privados = await screen.findByRole("group", { name: /privados no ClickUp$/ });
    expect(within(privados).getByRole("listitem").textContent).toBe(
      "Doc no espaço Previdenciário de exemploAbrir no ClickUp",
    );
    const link = within(privados).getByRole("link", { name: "Abrir no ClickUp" });
    expect(link.getAttribute("href")).toBe("https://app.clickup.com/w1/v/dc/d1");
    const pendentes = screen.getByRole("group", { name: /não disse se é privado/ });
    expect(within(pendentes).getByRole("listitem").textContent).toBe("DocAbrir no ClickUp");
  });

  it("aparecem também na concluída, e o erro deixa tentar de novo", async () => {
    let falha = true;
    const concluida = importacao({ estado: "concluida", relatorio: RELATORIO });
    montar([
      lista([concluida]),
      uma(concluida),
      http.get(`${BASE}/:id/bloqueios`, () =>
        falha
          ? new HttpResponse(null, { status: 500 })
          : HttpResponse.json({ itens: [bloqueio({})], total: 1 }),
      ),
      conflitos([conflito()]),
    ]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    await screen.findByText("Não foi possível carregar o que ficou de fora.");
    await screen.findByRole("region", { name: "Conflitos" });
    falha = false;
    await clicar("Tentar de novo");
    await screen.findByRole("group", { name: /privados no ClickUp$/ });
  });
});

describe("conflitos", () => {
  it("mostra os dois lados, abre a tarefa no NM e some ao resolver", async () => {
    const apagada = conflito({
      id: "c0000000-0000-4000-8000-000000000002",
      titulo: "Tarefa apagada de exemplo",
      apagadaNoNm: true,
    });
    let abertos = [conflito(), apagada];
    const resolvidos: unknown[] = [];
    const tela = montar([
      lista([aguardando()]),
      uma(aguardando()),
      http.get(`${BASE}/conflitos`, () =>
        HttpResponse.json({ itens: abertos, total: abertos.length }),
      ),
      http.post(`${BASE}/conflitos/:id/resolver`, ({ params }) => {
        resolvidos.push(params.id);
        abertos = abertos.filter((c) => c.id !== params.id);
        return new HttpResponse(null, { status: 204 });
      }),
    ]);
    await abrir();
    const secao = await screen.findByRole("region", { name: "Conflitos" });
    within(secao).getByRole("heading", { name: "2 tarefas mudaram no NM e no ClickUp" });
    within(secao).getByText(/nada é gravado/);
    const diferencas = within(secao).getByRole("table", { name: /Protocolar recurso/ });
    within(diferencas).getByRole("row", { name: "Prazo 10/11/2026 sem valor" });
    await clicar("Protocolar recurso de exemplo");
    expect(tela.aoIrParaTarefa).toHaveBeenCalledWith(conflito().tarefaId);
    within(secao).getByText("apagada no NM");
    expect(screen.queryByRole("button", { name: "Tarefa apagada de exemplo" })).toBeNull();
    await clicar(/Marcar como resolvido: Protocolar/);
    await within(secao).findByRole("heading", { name: /1 tarefa mudou/ });
    await clicar(/Marcar como resolvido: Tarefa apagada/);
    await waitFor(() => expect(screen.queryByRole("region", { name: "Conflitos" })).toBeNull());
    expect(resolvidos).toEqual([conflito().id, apagada.id]);
  });

  it("falha ao resolver fica perto do botão", async () => {
    montar([
      lista([aguardando()]),
      uma(aguardando()),
      conflitos([conflito()]),
      http.post(`${BASE}/conflitos/:id/resolver`, () => new HttpResponse(null, { status: 500 })),
    ]);
    await abrir();
    await clicar(/Marcar como resolvido/);
    await screen.findByText("Não foi possível marcar como resolvido. Tente de novo.");
    expect(screen.getByRole("region", { name: "Conflitos" })).toBeTruthy();
  });

  it("sem conflito, a seção não aparece", async () => {
    montar([lista([aguardando()]), uma(aguardando())]);
    await abrir();
    await screen.findByText(/Nenhum item privado/);
    await waitFor(() => expect(screen.queryByLabelText("Carregando os conflitos")).toBeNull());
    expect(screen.queryByRole("region", { name: "Conflitos" })).toBeNull();
  });
});
