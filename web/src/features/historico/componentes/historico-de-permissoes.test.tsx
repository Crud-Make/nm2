import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { EventoDePermissao, RetratoDePermissao } from "../api/tipos";
import { HistoricoDePermissoes } from "./historico-de-permissoes";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-4000-8000-000000000001";
const USUARIO = "00000000-0000-4000-8000-0000000000a1";
const antes: RetratoDePermissao = {
  espaco: { estado: "nao_identificada" },
  area: { estado: "identificada", areas: ["juridico"] },
  cliente: { estado: "liberada_admin" },
  direcao: { estado: "identificada", restritaDirecao: false },
  aRevisar: true,
};
const evento = (n: number, porNome: string | null): EventoDePermissao => ({
  id: `00000000-0000-4000-8000-00000000000${n}`,
  idExterno: `exemplo${n}`,
  origem: "validacao_lote",
  antes,
  depois: {
    ...antes,
    espaco: {
      estado: "identificada",
      espacoId: "00000000-0000-4000-8000-0000000000e1",
    },
    aRevisar: false,
  },
  versaoPermissoes: n,
  por: USUARIO,
  porNome,
  em: "2026-12-01T13:05:00Z",
});

function abrir(registro?: string) {
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <HistoricoDePermissoes id={ID} registro={registro} aoFiltrar={() => undefined} />
    </QueryClientProvider>,
  );
}

const rota = "*/v1/historico/fotografias/:id/permissoes/eventos";

describe("HistoricoDePermissoes", () => {
  it("mostra quando, quem, a origem e só as dimensões que mudaram; carrega mais pelo cursor", async () => {
    const cursores: (string | null)[] = [];
    servidor.use(
      http.get(rota, ({ request }) => {
        const cursor = new URL(request.url).searchParams.get("cursor");
        cursores.push(cursor);
        return cursor === null
          ? HttpResponse.json({
              itens: [evento(1, "Ana Exemplo")],
              proximoCursor: "c2",
            })
          : HttpResponse.json({ itens: [evento(2, null)] });
      }),
    );
    abrir();
    expect(await screen.findByText("Ana Exemplo")).toBeTruthy();
    expect(screen.getByText(/01\/12\/2026 10:05/)).toBeTruthy();
    expect(screen.getAllByText(/Validação em lote/).length).toBe(1);
    expect(screen.getAllByText("Espaço: Não identificada → Identificada").length).toBe(1);
    expect(screen.getAllByText("A revisar: sim → não").length).toBe(1);
    expect(screen.queryByText(/^Área:/)).toBeNull();
    expect(screen.queryByText(/^Cliente:/)).toBeNull();
    expect(screen.queryByText(/^Direção:/)).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Carregar mais" }));
    expect(await screen.findByText("nome indisponível")).toBeTruthy();
    expect(cursores).toEqual([null, "c2"]);
    expect(document.body.textContent).not.toContain(USUARIO);
    expect(screen.queryByRole("button", { name: "Carregar mais" })).toBeNull();
  });

  it("filtra por registro", async () => {
    const pedidos: (string | null)[] = [];
    servidor.use(
      http.get(rota, ({ request }) => {
        pedidos.push(new URL(request.url).searchParams.get("idExterno"));
        return HttpResponse.json({ itens: [] });
      }),
    );
    abrir("exemplo9");
    expect(
      await screen.findByText("Nenhuma alteração de permissão no registro exemplo9"),
    ).toBeTruthy();
    expect(pedidos).toEqual(["exemplo9"]);
  });

  it("vazio diz que a fotografia não teve alteração", async () => {
    servidor.use(http.get(rota, () => HttpResponse.json({ itens: [] })));
    abrir();
    expect(await screen.findByText("Nenhuma alteração de permissão nesta fotografia")).toBeTruthy();
  });

  it("erro mostra a frase e o tentar de novo", async () => {
    servidor.use(http.get(rota, () => HttpResponse.json({ title: "x" }, { status: 403 })));
    abrir();
    expect(await screen.findByText("Só administrador vê o histórico do ClickUp.")).toBeTruthy();
    expect(screen.getByRole("button", { name: "Tentar de novo" })).toBeTruthy();
  });
});
