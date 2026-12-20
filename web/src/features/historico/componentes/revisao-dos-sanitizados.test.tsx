import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { RegistroEmRevisao } from "../api/tipos";
import { AVISO_DO_ORIGINAL, RevisaoDosSanitizados } from "./revisao-dos-sanitizados";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-4000-8000-000000000001";
const registro = (idExterno: string): RegistroEmRevisao => ({
  idExterno,
  linha: 4,
  titulo: "Tarefa de exemplo",
  camposSanitizados: ["metadados_parciais.lista[1]", "titulo"],
  trechos: [
    { campo: "metadados_parciais.lista[1]", valorSanitizado: "acesso [credencial removida]" },
    { campo: "titulo", valorSanitizado: null },
  ],
  aRevisar: true,
  ultimaRevisao: null,
});

function abrir(status = 200) {
  const corpos: unknown[] = [];
  const situacoes: (string | null)[] = [];
  servidor.use(
    http.get("*/v1/historico/fotografias/:id/revisao", ({ request }) => {
      situacoes.push(new URL(request.url).searchParams.get("situacao"));
      return HttpResponse.json({
        itens: [registro("exemplo1"), registro("exemplo2")],
        versaoPermissoes: 9,
      });
    }),
    http.post("*/v1/historico/fotografias/:id/revisao", async ({ request }) => {
      corpos.push(await request.json());
      return status === 200
        ? HttpResponse.json({ revisados: 2, versaoPermissoes: 10 })
        : HttpResponse.json({ title: "versão" }, { status });
    }),
  );
  render(
    <QueryClientProvider client={new QueryClient()}>
      <RevisaoDosSanitizados id={ID} />
    </QueryClientProvider>,
  );
  return { corpos, situacoes };
}

async function decidir(motivo: string) {
  fireEvent.click(await screen.findByLabelText("Selecionar a página"));
  fireEvent.click(screen.getByLabelText("Liberar"));
  fireEvent.change(screen.getByLabelText("Motivo"), { target: { value: motivo } });
  fireEvent.click(screen.getByRole("button", { name: "Revisar 2 registro(s)" }));
}

describe("RevisaoDosSanitizados", () => {
  it("mostra só a cópia mascarada e nada pede o original", async () => {
    const { situacoes } = abrir();
    expect((await screen.findAllByText("acesso [credencial removida]")).length).toBe(2);
    expect(screen.getByText(AVISO_DO_ORIGINAL)).toBeTruthy();
    expect(screen.getAllByText("titulo").length).toBe(2);
    expect(screen.getAllByText("valor não encontrado").length).toBe(2);
    expect(situacoes).toEqual(["a_revisar"]);
    const acoes = [...screen.getAllByRole("button"), ...screen.queryAllByRole("link")];
    for (const a of acoes) expect(a.textContent ?? "").not.toMatch(/original/i);
  });

  it("exige motivo de ao menos 5 caracteres e não envia", async () => {
    const { corpos } = abrir();
    await decidir("ok");
    expect(screen.getByRole("alert").textContent).toContain("ao menos 5 caracteres");
    expect(screen.queryByRole("button", { name: /Confirmar/ })).toBeNull();
    expect(corpos).toEqual([]);
  });

  it("confirma e envia o lote com a versão lida", async () => {
    const { corpos } = abrir();
    await decidir("  conferido com o dono da conta  ");
    fireEvent.click(screen.getByRole("button", { name: "Confirmar: Liberar" }));
    expect(await screen.findByText("2 registro(s) revisados.")).toBeTruthy();
    expect(corpos).toEqual([
      {
        idsExternos: ["exemplo1", "exemplo2"],
        decisao: "liberar",
        motivo: "conferido com o dono da conta",
        versaoPermissoes: 9,
      },
    ]);
  });

  it("409 mostra o aviso e o botão Recarregar", async () => {
    abrir(409);
    await decidir("conferido com o dono");
    fireEvent.click(screen.getByRole("button", { name: "Confirmar: Liberar" }));
    expect(await screen.findByText(/Outra pessoa mudou as permissões/)).toBeTruthy();
    expect(screen.getByRole("button", { name: "Recarregar" })).toBeTruthy();
  });
});
