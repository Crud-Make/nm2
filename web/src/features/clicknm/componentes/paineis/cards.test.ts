import { describe, expect, it } from "vitest";

import type { CardPainel } from "../../api/paineis";
import type { CondicaoFiltro } from "../../api/visualizacoes";
import { configDaConsulta } from "../visualizacoes/config";
import { cardValido, guardar, mover, novoCard, tirar } from "./cards";
import { formatarValor, rotuloDoPonto } from "./formatos";

const A: CardPainel = { id: "a", tipo: "contador", titulo: "A", largura: 1 };
const B: CardPainel = { id: "b", tipo: "texto", titulo: "B", largura: 2, texto: "" };
const C: CardPainel = { id: "c", tipo: "lista", titulo: "C", largura: 2, limite: 5 };

describe("cards do painel", () => {
  it("mover troca com o vizinho e não sai das pontas", () => {
    expect(mover([A, B, C], "b", -1).map((c) => c.id)).toEqual(["b", "a", "c"]);
    expect(mover([A, B, C], "c", 1).map((c) => c.id)).toEqual(["a", "b", "c"]);
  });

  it("guardar troca o de mesmo id ou põe no fim; tirar tira", () => {
    expect(guardar([A, B], { ...A, titulo: "Novo" })[0]?.titulo).toBe("Novo");
    expect(guardar([A], C).map((c) => c.id)).toEqual(["a", "c"]);
    expect(tirar([A, B], "a")).toEqual([B]);
  });

  it("o card novo já vale e o link exige https", () => {
    expect(cardValido(novoCard("grafico"))).toBeUndefined();
    const link: CardPainel = { ...A, tipo: "link", rotulo: "Tribunal", url: "http://x.y" };
    expect(cardValido(link)).toBe("O link precisa começar com https://.");
    expect(cardValido({ ...A, titulo: " " })).toBe("Dê um título ao card.");
  });

  it("a condição pela metade não vai ao servidor, nem no filtro global nem no do card", () => {
    const meia: CondicaoFiltro = { campo: "status", operador: "e", valores: [] };
    const inteira: CondicaoFiltro = { campo: "prioridade", operador: "e", valores: ["alta"] };
    const config = configDaConsulta({
      filtroGlobal: { ligacao: "e", condicoes: [meia] },
      cards: [{ ...A, filtro: { ligacao: "e", condicoes: [meia, inteira] } }],
    });
    expect(config.filtroGlobal).toBeUndefined();
    expect(config.cards?.[0]).toEqual({ ...A, filtro: { ligacao: "e", condicoes: [inteira] } });
  });

  it("valores no formato do escritório", () => {
    expect(formatarValor({ tipo: "valor", valor: 123456, unidade: "moeda", moeda: "BRL" })).toBe(
      "R$ 1.234,56",
    );
    expect(formatarValor({ tipo: "valor", valor: 90, unidade: "minutos" })).toBe("1h 30m");
    expect(formatarValor({ tipo: "valor", valor: 2.5, unidade: "numero" })).toBe("2,5");
  });

  it("a tela traduz prioridade, data e vazio", () => {
    const carga: CardPainel = { ...A, tipo: "carga", por: "responsavel" };
    const porPrioridade: CardPainel = { ...A, tipo: "carga", por: "prioridade" };
    const porDia: CardPainel = { ...A, tipo: "tempo", por: "dia", periodo: "semana" };
    expect(rotuloDoPonto({ chave: "alta", rotulo: "", valor: 1 }, porPrioridade)).toBe("Alta");
    expect(rotuloDoPonto({ chave: "2026-11-02", rotulo: "", valor: 1 }, porDia)).toBe("02/11");
    expect(rotuloDoPonto({ chave: "vazio", rotulo: "", valor: 1 }, carga)).toBe("Sem responsável");
    expect(rotuloDoPonto({ chave: "x", rotulo: "Ana", valor: 1 }, carga)).toBe("Ana");
  });

  it("pessoa sem nome (usuário apagado) não mostra o uuid", () => {
    const uuid = "01a1b6ca-96a6-74b2-8148-2ac04939696d";
    const tempo: CardPainel = { ...A, tipo: "tempo", por: "pessoa", periodo: "semana" };
    expect(rotuloDoPonto({ chave: uuid, rotulo: "", valor: 60 }, tempo)).toBe("Pessoa removida");
    expect(rotuloDoPonto({ chave: uuid, rotulo: "Bia", valor: 60 }, tempo)).toBe("Bia");
    const carga: CardPainel = { ...A, tipo: "carga", por: "responsavel" };
    expect(rotuloDoPonto({ chave: uuid, rotulo: "", valor: 1 }, carga)).toBe("Pessoa removida");
  });
});
