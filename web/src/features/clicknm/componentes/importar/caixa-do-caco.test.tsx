import { fireEvent, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import type { Importacao, Previa } from "../../api/importacoes";
import {
  BASE,
  abrir,
  botao,
  caixa,
  clicar,
  importacao,
  ligarServidor,
  lista,
  uma,
} from "../../teste/importacao";

const montar = ligarServidor();
const CACO = /Levar também para a memória do Caco/;
const VAI_AO_CACO =
  /dos espaços abertos no NM também vão para a memória do Caco, que usa um serviço/;
const PREVIA: Previa = { feitaEm: "2026-11-06T13:20:00Z", gestoresSemAcesso: [], itens: [] };

// abre a importação parada e guarda o que cada botão mandou
async function abrirParada(extra: Partial<Importacao>) {
  const pedidos: unknown[] = [];
  const parada = importacao({ previa: PREVIA, ...extra });
  montar([
    lista([parada]),
    uma(parada),
    http.post(`${BASE}/:id/:acao`, async ({ params, request }) => {
      pedidos.push({ acao: params.acao, corpo: await request.json() });
      return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
    }),
  ]);
  await abrir();
  // a que aguarda abre sozinha
  if (parada.estado !== "aguardando") await clicar(/Workspace de exemplo/);
  return pedidos;
}

describe("memória do Caco ao criar (spec 100, item 7)", () => {
  it("marcar a memória do Caco manda indexarNoCaco true", async () => {
    const corpos: unknown[] = [];
    montar([
      lista([]),
      http.post(BASE, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(importacao({ estado: "na_fila" }), { status: 202 });
      }),
      uma(importacao({ estado: "na_fila" })),
    ]);
    await abrir();
    const caco = await caixa(CACO);
    expect(caco.checked).toBe(false);
    screen.getByText(/Só marque com autorização do fundador/);
    fireEvent.click(caco);
    fireEvent.click(await caixa(/Diretoria/));
    await clicar("Contar antes de importar (1 espaço)");
    await screen.findByText("Na fila: começa em instantes.");
    expect(corpos).toEqual([{ workspaceId: "w1", espacoIds: ["e2"], indexarNoCaco: true }]);
  });
});

describe.each([true, false])("memória do Caco guardada como %s", (guardada) => {
  it.each([
    ["falhou", "Retomar", false],
    ["concluida", "Trazer o que mudou", false],
    ["concluida", "Reler tudo", true],
    ["aguardando", "Contar de novo", false],
  ] as const)("%s: %s manda a escolha da tela", async (estado, nome, completa) => {
    const pedidos = await abrirParada({ estado, indexarNoCaco: guardada });
    // caixa() falha se houver mais de uma
    const caco = await caixa(CACO);
    expect(caco.checked).toBe(guardada);
    const depois = caco.compareDocumentPosition(botao(nome)) & Node.DOCUMENT_POSITION_FOLLOWING;
    expect(depois).toBeTruthy();
    fireEvent.click(caco);
    await clicar(nome);
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([{ acao: "retomar", corpo: { completa, indexarNoCaco: !guardada } }]);
  });

  it("Importar agora sem mexer na caixa manda a guardada, e a confirmação diz se vai", async () => {
    const pedidos = await abrirParada({ estado: "aguardando", indexarNoCaco: guardada });
    await clicar("Importar agora");
    expect(screen.queryByText(VAI_AO_CACO) !== null).toBe(guardada);
    await clicar("Confirmar e importar");
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([{ acao: "confirmar", corpo: { indexarNoCaco: guardada } }]);
  });

  it("mudar a caixa com a confirmação aberta muda a frase e o que vai", async () => {
    const pedidos = await abrirParada({ estado: "aguardando", indexarNoCaco: guardada });
    await clicar("Importar agora");
    fireEvent.click(await caixa(CACO));
    expect(screen.queryByText(VAI_AO_CACO) !== null).toBe(!guardada);
    await clicar("Confirmar e importar");
    await screen.findByText("Na fila: começa em instantes.");
    expect(pedidos).toEqual([{ acao: "confirmar", corpo: { indexarNoCaco: !guardada } }]);
  });
});
