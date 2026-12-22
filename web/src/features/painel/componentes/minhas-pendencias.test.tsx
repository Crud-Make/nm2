import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PainelJuridico } from "../api/juridico";
import type { ItemPendente, PendenciasDaEquipe } from "../api/pendencias-equipe";
import { MeuPainel } from "./meu-painel";

const ID = (n: number) => `0199a1f0-0000-7000-8000-0000000000${String(n).padStart(2, "0")}`;
const PASTA = ID(40);
const daqui = (horas: number) => new Date(Date.now() + horas * 3_600_000).toISOString();

const item = (n: number, extra: Partial<ItemPendente> = {}): ItemPendente => ({
  tipo: "tarefa",
  id: ID(n),
  titulo: `Tarefa ${n}`,
  fatal: false,
  papel: "responsavel",
  destino: `/tarefas?aberto=${ID(n)}`,
  ...extra,
});

const SEIS = [
  "Documento de identificação — frente",
  "Documento de identificação — verso",
  "CPF",
  "Comprovante de residência",
  "Procuração",
  "Contrato de honorários",
];
const documento = item(1, {
  tipo: "documento",
  id: PASTA,
  titulo: `Faltam ${SEIS.join(", ")}`,
  faltando: SEIS,
  clienteNome: "Maria Oliveira",
  papel: "advogado",
  destino: `/controladoria/${PASTA}?aba=barema`,
});
const pendencia = item(2, {
  tipo: "pendencia",
  titulo: "CPF da procuração diferente do cadastro",
  detalhe: "Divergência de dados",
  clienteNome: "João Pereira",
  papel: "advogado",
  destino: `/controladoria/${ID(41)}?aba=pendencias`,
});
const comum = item(3, { titulo: "Revisar petição", prazo: daqui(24 * 5) });
const fatal = item(4, { titulo: "Protocolar contestação", fatal: true, prazo: daqui(-2) });

const minhas = (itens: ItemPendente[]): PendenciasDaEquipe => ({
  pessoas: [{ usuarioId: ID(20), nome: "Ana", total: itens.length, fatais: 1, itens }],
});

const painel: PainelJuridico = {
  saudacao: "Bom dia, Ana",
  frases: [],
  audienciasHoje: [{ id: ID(9), inicio: daqui(3), titulo: "Conciliação" }],
  avisosAbertos: 0,
  contadores: { finalizadas: 0, pendentes: 2, prazoFatal: 1 },
  prazosDuasSemanas: Array.from({ length: 14 }, (_, i) => ({
    data: `2026-12-${String(10 + i).padStart(2, "0")}`,
    fatais: 0,
    comuns: 0,
  })),
  minhasPendentes: [],
  tarefas: [],
  avisos: [],
  produtividade: {
    porPessoa: [],
    audienciasRealizadas: 0,
    concluidasPorDia: [],
    peticoesPorPessoa: [],
  },
};

const servidor = setupServer(
  http.get("*/v1/informes", () => HttpResponse.json([])),
  http.get("*/v1/lembretes", () => HttpResponse.json([])),
  http.get("*/v1/painel/ranking-semana", () =>
    HttpResponse.json({ inicio: "2026-12-21", fim: "2026-12-27", pessoas: [] }),
  ),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar(corpo: PendenciasDaEquipe, admin: boolean, abertos: string[] = [], dados = painel) {
  servidor.use(
    http.get("*/v1/painel/juridico", () => HttpResponse.json(dados)),
    http.get("*/v1/painel/pendencias-equipe", () => HttpResponse.json(corpo)),
  );
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={qc}>
      <MeuPainel ambiente="juridico" admin={admin} slots={{ abrir: (d) => abertos.push(d) }} />
    </QueryClientProvider>,
  );
}

const grade = async () => within(await screen.findByRole("list", { name: "Pendências" }));
const titulos = (g: ReturnType<typeof within>) =>
  g.getAllByRole("link").map((a: HTMLElement) => a.querySelector(".line-clamp-2")?.textContent);

