import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Informe } from "../api/informes";
import { InformeDaEquipe } from "./informe-da-equipe";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "0199a1f0-0000-7000-8000-000000000001";
const urgente: Informe = {
  id: ID,
  texto: "Equipe: fazer com prioridade o habeas corpus do Fernando",
  prioridade: "urgente",
  autorNome: "Thiago",
  criadoEm: "2026-12-17T12:30:00Z",
};
const normal: Informe = {
  id: "0199a1f0-0000-7000-8000-000000000002",
  texto: "Reunião de equipe na sexta às 9h",
  prioridade: "normal",
  autorNome: "",
  criadoEm: "2026-12-18T12:00:00Z",
};

function montar(admin: boolean) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <InformeDaEquipe admin={admin} />
    </QueryClientProvider>,
  );
}

function listar(itens: Informe[]) {
  return http.get("*/v1/informes", () => HttpResponse.json(itens));
}

describe("Quadro de informes do atendente", () => {
  it("lê as notas na ordem do servidor, com etiqueta e sem botões", async () => {
    servidor.use(listar([urgente, normal]));
    montar(false);
    expect(await screen.findByText(urgente.texto)).toBeTruthy();
    const notas = screen.getAllByRole("listitem");
    expect(notas.map((n) => within(n).getByText(/^(Urgente|Normal)$/).textContent)).toEqual([
      "Urgente",
      "Normal",
    ]);
    expect(screen.getByText("Thiago")).toBeTruthy();
    expect(screen.getByText(/17\/12 09:30/)).toBeTruthy();
    expect(screen.getByText("Equipe")).toBeTruthy();
    expect(screen.getByText("2 ativos")).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("quadro vazio diz que não há informe", async () => {
    servidor.use(listar([]));
    montar(false);
    expect(await screen.findByText("Nenhum informe para a equipe agora.")).toBeTruthy();
    expect(screen.queryByRole("button")).toBeNull();
  });

  it("erro ao carregar explica e oferece tentar de novo", async () => {
    servidor.use(http.get("*/v1/informes", () => new HttpResponse(null, { status: 503 })));
    montar(false);
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível carregar os informes",
    );
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});

describe("Quadro de informes do admin", () => {
  it("publica com prioridade escolhida e Idempotency-Key", async () => {
    let corpo: unknown = null;
    let chave: string | null = null;
    servidor.use(
      listar([]),
      http.post("*/v1/informes", async ({ request }) => {
        corpo = await request.json();
        chave = request.headers.get("Idempotency-Key");
        return HttpResponse.json(urgente, { status: 201 });
      }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Novo informe" }));
    fireEvent.change(screen.getByLabelText("Texto do informe"), {
      target: { value: urgente.texto },
    });
    expect(screen.getByText(`${urgente.texto.length}/500`)).toBeTruthy();
    fireEvent.click(screen.getByRole("radio", { name: "Extremamente urgente" }));
    fireEvent.click(screen.getByRole("button", { name: "Publicar informe" }));
    await waitFor(() =>
      expect(corpo).toEqual({ texto: urgente.texto, prioridade: "extremamente_urgente" }),
    );
    expect(chave).toMatch(/^[0-9a-f-]{36}$/);
    await waitFor(() => expect(screen.queryByLabelText("Texto do informe")).toBeNull());
  });

  it("mostra o 422 junto do campo", async () => {
    servidor.use(
      listar([]),
      http.post("*/v1/informes", () =>
        HttpResponse.json({ title: "texto inválido", status: 422 }, { status: 422 }),
      ),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Novo informe" }));
    fireEvent.change(screen.getByLabelText("Texto do informe"), { target: { value: "x" } });
    fireEvent.click(screen.getByRole("button", { name: "Publicar informe" }));
    expect((await screen.findByRole("alert")).textContent).toContain("de 1 a 500 caracteres");
  });

  it("altera texto e prioridade na própria nota", async () => {
    let corpo: unknown = null;
    let alvo = "";
    servidor.use(
      listar([urgente]),
      http.patch("*/v1/informes/:id", async ({ request, params }) => {
        corpo = await request.json();
        alvo = String(params.id);
        return HttpResponse.json({ ...urgente, prioridade: "pode_esperar" });
      }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Alterar" }));
    const campo = screen.getByLabelText("Texto do informe") as HTMLTextAreaElement;
    expect(campo.value).toBe(urgente.texto);
    expect((screen.getByRole("radio", { name: "Urgente" }) as HTMLInputElement).checked).toBe(true);
    fireEvent.change(campo, { target: { value: "Habeas corpus protocolado" } });
    fireEvent.click(screen.getByRole("radio", { name: "Pode esperar" }));
    fireEvent.click(screen.getByRole("button", { name: "Salvar alteração" }));
    await waitFor(() =>
      expect(corpo).toEqual({ texto: "Habeas corpus protocolado", prioridade: "pode_esperar" }),
    );
    expect(alvo).toBe(ID);
  });

  it("encerra depois de confirmar", async () => {
    let encerrado = "";
    servidor.use(
      listar([urgente]),
      http.post("*/v1/informes/:id/encerrar", ({ params }) => {
        encerrado = String(params.id);
        return new HttpResponse(null, { status: 204 });
      }),
    );
    montar(true);
    fireEvent.click(await screen.findByRole("button", { name: "Encerrar" }));
    expect(screen.getByText("Encerrar este informe?")).toBeTruthy();
    fireEvent.click(screen.getByRole("button", { name: "Sim" }));
    await waitFor(() => expect(encerrado).toBe(ID));
  });
});
