import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Fotografia, PermissaoDoRegistro } from "../api/tipos";
import { ListaDeFotografias } from "./lista-de-fotografias";
import { PermissoesDosRegistros } from "./permissoes-dos-registros";
import { SeletorDeCliente } from "./seletor-de-cliente";

const servidor = setupServer(
  http.get("*/v1/historico/fotografias/:id/permissoes/eventos", () =>
    HttpResponse.json({ itens: [] }),
  ),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = "00000000-0000-4000-8000-000000000001";
const USUARIO = "00000000-0000-4000-8000-0000000000a1";
const ESPACO = "00000000-0000-4000-8000-0000000000e1";
const CLIENTE = "00000000-0000-4000-8000-0000000000c1";

const fotografia = (carregadaPorNome: string | null): Fotografia => ({
  id: ID,
  estado: "carregada",
  referencia: false,
  sha256: "a".repeat(64),
  fonte: "clickup",
  entidade: "tarefa",
  nomeArquivo: "tarefas.jsonl",
  md5: "b".repeat(32),
  tamanhoBytes: 10,
  linhas: 2,
  idsDistintos: 2,
  carregadaPor: USUARIO,
  carregadaPorNome,
  criadaEm: "2026-12-01T13:00:00Z",
});

const registro = (nomes: Partial<PermissaoDoRegistro>): PermissaoDoRegistro => ({
  idExterno: "exemplo1",
  espaco: { estado: "identificada", espacoId: ESPACO },
  area: { estado: "identificada", areas: ["juridico"] },
  cliente: { estado: "identificada", clienteId: CLIENTE },
  direcao: { estado: "identificada", restritaDirecao: false },
  visivelAEquipe: true,
  validadaPor: USUARIO,
  validadaEm: "2026-12-01T13:00:00Z",
  clienteTravado: false,
  ...nomes,
});

function montar(no: ReactNode) {
  render(<QueryClientProvider client={new QueryClient()}>{no}</QueryClientProvider>);
}

function permissoes(item: PermissaoDoRegistro) {
  servidor.use(
    http.get("*/v1/historico/fotografias/:id/permissoes", () =>
      HttpResponse.json({ itens: [item], versaoPermissoes: 1 }),
    ),
  );
  montar(<PermissoesDosRegistros id={ID} />);
}

describe("nomes no lugar do id", () => {
  it("lista de fotografias mostra quem carregou pelo nome", async () => {
    servidor.use(
      http.get("*/v1/historico/fotografias", () =>
        HttpResponse.json({ itens: [fotografia("Ana Exemplo")] }),
      ),
    );
    montar(<ListaDeFotografias aberta={undefined} aoAbrir={() => undefined} />);
    expect(await screen.findByText("Ana Exemplo")).toBeTruthy();
    expect(document.body.textContent).not.toContain(USUARIO);
  });

  it("usuário sem nome aparece como removido, nunca o id", async () => {
    servidor.use(
      http.get("*/v1/historico/fotografias", () =>
        HttpResponse.json({ itens: [fotografia(null)] }),
      ),
    );
    montar(<ListaDeFotografias aberta={undefined} aoAbrir={() => undefined} />);
    expect(await screen.findByText("nome indisponível")).toBeTruthy();
    expect(document.body.textContent).not.toContain(USUARIO);
  });

  it("permissões mostram espaço, cliente e quem validou pelo nome", async () => {
    permissoes(
      registro({
        espacoNome: "Exemplo Jurídico",
        clienteNome: "Cliente Exemplo",
        validadaPorNome: "Ana Exemplo",
      }),
    );
    expect(await screen.findByText("Exemplo Jurídico")).toBeTruthy();
    expect(screen.getByText("Cliente Exemplo")).toBeTruthy();
    expect(screen.getByText(/Ana Exemplo em 01\/12\/2026 10:00/)).toBeTruthy();
    for (const id of [USUARIO, ESPACO, CLIENTE])
      expect(document.body.textContent).not.toContain(id);
  });

  it("nomes nulos dizem o que aconteceu, sem o id", async () => {
    permissoes(registro({ espacoNome: null, clienteNome: null, validadaPorNome: null }));
    expect(await screen.findByText("espaço apagado")).toBeTruthy();
    expect(screen.getByText("cliente excluído")).toBeTruthy();
    expect(screen.getByText(/nome indisponível em/)).toBeTruthy();
    for (const id of [USUARIO, ESPACO, CLIENTE])
      expect(document.body.textContent).not.toContain(id);
  });
});

describe("cliente com processamento travado", () => {
  it("tabela marca o registro", async () => {
    permissoes(registro({ clienteNome: "Cliente Exemplo", clienteTravado: true }));
    expect(await screen.findByText("Processamento travado: só administradores")).toBeTruthy();
  });

  it("seletor avisa ao lado do nome e o cliente continua escolhível", async () => {
    const escolhas: string[] = [];
    servidor.use(
      http.get("*/v1/clientes", () =>
        HttpResponse.json({
          itens: [
            {
              id: CLIENTE,
              nome: "Cliente Exemplo",
              area: "civel",
              status: "em_andamento",
              processos: 0,
              processamentoAutorizado: false,
            },
          ],
          total: 1,
          pagina: 1,
          porPagina: 50,
        }),
      ),
    );
    montar(<SeletorDeCliente valor="" nome={undefined} aoEscolher={(id) => escolhas.push(id)} />);
    const botao = await screen.findByRole("button", {
      name: /Cliente Exemplo/,
    });
    expect(botao.textContent).toContain("Processamento travado: só administradores");
    fireEvent.click(botao);
    expect(escolhas).toEqual([CLIENTE]);
  });
});
