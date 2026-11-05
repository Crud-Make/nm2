import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import { detalheDeExemplo, handlersBasicos } from "../teste/dados";
import { PaginaDaAudiencia } from "./pagina-da-audiencia";
import { TelaDeAudiencias } from "./tela-de-audiencias";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = detalheDeExemplo.id;

function comCliente(no: React.ReactNode) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

async function abrirAba(rotulo: string) {
  servidor.use(
    http.get(`*/v1/audiencias/${ID}`, () => HttpResponse.json(detalheDeExemplo)),
    ...handlersBasicos(),
  );
  comCliente(<PaginaDaAudiencia id={ID} aoVoltar={() => undefined} />);
  fireEvent.click(await screen.findByRole("tab", { name: rotulo }));
}

describe("abas da 033-C/D", () => {
  it("acordo salva com Idempotency-Key e mostra a mensagem do NM ONE", async () => {
    let corpo: unknown;
    let chave: string | null = null;
    servidor.use(
      http.put(`*/v1/audiencias/${ID}/acordo`, async ({ request }) => {
        chave = request.headers.get("Idempotency-Key");
        corpo = await request.json();
        return HttpResponse.json(detalheDeExemplo.acordo);
      }),
    );
    await abrirAba("Acordo");
    fireEvent.change(screen.getByLabelText("Cliente possui proposta de acordo?"), {
      target: { value: "sim" },
    });
    fireEvent.change(screen.getByLabelText("Valor mínimo aceitável (R$)"), {
      target: { value: "5000" },
    });
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByText("Dados do acordo salvos!")).toBeTruthy();
    expect(chave).toBeTruthy();
    expect(corpo).toEqual({
      possuiProposta: true,
      clienteAutorizaNegociacao: null,
      valorMinimo: 5000,
      valorMaximo: null,
      observacoes: null,
    });
  });

  it("acordo mostra o 422 do mínimo acima do máximo", async () => {
    servidor.use(
      http.put(`*/v1/audiencias/${ID}/acordo`, () =>
        HttpResponse.json(
          { title: "O valor mínimo não pode passar do máximo", status: 422 },
          { status: 422 },
        ),
      ),
    );
    await abrirAba("Acordo");
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "O valor mínimo não pode passar do máximo",
    );
  });

  it("pós-audiência salva e a tarefa fica desligada com o motivo", async () => {
    servidor.use(
      http.put(`*/v1/audiencias/${ID}/pos-audiencia`, async ({ request }) =>
        HttpResponse.json(await request.json()),
      ),
    );
    await abrirAba("Pós-Audiência");
    const tarefa = screen.getByRole("button", { name: "Criar tarefa com este prazo" });
    expect(tarefa.hasAttribute("disabled")).toBe(true);
    expect(tarefa.getAttribute("title")).toMatch(/Tarefas/);
    fireEvent.click(screen.getByRole("button", { name: "Salvar" }));
    expect(await screen.findByText("Registro pós-audiência salvo!")).toBeTruthy();
  });

  it("análise: só cartões Fase 2, sem o de testemunha na conciliação", async () => {
    await abrirAba("Análise & IA");
    expect(screen.getAllByText("Fase 2").length).toBe(4);
    expect(screen.queryByText("Relatório de Reunião com Testemunha")).toBeNull();
  });
});

describe("aba Documentos (rol de testemunhas)", () => {
  it("documentos: sem modelo do rol o botão fica desligado e a lista vazia", async () => {
    servidor.use(
      http.get("*/v1/documentos-producao", () => HttpResponse.json({ itens: [] })),
      http.get("*/v1/modelos-producao", () => HttpResponse.json({ itens: [] })),
    );
    await abrirAba("Documentos");
    expect(await screen.findByText("Nenhum documento vinculado a esta audiência")).toBeTruthy();
    const rol = screen.getByRole("button", { name: "Gerar Rol de Testemunhas" });
    await waitFor(() => expect(rol.getAttribute("title")).toMatch(/Rol de Testemunhas/));
    expect(rol.hasAttribute("disabled")).toBe(true);
    const tarefa = screen.getByRole("button", { name: "Criar tarefa para protocolo" });
    expect(tarefa.hasAttribute("disabled")).toBe(true);
  });

  it("documentos: gera o rol ligado à audiência e lista o documento", async () => {
    let corpo: unknown;
    let filtro: string | null = null;
    const doc = {
      id: "0190a000-0000-7000-8000-0000000000d1",
      tipo: "documento",
      nome: "Rol de Testemunhas",
      conteudo: "",
      status: "rascunho",
      versao: 1,
      audienciaId: ID,
      criadoEm: "2026-11-05T12:00:00Z",
      atualizadoEm: "2026-11-05T12:00:00Z",
    };
    let itens: unknown[] = [];
    servidor.use(
      http.get("*/v1/documentos-producao", ({ request }) => {
        filtro = new URL(request.url).searchParams.get("audienciaId");
        return HttpResponse.json({ itens });
      }),
      http.get("*/v1/modelos-producao", () =>
        HttpResponse.json({ itens: [{ id: "m1", nome: "Rol de Testemunhas" }] }),
      ),
      http.post("*/v1/documentos-producao", async ({ request }) => {
        corpo = await request.json();
        itens = [doc];
        return HttpResponse.json(doc, { status: 201 });
      }),
    );
    await abrirAba("Documentos");
    const rol = screen.getByRole("button", { name: "Gerar Rol de Testemunhas" });
    await waitFor(() => expect(rol.hasAttribute("disabled")).toBe(false));
    fireEvent.click(rol);
    expect(await screen.findByText(/Rol de testemunhas gerado/)).toBeTruthy();
    expect(await screen.findByText("Rol de Testemunhas")).toBeTruthy();
    expect(filtro).toBe(ID);
    expect(corpo).toEqual({
      modeloId: "m1",
      clienteId: detalheDeExemplo.cliente.id,
      processoId: detalheDeExemplo.processoId,
      audienciaId: ID,
    });
  });

  it("documentos: falha ao listar mostra o erro com tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/documentos-producao", () => new HttpResponse(null, { status: 500 })),
      http.get("*/v1/modelos-producao", () => HttpResponse.json({ itens: [] })),
    );
    await abrirAba("Documentos");
    expect(await screen.findByText(/Não foi possível carregar os documentos/)).toBeTruthy();
  });
});

describe("Importar pauta", () => {
  it("exige sistema e PDF, envia multipart e avisa que a leitura não está ativa", async () => {
    let enviado = "";
    servidor.use(
      ...handlersBasicos(),
      http.post("*/v1/pautas-audiencia", async ({ request }) => {
        enviado = await request.text();
        return HttpResponse.json({}, { status: 201 });
      }),
    );
    comCliente(<TelaDeAudiencias aoAbrir={() => undefined} />);
    fireEvent.click(screen.getByRole("button", { name: "Importar pauta" }));
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Selecione o sistema");
    fireEvent.change(screen.getByLabelText("Sistema *"), { target: { value: "TRT5" } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect((await screen.findByRole("alert")).textContent).toBe("Anexe o PDF da pauta");
    const pdf = new File(["%PDF-1.4"], "pauta.pdf", { type: "application/pdf" });
    fireEvent.change(screen.getByLabelText("PDF da pauta *"), { target: { files: [pdf] } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText(/leitura automática por IA ainda não está ativa/)).toBeTruthy();
    await waitFor(() => expect(enviado).toMatch(/name="sistema"\r\n\r\nTRT5/));
    expect(enviado).toMatch(/name="mesReferencia"\r\n\r\n\d{4}-\d{2}\r\n/);
  });
});
