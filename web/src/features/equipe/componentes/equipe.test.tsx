import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Colaborador } from "../api/equipe";
import { TelaDaEquipe } from "./tela-da-equipe";

const ANA: Colaborador = {
  id: "00000000-0000-7000-8000-000000000001",
  nome: "Ana Lima",
  papel: "admin",
  areas: [],
};
const BRUNO: Colaborador = {
  id: "00000000-0000-7000-8000-000000000002",
  nome: "Bruno Costa",
  papel: "gestor",
  areas: [],
};
const CARLA: Colaborador = {
  id: "00000000-0000-7000-8000-000000000003",
  nome: "Carla Dias",
  papel: "atendente",
  areas: [],
};

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <TelaDaEquipe admin={false} />
    </QueryClientProvider>,
  );
}

function usuarios(itens: Colaborador[]) {
  return http.get("*/v1/usuarios", () => HttpResponse.json({ itens }));
}

function tarefas(totais: Record<string, number>) {
  return http.get("*/v1/tarefas", ({ request }) => {
    const url = new URL(request.url);
    if (url.searchParams.get("status") !== "concluida") {
      return HttpResponse.json({ itens: [], total: 0 });
    }
    const id = url.searchParams.get("responsavel") ?? "";
    return HttpResponse.json({ itens: [], total: totais[id] ?? 0 });
  });
}

describe("leitura da equipe", () => {
  it("lista nome, cargo e tarefas concluídas do responsável", async () => {
    servidor.use(
      usuarios([ANA, BRUNO, CARLA]),
      tarefas({ [ANA.id]: 2, [BRUNO.id]: 0, [CARLA.id]: 4 }),
    );
    montar();
    expect(await screen.findByText("Ana Lima")).toBeTruthy();
    expect(screen.getByRole("heading", { name: "Equipe" })).toBeTruthy();
    expect(screen.getByText("Administrador")).toBeTruthy();
    expect(screen.getByText("Bruno Costa")).toBeTruthy();
    expect(screen.getByText("Gestor")).toBeTruthy();
    expect(screen.getByText("Carla Dias")).toBeTruthy();
    expect(screen.getByText("Colaborador")).toBeTruthy();
    expect(await screen.findByText("2")).toBeTruthy();
    expect(screen.getByText("0")).toBeTruthy();
    expect(screen.getByText("4")).toBeTruthy();
    expect(
      screen.queryByRole("button", { name: "Adicionar colaborador" }),
    ).toBeNull();
    expect(screen.queryByTitle("ainda não disponível")).toBeNull();
  });

  it("não mostra e-mail mesmo que a resposta traga", async () => {
    servidor.use(
      http.get("*/v1/usuarios", () =>
        HttpResponse.json({ itens: [{ ...ANA, email: "ana@exemplo.com" }] }),
      ),
      tarefas({ [ANA.id]: 1 }),
    );
    montar();
    expect(await screen.findByText("Ana Lima")).toBeTruthy();
    expect(screen.queryByText("ana@exemplo.com")).toBeNull();
  });

  it("busca por nome sem diferenciar maiúscula", async () => {
    servidor.use(usuarios([ANA, BRUNO, CARLA]), tarefas({}));
    montar();
    const campo = await screen.findByRole("searchbox", {
      name: "Buscar colaborador",
    });
    await screen.findByText("Carla Dias");
    fireEvent.change(campo, { target: { value: "AnA" } });
    expect(screen.getByText("Ana Lima")).toBeTruthy();
    expect(screen.queryByText("Bruno Costa")).toBeNull();
    expect(screen.queryByText("Carla Dias")).toBeNull();
    fireEvent.change(campo, { target: { value: "zzz" } });
    expect(screen.getByText("Nenhum colaborador encontrado")).toBeTruthy();
  });

  it("escritório sem colaboradores mostra o vazio", async () => {
    servidor.use(usuarios([]));
    montar();
    expect(
      await screen.findByText("Nenhum colaborador encontrado"),
    ).toBeTruthy();
  });

  it("nome vazio vira Sem nome", async () => {
    servidor.use(usuarios([{ ...ANA, nome: " " }]), tarefas({ [ANA.id]: 0 }));
    montar();
    expect(await screen.findByText("Sem nome")).toBeTruthy();
    expect(screen.getByText("Administrador")).toBeTruthy();
  });
});

describe("estados da equipe", () => {
  it("enquanto carrega mostra o esqueleto da grade", async () => {
    servidor.use(http.get("*/v1/usuarios", () => delay("infinite")));
    montar();
    expect(
      await screen.findByRole("status", { name: "Carregando a equipe" }),
    ).toBeTruthy();
  });

  it("erro ao listar oferece tentar de novo", async () => {
    let chamadas = 0;
    servidor.use(
      http.get("*/v1/usuarios", () => {
        chamadas += 1;
        if (chamadas === 1) return new HttpResponse(null, { status: 500 });
        return HttpResponse.json({ itens: [ANA] });
      }),
      tarefas({ [ANA.id]: 1 }),
    );
    montar();
    expect(
      await screen.findByText(
        "Não foi possível carregar a equipe. Tente de novo.",
      ),
    ).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Ana Lima")).toBeTruthy();
  });

  it("sem a contagem na API mostra travessão e ainda não disponível", async () => {
    servidor.use(
      usuarios([ANA, BRUNO]),
      http.get("*/v1/tarefas", () => new HttpResponse(null, { status: 500 })),
    );
    montar();
    expect(await screen.findByText("Ana Lima")).toBeTruthy();
    expect(await screen.findAllByTitle("ainda não disponível")).toHaveLength(2);
    expect(screen.queryByText("0")).toBeNull();
  });
});
