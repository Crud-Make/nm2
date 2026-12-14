import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { RespostaRapida } from "../../api/respostas-rapidas";
import { criarHandlersDaAgenda } from "@/features/agenda/mocks";

import { criarConversas } from "../../mocks/dados";
import { criarHandlersDaCaixa } from "../../mocks/handlers";
import { PainelDaConversa } from "../conversa/painel-da-conversa";

// c-beatriz: WhatsApp, assumida pela Ana, janela aberta, contato "Ana Beatriz Rocha"
const eu = { id: "0199a1f0-0000-7000-8000-000000000001", nome: "Ana Lima" };
const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

function resposta(
  titulo: string,
  atalho: string,
  texto: string,
): RespostaRapida {
  const quando = "2026-11-18T12:00:00Z";
  return {
    id: titulo,
    titulo,
    atalho,
    texto,
    compartilhada: true,
    criadaEm: quando,
    atualizadaEm: quando,
  };
}

const RESPOSTAS = [
  resposta(
    "Documentos pedidos",
    "docs",
    "Olá {{primeiro_nome}}, envie RG e CPF.",
  ),
  resposta("Endereço", "end", "Rua X, 10. Até breve, {{ nome }}."),
];
const lista = (itens: RespostaRapida[]) =>
  http.get("*/v1/respostas-rapidas", () => HttpResponse.json({ itens }));

async function abrir(...extras: Parameters<typeof servidor.use>) {
  servidor.use(
    ...extras,
    ...criarHandlersDaCaixa({ eu }),
    ...criarHandlersDaAgenda(),
  );
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <PainelDaConversa
        conversaId="c-beatriz"
        euId={eu.id}
        euNome={eu.nome}
        admin={false}
        aoVoltar={() => {}}
      />
    </QueryClientProvider>,
  );
  return (await screen.findByRole("textbox", {
    name: "Mensagem",
  })) as HTMLTextAreaElement;
}

const digitar = (campo: HTMLElement, valor: string) =>
  fireEvent.change(campo, { target: { value: valor } });

describe("respostas rápidas no campo", () => {
  it("/ filtra por atalho, setas e Enter trocam o campo com o nome e nada é enviado", async () => {
    let enviadas = 0;
    const campo = await abrir(
      lista(RESPOSTAS),
      http.post("*/v1/conversas/:id/mensagens", () => {
        enviadas += 1;
        return undefined;
      }),
    );
    digitar(campo, "/");
    expect(await screen.findAllByRole("option")).toHaveLength(2);
    digitar(campo, "/END");
    expect(screen.getAllByRole("option")).toHaveLength(1);
    digitar(campo, "/");
    await screen.findAllByRole("option");
    fireEvent.keyDown(campo, { key: "ArrowDown" });
    fireEvent.keyDown(campo, { key: "Enter" });
    expect(campo.value).toBe("Rua X, 10. Até breve, Ana Beatriz Rocha.");
    expect(campo.selectionStart).toBe(campo.value.length);
    expect(screen.queryByRole("listbox")).toBeNull();
    expect(enviadas).toBe(0);
  });

  it("Esc fecha o menu e o clique escolhe", async () => {
    const campo = await abrir(lista(RESPOSTAS));
    digitar(campo, "/doc");
    fireEvent.keyDown(campo, { key: "Escape" });
    expect(screen.queryByRole("listbox")).toBeNull();
    digitar(campo, "/do");
    fireEvent.click(
      await screen.findByRole("option", { name: /Documentos pedidos/ }),
    );
    expect(campo.value).toBe("Olá Ana, envie RG e CPF.");
  });

  it("contato sem nome: o literal fica e aparece o aviso", async () => {
    const semNome = criarConversas().find((c) => c.id === "c-beatriz");
    const conversa = {
      ...semNome,
      contato: { id: "k", nome: "Contato 5431@lid" },
      janelaAbertaAte: new Date(Date.now() + 3_600_000).toISOString(),
    };
    const campo = await abrir(
      lista(RESPOSTAS),
      http.get("*/v1/conversas/c-beatriz", () => HttpResponse.json(conversa)),
    );
    digitar(campo, "/docs");
    fireEvent.click(await screen.findByRole("option"));
    expect(campo.value).toBe("Olá {{primeiro_nome}}, envie RG e CPF.");
    expect(
      screen.getByText("Contato sem nome. Edite antes de enviar"),
    ).toBeTruthy();
  });

  it("sem resposta cadastrada e falha de leitura com Tentar de novo", async () => {
    let falhar = true;
    const campo = await abrir(
      http.get("*/v1/respostas-rapidas", () =>
        falhar ? HttpResponse.error() : HttpResponse.json({ itens: [] }),
      ),
    );
    digitar(campo, "/");
    expect(await screen.findByText("Não deu para carregar.")).toBeTruthy();
    falhar = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(
      await screen.findByText(
        "Nenhuma resposta rápida. Crie em Configurações.",
      ),
    ).toBeTruthy();
    digitar(campo, "/ ok");
    expect(screen.queryByText(/Nenhuma resposta rápida/)).toBeNull();
  });
});
