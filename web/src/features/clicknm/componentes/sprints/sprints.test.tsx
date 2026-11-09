import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it, vi } from "vitest";

import type { SprintsDaPasta } from "../../api/sprints";
import type { Espaco } from "../../api/tipos";
import { ESPACO, PASTA, espaco, lista } from "../../teste/dados";
import { BarraDaArvore } from "../barra-da-arvore";
import { AtivarSprints } from "./ativar-sprints";
import { ConfigDasSprints } from "./config-das-sprints";
import { EscolhaDasAbertas } from "./escolha-das-abertas";
import { FaixaDaSprint } from "./faixa-da-sprint";

const S1 = "5e000000-0000-4000-8000-000000000001";
const S2 = "5e000000-0000-4000-8000-000000000002";
const S3 = "5e000000-0000-4000-8000-000000000003";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function sprint(listaId: string, numero: number, estado: "futura" | "atual" | "fechada") {
  const inicio = `2026-11-${String(numero * 7 - 6).padStart(2, "0")}`;
  const fim = `2026-11-${String(numero * 7).padStart(2, "0")}`;
  return { listaId, numero, nome: `Sprint ${numero}`, inicio, fim, estado };
}

const dados: SprintsDaPasta = {
  config: {
    pastaId: PASTA,
    espacoId: ESPACO,
    duracaoSemanas: 1,
    diaInicio: 1,
    modeloNome: "Sprint {N} ({INICIO} – {FIM})",
    medida: "estimativa",
    pularNaoUteis: false,
    aoFechar: "perguntar",
    painelPorSprint: false,
    criadoEm: "2026-11-01T12:00:00Z",
    atualizadoEm: "2026-11-01T12:00:00Z",
  },
  sprints: [
    {
      ...sprint(S1, 1, "fechada"),
      previsao: 600,
      travada: true,
      total: 600,
      concluido: 480,
    },
    {
      ...sprint(S2, 2, "atual"),
      previsao: 300,
      travada: false,
      total: 300,
      concluido: 60,
    },
  ],
  velocidade: 480,
};

const verSprints = http.get(`*/v1/clicknm/pastas/${PASTA}/sprints`, () => HttpResponse.json(dados));

function montar(handlers: RequestHandler[], tela: ReactNode) {
  servidor.use(...handlers);
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(<QueryClientProvider client={queryClient}>{tela}</QueryClientProvider>);
}

const problema = (status: number, title: string) =>
  HttpResponse.json(
    { title, status },
    { status, headers: { "Content-Type": "application/problem+json" } },
  );

