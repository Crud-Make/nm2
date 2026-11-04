import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Ligacao, LigacaoDetalhe } from "../api/ligacoes";
import { problemaDoAudio } from "../regras";
import { HistoricoDeLigacoes } from "./historico-de-ligacoes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const CONTATO = "0199a1f0-0000-7000-8000-000000000001";
const base = {
  contatoId: CONTATO,
  criadoEm: "2026-11-02T14:00:00Z",
  enviadoPor: "Ana",
  enviadoPorId: "u-ana",
};
const pronta: Ligacao = { ...base, id: "l1", estado: "pronto", resumo: "Pediu o andamento" };
const falhou: Ligacao = { ...base, id: "l2", estado: "falhou", motivo: "o serviço não respondeu" };
const ouvindo: Ligacao = { ...base, id: "l3", estado: "ouvindo" };
const naoGravada: Ligacao = {
  ...base,
  id: "l4",
  estado: "nao_gravada",
  motivo: "áudio curto demais",
};

function lista(ligacoes: Ligacao[]) {
  return http.get("*/v1/contatos/:id/ligacoes", () => HttpResponse.json(ligacoes));
}

function montar(usuario = { id: "u-bia", admin: false }) {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <HistoricoDeLigacoes contatoId={CONTATO} usuario={usuario} />
    </QueryClientProvider>,
  );
}

describe("HistoricoDeLigacoes", () => {
  it("vazio mostra a frase e o botão de enviar", async () => {
    servidor.use(lista([]));
    montar();
    expect(await screen.findByText("Nenhuma ligação registrada")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Enviar áudio da ligação" })).toBeTruthy();
  });

  it("erro oferece tentar de novo", async () => {
    servidor.use(
      http.get("*/v1/contatos/:id/ligacoes", () => new HttpResponse(null, { status: 503 })),
    );
    montar();
    expect(await screen.findByText("Não consegui carregar as ligações.")).toBeTruthy();
  });

  it("mostra cada estado com o motivo", async () => {
    servidor.use(lista([ouvindo, naoGravada, falhou]));
    montar();
    expect(await screen.findByText("Ouvindo…")).toBeTruthy();
    expect(screen.getByText("Não gravada")).toBeTruthy();
    expect(screen.getByText("· áudio curto demais")).toBeTruthy();
    expect(screen.getByText("Não ficou pronto")).toBeTruthy();
    expect(screen.getAllByRole("button", { name: "Gerar de novo" })).toHaveLength(1);
  });

  it("gerar de novo chama o reprocessar", async () => {
    let chamou = false;
    servidor.use(
      lista([falhou]),
      http.post("*/v1/ligacoes/l2/reprocessar", () => {
        chamou = true;
        return HttpResponse.json({ ...falhou, estado: "ouvindo" }, { status: 202 });
      }),
    );
    montar();
    fireEvent.click(await screen.findByRole("button", { name: "Gerar de novo" }));
    await waitFor(() => expect(chamou).toBe(true));
  });
});

describe("ParecerDaLigacao e envio", () => {
  it("abre o parecer com o prometido e a limitação", async () => {
    const detalhe: LigacaoDetalhe = {
      ...pronta,
      parecer: {
        limitacao: "Áudio com ruído no fim",
        oQueFoiPrometido: [{ oQue: "Enviar a cópia do processo", quando: "sexta" }],
        documentosPendentes: ["RG"],
      },
    };
    servidor.use(
      lista([pronta]),
      http.get("*/v1/ligacoes/l1", () => HttpResponse.json(detalhe)),
    );
    montar();
    fireEvent.click(await screen.findByText("Pediu o andamento"));
    expect(await screen.findByText("O escritório se comprometeu a")).toBeTruthy();
    expect(screen.getByText("Enviar a cópia do processo")).toBeTruthy();
    expect(screen.getByText("Áudio com ruído no fim")).toBeTruthy();
    expect(screen.getByText("RG")).toBeTruthy();
  });

  it("sem parecer diz que a gravação continua guardada", async () => {
    servidor.use(
      lista([pronta]),
      http.get("*/v1/ligacoes/l1", () => HttpResponse.json(pronta)),
    );
    montar();
    fireEvent.click(await screen.findByText("Pediu o andamento"));
    expect(
      await screen.findByText("Esta ligação não tem parecer. A gravação continua guardada."),
    ).toBeTruthy();
  });

  it("apagar só para quem subiu ou o admin", async () => {
    servidor.use(lista([pronta]));
    montar();
    await screen.findByText("Pediu o andamento");
    expect(screen.queryByRole("button", { name: "Apagar" })).toBeNull();
  });

  it("envia o áudio com Idempotency-Key e mostra a mensagem do 413", async () => {
    let chave: string | null = null;
    servidor.use(
      lista([]),
      http.post("*/v1/contatos/:id/ligacoes", ({ request }) => {
        chave = request.headers.get("Idempotency-Key");
        return HttpResponse.json({ title: "grande" }, { status: 413 });
      }),
    );
    montar({ id: "u-ana", admin: true });
    fireEvent.click(await screen.findByRole("button", { name: "Enviar áudio da ligação" }));
    const arquivo = new File(["x"], "ligacao.mp3", { type: "audio/mpeg" });
    fireEvent.change(screen.getByLabelText("Arquivo de áudio"), { target: { files: [arquivo] } });
    fireEvent.click(screen.getByRole("button", { name: "Enviar" }));
    expect(await screen.findByText("O áudio é grande demais (limite de 25 MB).")).toBeTruthy();
    expect(chave).toBeTruthy();
  });
});

describe("problemaDoAudio", () => {
  it("recusa formato fora da lista e acima de 25 MB antes de enviar", () => {
    expect(problemaDoAudio(new File(["x"], "a.pdf"))).toMatch("Formato não aceito");
    const grande = new File(["x"], "a.wav");
    Object.defineProperty(grande, "size", { value: 26 * 1024 * 1024 });
    expect(problemaDoAudio(grande)).toBe("O áudio é grande demais (limite de 25 MB).");
    expect(problemaDoAudio(new File(["x"], "a.OPUS"))).toBeUndefined();
  });
});