describe("Minhas pendências (spec 097)", () => {
  it.each([false, true])("só as próprias, fatal primeiro (admin=%s)", async (admin) => {
    montar(minhas([documento, comum, pendencia, fatal]), admin);
    const g = await grade();
    expect(titulos(g)).toEqual([
      "Protocolar contestação",
      "Conciliação",
      "Revisar petição",
      "Documentos da pasta",
      "Divergência de dados",
    ]);
    expect(screen.queryByText("Pendências por pessoa")).toBeNull();
    expect(screen.queryByText("Sem responsável")).toBeNull();
    expect(screen.queryByText("Ranking da semana")).toBeNull();
    expect(g.getByText("Vencido")).toBeTruthy();
  });

  it("documento mostra a pasta e até 4 etiquetas com +N", async () => {
    montar(minhas([documento]), false);
    const cartao = (await grade()).getByRole("link", { name: /Documentos da pasta/ });
    expect(within(cartao).getByText("Maria Oliveira")).toBeTruthy();
    const etiquetas = within(within(cartao).getByRole("list")).getAllByRole("listitem");
    expect(etiquetas.map((e) => e.textContent)).toEqual([...SEIS.slice(0, 4), "+2"]);
    expect(etiquetas[4]?.getAttribute("title")).toBe("Procuração, Contrato de honorários");
    expect(within(cartao).getByText("6 documentos faltando")).toBeTruthy();
  });

  it("os números do dia filtram a lista e o segundo clique volta para Todas", async () => {
    montar(minhas([documento, comum, pendencia, fatal]), false);
    await grade();
    const docs = screen.getByRole("button", { name: "Documentos faltando: 6" });
    expect(screen.getByRole("button", { name: "Prazos fatais: 1" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Audiências hoje: 1" })).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tarefas abertas: 2" })).toBeTruthy();
    fireEvent.click(docs);
    expect(docs.getAttribute("aria-pressed")).toBe("true");
    const filtro = within(screen.getByRole("group", { name: "Filtrar pendências" }));
    expect(filtro.getByRole("button", { name: /Documentos/ }).getAttribute("aria-pressed")).toBe(
      "true",
    );
    expect(titulos(await grade())).toEqual(["Documentos da pasta"]);
    fireEvent.click(screen.getByRole("button", { name: "Audiências hoje: 1" }));
    expect(titulos(await grade())).toEqual(["Conciliação"]);
    fireEvent.click(screen.getByRole("button", { name: "Audiências hoje: 1" }));
    expect(titulos(await grade())).toHaveLength(5);
  });

  it("clique leva ao destino pelo router; audiência vai para a tela dela", async () => {
    const abertos: string[] = [];
    montar(minhas([documento]), false, abertos);
    const g = await grade();
    fireEvent.click(g.getByRole("link", { name: /Documentos da pasta/ }));
    expect(g.getByRole("link", { name: /Conciliação/ }).getAttribute("href")).toBe(
      `/audiencias/${ID(9)}`,
    );
    expect(abertos).toEqual([`/controladoria/${PASTA}?aba=barema`]);
  });

  it("mostra 9 e 'Ver todas (N)' abre o resto", async () => {
    montar(minhas(Array.from({ length: 11 }, (_, i) => item(50 + i))), false);
    expect(titulos(await grade())).toHaveLength(9);
    fireEvent.click(screen.getByRole("button", { name: "Ver todas (12)" }));
    expect(titulos(await grade())).toHaveLength(12);
  });

  it("vazio diz que está tudo em dia e mostra a prévia, que não navega", async () => {
    montar({ pessoas: [] }, true, [], { ...painel, audienciasHoje: [] });
    expect(await screen.findByText("Tudo em dia. Nada pendente para você.")).toBeTruthy();
    const exemplo = within(screen.getByRole("list", { name: "Exemplo de pendências" }));
    expect(exemplo.queryAllByRole("link")).toHaveLength(0);
    expect(exemplo.getByText("RG")).toBeTruthy();
  });
});