describe("faixa da sprint", () => {
  it("mostra datas, previsão contra concluído e trava a previsão", async () => {
    let travou = false;
    const travar = http.post(`*/v1/clicknm/listas/${S2}/sprint/travar-previsao`, () => {
      travou = true;
      return HttpResponse.json({ ...dados.sprints[1], travada: true });
    });
    montar(
      [verSprints, travar],
      <FaixaDaSprint pastaId={PASTA} listaId={S2} abertas={3} podeConfigurar />,
    );
    expect(await screen.findByText("08/11/2026 a 14/11/2026")).toBeTruthy();
    expect(screen.getByText("5h")).toBeTruthy();
    expect(screen.getByText("1h")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Travar previsão" }));
    await waitFor(() => expect(travou).toBe(true));
  });

  it("mostra o 409 com o título do servidor", async () => {
    const travar = http.post(`*/v1/clicknm/listas/${S2}/sprint/travar-previsao`, () =>
      problema(409, "Sprint já fechada"),
    );
    montar(
      [verSprints, travar],
      <FaixaDaSprint pastaId={PASTA} listaId={S2} abertas={0} podeConfigurar />,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Travar previsão" }));
    expect(await screen.findByText("Sprint já fechada")).toBeTruthy();
  });

  it("na fechada com abertas, o gestor escolhe; a equipe não vê botão", async () => {
    montar(
      [verSprints],
      <FaixaDaSprint pastaId={PASTA} listaId={S1} abertas={2} podeConfigurar={false} />,
    );
    expect(await screen.findByText("Fechada")).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("erro ao carregar diz o que fazer", async () => {
    const falha = http.get(`*/v1/clicknm/pastas/${PASTA}/sprints`, () => problema(500, "x"));
    montar([falha], <FaixaDaSprint pastaId={PASTA} listaId={S2} abertas={0} podeConfigurar />);
    expect(await screen.findByText(/Não foi possível carregar os dados da sprint/)).toBeTruthy();
  });
});

describe("escolha das abertas", () => {
  it("move e lembra a escolha", async () => {
    const corpos: unknown[] = [];
    const mover = http.post(
      `*/v1/clicknm/listas/${S1}/sprint/mover-abertas`,
      async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json({ movidas: 2, destinoListaId: S2 });
      },
    );
    montar([mover], <EscolhaDasAbertas listaId={S1} />);
    fireEvent.click(screen.getByRole("checkbox", { name: "Lembrar a escolha" }));
    fireEvent.click(
      screen.getByRole("button", {
        name: "Mover as abertas para a sprint atual",
      }),
    );
    expect(await screen.findByText("2 tarefas foram para a sprint atual")).toBeTruthy();
    expect(corpos).toEqual([{ mover: true, lembrar: true }]);
  });

  it("deixar onde estão manda mover false; o 409 aparece com o título", async () => {
    const corpos: unknown[] = [];
    const mover = http.post(
      `*/v1/clicknm/listas/${S1}/sprint/mover-abertas`,
      async ({ request }) => {
        corpos.push(await request.json());
        return problema(409, "A pasta não tem sprint atual");
      },
    );
    montar([mover], <EscolhaDasAbertas listaId={S1} />);
    fireEvent.click(screen.getByRole("button", { name: "Deixar onde estão" }));
    expect(await screen.findByText("A pasta não tem sprint atual")).toBeTruthy();
    expect(corpos).toEqual([{ mover: false, lembrar: false }]);
  });
});

describe("configuração da pasta de sprints", () => {
  it("mostra a prévia ao vivo, a velocidade e salva", async () => {
    const corpos: unknown[] = [];
    const editar = http.patch(`*/v1/clicknm/pastas/${PASTA}/sprints`, async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json(dados);
    });
    montar(
      [verSprints, editar],
      <ConfigDasSprints pastaId={PASTA} nome="Sprints" aoFechar={vi.fn()} />,
    );
    expect(await screen.findByText(/Prévia: Sprint 3 \(15\/11 – 21\/11\)/)).toBeTruthy();
    expect(screen.getByText("8h")).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Modelo do nome"), {
      target: { value: "S{N}" },
    });
    expect(screen.getByText(/Prévia: S3\./)).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Duração"), {
      target: { value: "2" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar configuração" }));
    await waitFor(() => expect(corpos).toHaveLength(1));
    expect(corpos[0]).toMatchObject({ modeloNome: "S{N}", duracaoSemanas: 2 });
  });

  it("cria a próxima sprint e mostra o 422 com o título", async () => {
    const proxima = http.post(`*/v1/clicknm/pastas/${PASTA}/sprints/proxima`, () =>
      HttpResponse.json(
        {
          ...sprint(S3, 3, "futura"),
          previsao: 0,
          travada: false,
          total: 0,
          concluido: 0,
        },
        { status: 201 },
      ),
    );
    const editar = http.patch(`*/v1/clicknm/pastas/${PASTA}/sprints`, () =>
      problema(422, "Modelo do nome inválido"),
    );
    const arvore = http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [] }));
    montar(
      [verSprints, proxima, editar, arvore],
      <ConfigDasSprints pastaId={PASTA} nome="Sprints" aoFechar={vi.fn()} />,
    );
    fireEvent.click(await screen.findByRole("button", { name: "Criar próxima sprint" }));
    expect(await screen.findByText("Sprint 3 criada")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Salvar configuração" }));
    expect(await screen.findByText("Modelo do nome inválido")).toBeTruthy();
  });

  it("ativa com a config padrão e abre a configuração da pasta", async () => {
    const corpos: unknown[] = [];
    const ativar = http.post(`*/v1/clicknm/espacos/${ESPACO}/sprints`, async ({ request }) => {
      corpos.push(await request.json());
      return HttpResponse.json(dados, { status: 201 });
    });
    const arvore = http.get("*/v1/clicknm/arvore", () => HttpResponse.json({ espacos: [] }));
    montar([ativar, verSprints, arvore], <AtivarSprints espaco={espaco()} aoFechar={vi.fn()} />);
    fireEvent.click(screen.getByRole("button", { name: "Ativar Sprints" }));
    expect(await screen.findByRole("button", { name: "Criar próxima sprint" })).toBeTruthy();
    expect(corpos[0]).toMatchObject({
      duracaoSemanas: 1,
      diaInicio: 1,
      aoFechar: "perguntar",
    });
  });
});

describe("sprints na árvore", () => {
  const comSprints: Espaco = espaco({
    pastas: [
      {
        id: PASTA,
        espacoId: ESPACO,
        nome: "Sprints",
        cor: "#6b7280",
        statusProprios: false,
        listas: [
          lista(S1, "Sprint 1", {
            pastaId: PASTA,
            sprint: { ...sprint(S1, 1, "fechada") },
          }),
          lista(S2, "Sprint 2", {
            pastaId: PASTA,
            sprint: { ...sprint(S2, 2, "atual") },
          }),
        ],
      },
    ],
  });

  function barra(espacos: Espaco[], podeConfigurar: boolean, aoAgir = vi.fn()) {
    montar(
      [],
      <BarraDaArvore
        espacos={espacos}
        aberto={undefined}
        podeConfigurar={podeConfigurar}
        aoAbrir={vi.fn()}
        aoAgir={aoAgir}
        aoImportar={undefined}
        aoAbrirFolha={undefined}
        folhaAberta={false}
        aoAbrirMetas={undefined}
        metasAbertas={false}
        arquivados={false}
        aoMostrarArquivados={vi.fn()}
      />,
    );
    return aoAgir;
  }

  it("marca a atual, mostra as datas e leva o gestor à configuração", () => {
    const aoAgir = barra([comSprints], true);
    expect(screen.getByText("Atual")).toBeTruthy();
    expect(screen.getByText("08/11 – 14/11")).toBeTruthy();
    expect(screen.getByRole("button", { name: /^Sprint 1/ }).className).toContain("opacity-60");
    expect(screen.queryByRole("button", { name: "Ativar Sprints em Equipe" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Sprints em Sprints" }));
    expect(aoAgir).toHaveBeenCalledWith(expect.objectContaining({ tipo: "sprints" }));
  });

  it("Ativar Sprints só para o gestor", () => {
    const aoAgir = barra([espaco()], true);
    fireEvent.click(screen.getByRole("button", { name: "Ativar Sprints em Equipe" }));
    expect(aoAgir).toHaveBeenCalledWith(expect.objectContaining({ tipo: "ativar-sprints" }));
  });

  it("a equipe não vê Ativar Sprints", () => {
    barra([espaco()], false);
    expect(screen.queryByRole("button", { name: "Ativar Sprints em Equipe" })).toBeNull();
  });
});
