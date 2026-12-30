import { render, screen, within } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type { Relatorio as Dados } from "../../api/importacoes";
import { Relatorio } from "./relatorio";

type Credencial = NonNullable<Dados["credenciais"]>[number];

// os outros blocos vazios: toda linha e todo link na tela são das senhas
const VAZIO: Dados = {
  contagens: {},
  falhas: [],
  pessoasSemPar: [],
  camposSemPar: [],
  automacoes: [],
};
const TITULO = { name: "Senhas retiradas" };

const relatorio = (extra: Partial<Dados>) => <Relatorio relatorio={{ ...VAZIO, ...extra }} />;
const mostrar = (credenciais: Credencial[], credenciaisTotal = credenciais.length) =>
  render(relatorio({ credenciais, credenciaisTotal }));
const comentario = (idExterno: string): Credencial => ({
  tipo: "comentario",
  idExterno,
  nome: "Tarefa de exemplo",
  tarefaIdExterno: "86abc1",
});

afterEach(() => vi.restoreAllMocks());

describe("senhas retiradas (spec 102, cenário 13)", () => {
  it("com itens, diz onde o valor ficou e leva à tarefa no ClickUp", () => {
    mostrar([comentario("c1")]);
    screen.getByRole("heading", TITULO);
    screen.getByText(/não foi gravado no NM e continua no ClickUp/);
    const linha = within(screen.getByRole("listitem"));
    linha.getByText("Comentários");
    linha.getByText("Tarefa de exemplo");
    const link = linha.getByRole("link", { name: "Abrir no ClickUp" });
    expect(link.getAttribute("href")).toBe("https://app.clickup.com/t/86abc1");
  });

  it.each([
    ["tarefa", "Tarefas"],
    ["comentario", "Comentários"],
    ["pagina_doc", "Páginas de Doc"],
    ["meta", "Metas"],
    ["tempo", "Tempo lançado"],
  ] as const)("o tipo %s aparece como %s", (tipo, rotulo) => {
    mostrar([{ tipo, idExterno: "x1", nome: "Item de exemplo" }]);
    within(screen.getByRole("listitem")).getByText(rotulo);
  });

  it("item sem tarefa fica só no texto, e sem nome mostra o id", () => {
    mostrar([
      { tipo: "pagina_doc", idExterno: "p1", nome: "Doc de exemplo" },
      { tipo: "meta", idExterno: "m1" },
    ]);
    screen.getByText("Doc de exemplo");
    screen.getByText("m1");
    expect(screen.queryByRole("link")).toBeNull();
  });

  it.each([
    ["total zero", { credenciais: [], credenciaisTotal: 0 }],
    ["importação antiga, sem os campos", {}],
  ])("não aparece com %s", (_caso, extra) => {
    const { rerender } = mostrar([comentario("c1")]);
    screen.getByRole("heading", TITULO);
    rerender(relatorio(extra));
    // o texto inteiro: pega também um 0 solto
    const tela = screen.getByRole("region", { name: "Relatório" });
    expect(tela.textContent).toBe("Nada foi importado.");
  });

  it("passou de 500, diz quantas ficaram fora da lista", () => {
    const itens = Array.from({ length: 500 }, (_, i) => comentario(`c${i}`));
    const { rerender } = mostrar(itens, 512);
    screen.getByText("e mais 12");
    rerender(relatorio({ credenciais: itens, credenciaisTotal: 500 }));
    screen.getByRole("heading", TITULO);
    expect(screen.queryByText(/^e mais/)).toBeNull();
  });

  it("dois comentários da mesma tarefa são duas linhas, sem repetir a chave", () => {
    const erro = vi.spyOn(console, "error").mockImplementation(() => undefined);
    mostrar([comentario("c1"), comentario("c2")]);
    expect(screen.getAllByRole("listitem")).toHaveLength(2);
    expect(erro).not.toHaveBeenCalled();
  });
});

describe("o que não entrou (spec 102, cenário 15)", () => {
  it("a tarefa de mais de uma lista vem com o ID e o link, sem nome", () => {
    const motivo = "está em mais de uma lista no ClickUp e só entra pela de origem";
    const falhas = [
      { tipo: "outra_lista", idExterno: "86abc2", tarefaIdExterno: "86abc2", motivo },
    ];
    render(relatorio({ falhas, falhasTotal: 1 }));
    const linha = screen.getByRole("listitem");
    expect([...linha.children].map((c) => c.textContent)).toEqual([
      "Em mais de uma lista",
      "86abc2",
      `— ${motivo}`,
      "Abrir no ClickUp",
    ]);
    const link = within(linha).getByRole("link", { name: "Abrir no ClickUp" });
    expect(link.getAttribute("href")).toBe("https://app.clickup.com/t/86abc2");
  });
});
