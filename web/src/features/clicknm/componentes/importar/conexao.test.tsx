import { fireEvent, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { describe, expect, it } from "vitest";

import {
  BASE,
  CADASTRADA,
  TOKEN,
  abrir,
  botao,
  clicar,
  conexao,
  importacao,
  ligarServidor,
  lista,
  papel,
  uma,
} from "../../teste/importacao";

const montar = ligarServidor();
const ROTA = `${BASE}/conexao`;
const SEM = { cadastrada: false };

const campo = () => screen.findByLabelText<HTMLInputElement>("Token pessoal do ClickUp");

describe("token do ClickUp cadastrado pelo administrador", () => {
  it("cadastra, limpa o campo, não guarda o token em lugar nenhum e abre a escolha", async () => {
    const corpos: unknown[] = [];
    const tela = montar([
      lista([]),
      conexao(SEM),
      http.put(ROTA, async ({ request }) => {
        corpos.push(await request.json());
        return HttpResponse.json(CADASTRADA);
      }),
    ]);
    await abrir();
    const token = await campo();
    expect(token.type).toBe("password");
    expect(token.autocomplete).toBe("off");
    screen.getByText(/quem tem acesso a tudo/);
    expect(botao("Conferir e guardar").disabled).toBe(true);
    expect(screen.queryByText("Workspace do ClickUp")).toBeNull();
    fireEvent.change(token, { target: { value: ` ${TOKEN} ` } });
    await clicar("Conferir e guardar");
    await screen.findByText(
      /Token cadastrado, final a1b2, por Pessoa de exemplo em 05\/11\/2026.*09:00/,
    );
    await screen.findByText("Workspace do ClickUp");
    expect(corpos).toEqual([{ token: TOKEN }]);
    expect(token.isConnected).toBe(false);
    expect(tela.noCache()).not.toContain(TOKEN);
    expect(window.location.href).not.toContain(TOKEN);
    expect(JSON.stringify({ ...localStorage, ...sessionStorage })).not.toContain(TOKEN);
  });

  it("token recusado e ClickUp fora aparecem perto do campo, que fica vazio", async () => {
    let status = 422;
    const tela = montar([
      lista([]),
      conexao(SEM),
      http.put(ROTA, () => HttpResponse.json({ status, title: "recusado" }, { status })),
    ]);
    await abrir();
    const token = await campo();
    fireEvent.change(token, { target: { value: TOKEN } });
    await clicar("Conferir e guardar");
    await screen.findByText(/O ClickUp recusou o token/);
    expect(token.value).toBe("");
    expect(tela.noCache()).not.toContain(TOKEN);
    status = 502;
    fireEvent.change(token, { target: { value: TOKEN } });
    await clicar("Conferir e guardar");
    await screen.findByText(/o token não foi guardado/);
  });
});

describe("trocar e remover o token do ClickUp", () => {
  it("troca o token e relê os workspaces com o novo", async () => {
    let leituras = 0;
    montar([
      lista([]),
      http.post(`${BASE}/workspaces`, () => {
        leituras += 1;
        return HttpResponse.json({ itens: [] });
      }),
      http.put(ROTA, () =>
        HttpResponse.json({
          ...CADASTRADA,
          tokenFinal: "z9y8",
          cadastradaEm: "2026-11-07T12:00:00Z",
        }),
      ),
    ]);
    await abrir();
    await screen.findByText("O token cadastrado não vê nenhum workspace.");
    await clicar("Trocar token");
    fireEvent.change(await campo(), { target: { value: TOKEN } });
    await clicar("Conferir e guardar");
    await screen.findByText(/final z9y8/);
    await waitFor(() => expect(leituras).toBe(2));
    expect(screen.queryByLabelText("Token pessoal do ClickUp")).toBeNull();
  });

  it("remove só depois de confirmar, avisa o que apaga e trata a importação rodando", async () => {
    let status = 409;
    let pedidos = 0;
    montar([
      lista([]),
      http.delete(ROTA, () => {
        pedidos += 1;
        return status === 409
          ? HttpResponse.json({ status, title: "ativa" }, { status })
          : new HttpResponse(null, { status });
      }),
    ]);
    await abrir();
    await clicar("Remover token");
    screen.getByText(/apaga os tokens guardados nas importações/);
    expect(document.activeElement).toBe(botao("Cancelar"));
    expect(pedidos).toBe(0);
    await clicar("Confirmar e remover");
    await screen.findByText(/Espere terminar para remover/);
    status = 204;
    await clicar("Confirmar e remover");
    await campo();
    expect(screen.queryByText("Workspace do ClickUp")).toBeNull();
  });
});

describe("token do ClickUp visto pelo gestor", () => {
  it("sem cadastro, pede ao administrador", async () => {
    montar([lista([]), conexao(SEM), papel("gestor")]);
    await abrir();
    await screen.findByText("Peça ao administrador para cadastrar o token.");
    expect(screen.queryByLabelText("Token pessoal do ClickUp")).toBeNull();
  });

  it("com cadastro, usa sem ver os botões", async () => {
    montar([lista([]), papel("gestor")]);
    await abrir();
    await screen.findByText(/Token cadastrado, final a1b2/);
    await screen.findByText("Workspace do ClickUp");
    expect(screen.queryByRole("button", { name: "Trocar token" })).toBeNull();
    expect(screen.queryByRole("button", { name: "Remover token" })).toBeNull();
  });

  it("erro ao ler a conexão deixa tentar de novo", async () => {
    let falha = true;
    montar([
      lista([]),
      http.get(ROTA, () =>
        falha ? new HttpResponse(null, { status: 500 }) : HttpResponse.json(CADASTRADA),
      ),
    ]);
    await abrir();
    await screen.findByText("Não foi possível ver o token cadastrado.");
    falha = false;
    await clicar("Tentar de novo");
    await screen.findByText(/Token cadastrado, final a1b2/);
  });

  it("sem token, a importação concluída não roda de novo", async () => {
    const concluida = importacao({ estado: "concluida" });
    montar([lista([concluida]), uma(concluida), conexao(SEM)]);
    await abrir();
    await clicar(/Workspace de exemplo/);
    await screen.findByRole("button", { name: "Reler tudo" });
    expect(botao("Reler tudo").disabled).toBe(true);
    expect(botao("Trazer o que mudou").disabled).toBe(true);
  });
});
