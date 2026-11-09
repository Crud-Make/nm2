import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { http, HttpResponse, type RequestHandler } from "msw";
import { setupServer } from "msw/node";
import type { ReactNode } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { CampoEmVigor, ValorCampo } from "../../api/campos-valores";
import { LISTA, PESSOA, TAREFA, ficha } from "../../teste/dados";
import { NovaSubtarefa } from "./nova-subtarefa";
import { SecaoCampos } from "./secao-campos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ID = (n: number) => `ca000000-0000-4000-8000-00000000000${n}`;
const OPCAO = "0b000000-0000-4000-8000-000000000001";

function campo(n: number, tipo: CampoEmVigor["tipo"], extra?: Partial<CampoEmVigor>): CampoEmVigor {
  const dono = { tipo: "lista" as const, id: LISTA };
  return {
    id: ID(n),
    nome: `Campo ${n}`,
    tipo,
    config: {},
    obrigatorio: false,
    dono,
    origem: "lista",
    ...extra,
  };
}

const valor = (n: number, v: unknown, calculado = false): ValorCampo => ({
  campoId: ID(n),
  valor: v,
  calculado,
});

function envolver(no: ReactNode, campos: CampoEmVigor[], extra: RequestHandler[] = []) {
  servidor.use(
    ...extra,
    http.get("*/v1/clicknm/listas/:id/campos", () => HttpResponse.json({ itens: campos })),
    http.get("*/v1/eu", () => HttpResponse.json({ id: PESSOA, nome: "Pessoa exemplo" })),
  );
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(<QueryClientProvider client={queryClient}>{no}</QueryClientProvider>);
}

function secao(campos: CampoEmVigor[], valores: ValorCampo[], extra: RequestHandler[] = []) {
  envolver(<SecaoCampos tarefa={ficha({ campos: valores })} listaId={LISTA} />, campos, extra);
}

function gravando(
  metodo: "put" | "delete" | "post",
  rota: string,
  status = 200,
  corpo: object = {},
) {
  const corpos: unknown[] = [];
  const handler = http[metodo](rota, async ({ request }) => {
    corpos.push(metodo === "put" ? await request.json() : metodo);
    return status === 204
      ? new HttpResponse(null, { status })
      : HttpResponse.json(corpo, { status });
  });
  return { corpos, handler };
}

const ROTA = "*/v1/tarefas/:id/campos/:campoId";

describe("seção Campos do painel", () => {
  it("texto grava ao sair do campo; apagar tudo limpa", async () => {
    const put = gravando("put", ROTA, 200, valor(1, "Novo"));
    const del = gravando("delete", ROTA, 204);
    secao([campo(1, "texto")], [valor(1, "Antes")], [put.handler, del.handler]);
    const entrada = await screen.findByRole("textbox", { name: "Campo 1" });
    fireEvent.change(entrada, { target: { value: "Pedido de vista" } });
    fireEvent.blur(entrada);
    await waitFor(() => expect(put.corpos).toEqual([{ valor: "Pedido de vista" }]));
    fireEvent.change(entrada, { target: { value: "" } });
    fireEvent.blur(entrada);
    await waitFor(() => expect(del.corpos).toEqual(["delete"]));
  });

  it("moeda mostra R$ e grava em centavos", async () => {
    const put = gravando("put", ROTA, 200, valor(1, 200000));
    secao([campo(1, "moeda")], [valor(1, 123456)], [put.handler]);
    const entrada = await screen.findByRole("textbox", { name: "Campo 1" });
    expect((entrada as HTMLInputElement).value).toMatch(/^R\$\s1\.234,56$/);
    fireEvent.change(entrada, { target: { value: "2.000,00" } });
    fireEvent.blur(entrada);
    await waitFor(() => expect(put.corpos).toEqual([{ valor: 200000 }]));
  });

  it("o 422 do campo aparece embaixo dele", async () => {
    const erro = { title: "E-mail inválido para este campo", campoId: ID(1) };
    const put = gravando("put", ROTA, 422, erro);
    secao([campo(1, "email")], [valor(1, null)], [put.handler]);
    const entrada = await screen.findByRole("textbox", { name: "Campo 1" });
    fireEvent.change(entrada, { target: { value: "sem-arroba" } });
    fireEvent.blur(entrada);
    expect(await screen.findByText("E-mail inválido para este campo")).toBeTruthy();
  });
});

describe("seção Campos: cada tipo", () => {
  it("e-mail preenchido ganha o link; url só com http", async () => {
    secao(
      [campo(1, "email"), campo(2, "url")],
      [valor(1, "contato@exemplo.com"), valor(2, "javascript:alert(1)")],
    );
    const link = await screen.findByRole("link", { name: "Escrever e-mail" });
    expect(link.getAttribute("href")).toBe("mailto:contato@exemplo.com");
    expect(screen.queryByRole("link", { name: "Abrir link" })).toBeNull();
  });

  it("lista suspensa, avaliação e data gravam o JSON do tipo", async () => {
    const put = gravando("put", ROTA);
    const opcoes = [{ id: OPCAO, nome: "Urgente", cor: "#b91c1c" }];
    const campos = [
      campo(1, "lista_suspensa", { config: { opcoes } }),
      campo(2, "avaliacao", { config: { maximo: 5 } }),
      campo(3, "data"),
    ];
    secao(campos, [valor(1, null), valor(2, null), valor(3, null)], [put.handler]);
    fireEvent.change(await screen.findByRole("combobox", { name: "Campo 1" }), {
      target: { value: OPCAO },
    });
    fireEvent.click(screen.getByRole("button", { name: "3 de 5" }));
    const data = screen.getByLabelText("Campo 3");
    fireEvent.change(data, { target: { value: "2026-11-10" } });
    fireEvent.blur(data);
    await waitFor(() => expect(put.corpos).toHaveLength(3));
    expect(put.corpos).toEqual([
      { valor: OPCAO },
      { valor: 3 },
      { valor: { data: "2026-11-10T00:00:00-03:00", comHora: false } },
    ]);
  });

  it("calculados são só leitura; votação vota", async () => {
    const voto = gravando("post", `${ROTA}/voto`, 200, valor(2, [PESSOA], true));
    const campos = [campo(1, "formula"), campo(2, "votacao")];
    secao(campos, [valor(1, 12.5, true), valor(2, [], true)], [voto.handler]);
    expect(await screen.findByText("12,5")).toBeTruthy();
    expect(screen.queryByRole("textbox")).toBeNull();
    expect(screen.getByText("0 votos")).toBeTruthy();
    const votar = screen.getByRole("button", { name: "Votar" });
    await waitFor(() => expect(votar.hasAttribute("disabled")).toBe(false));
    fireEvent.click(votar);
    await waitFor(() => expect(voto.corpos).toEqual(["post"]));
  });

  it("vazio e erro dizem o que houve", async () => {
    secao([], []);
    expect(await screen.findByText("Nenhum campo nesta lista.")).toBeTruthy();
  });

  it("falha ao ler os campos mostra o erro com Tentar de novo", async () => {
    const falha = http.get("*/v1/clicknm/listas/:id/campos", () =>
      HttpResponse.json({}, { status: 500 }),
    );
    secao([], [], [falha]);
    expect(
      await screen.findByText("Não foi possível carregar os campos desta lista."),
    ).toBeTruthy();
  });
});

describe("criar subtarefa numa lista com campo obrigatório", () => {
  it("pede o campo, mostra o que falta e manda o valor", async () => {
    const corpos: unknown[] = [];
    let respostas = 0;
    const criar = http.post("*/v1/tarefas", async ({ request }) => {
      corpos.push(await request.json());
      respostas += 1;
      return respostas === 1
        ? HttpResponse.json({ title: "Faltam campos", faltam: [ID(1)] }, { status: 422 })
        : HttpResponse.json({}, { status: 201 });
    });
    const obrigatorio = campo(1, "texto", { obrigatorio: true, nome: "Número do processo" });
    envolver(
      <NovaSubtarefa paiId={TAREFA} listaId={LISTA} />,
      [obrigatorio, campo(2, "texto")],
      [criar],
    );
    const nome = screen.getByRole("textbox", { name: "Nome da subtarefa" });
    fireEvent.change(nome, { target: { value: "Protocolar petição" } });
    await screen.findByRole("textbox", { name: "Número do processo" });
    expect(screen.queryByRole("textbox", { name: "Campo 2" })).toBeNull();
    fireEvent.click(screen.getByRole("button", { name: "Criar subtarefa" }));
    expect(await screen.findByText("Preencha este campo para criar a subtarefa.")).toBeTruthy();
    const processo = screen.getByRole("textbox", { name: "Número do processo" });
    fireEvent.change(processo, { target: { value: "0001234-56.2026.8.26.0100" } });
    fireEvent.blur(processo);
    fireEvent.click(screen.getByRole("button", { name: "Criar subtarefa" }));
    await waitFor(() => expect(corpos).toHaveLength(2));
    expect(corpos[1]).toEqual({
      descricao: "Protocolar petição",
      tarefaPaiId: TAREFA,
      campos: [{ campoId: ID(1), valor: "0001234-56.2026.8.26.0100" }],
    });
  });
});
