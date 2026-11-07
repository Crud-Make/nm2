import { describe, expect, it } from "vitest";

import type { Campo } from "../../api/campos";
import { A_FAZER, TAREFA, TAREFA_2, tarefa } from "../../teste/dados";
import { arrumarSubtarefas, porColunas, rotuloDoGrupo } from "../lista/arrumar";
import { textoDaColuna, type Nomes } from "../lista/celula";
import { configDaConsulta, emOrdemManual, mudouDe } from "./config";
import {
  condicaoCompleta,
  operadoresDe,
  operadoresDoCampo,
  quantosValores,
  trocarOperador,
} from "./filtro/operadores";

const campo = (tipo: Campo["tipo"], config: Campo["config"] = {}): Campo => ({
  id: "f0000000-0000-4000-8000-000000000001",
  nome: "Campo exemplo",
  tipo,
  config,
  obrigatorio: false,
  dono: { tipo: "escritorio" },
});

describe("operadores do filtro", () => {
  it("cada campo oferece só o que a validação do back aceita", () => {
    expect(operadoresDe({ campo: "status" })).toEqual(["e", "nao_e"]);
    expect(operadoresDe({ campo: "responsavel" })).toEqual(["e", "nao_e", "vazio", "nao_vazio"]);
    expect(operadoresDe({ campo: "inicio" })).not.toContain("atrasada");
    expect(operadoresDe({ campo: "prazo" })).toContain("atrasada");
    expect(operadoresDoCampo(campo("caixa"))).toEqual(["e"]);
    expect(operadoresDoCampo(campo("formula"))).toEqual([]);
    expect(operadoresDoCampo(campo("progresso", { modo: "checklist" }))).toEqual([]);
    expect(operadoresDoCampo(campo("moeda"))).toContain("entre");
    expect(operadoresDe({ campo: "campo" }, undefined)).toEqual([]);
  });

  it("conta os valores de cada operador e corta ao trocar", () => {
    expect(quantosValores("vazio")).toBe(0);
    expect(quantosValores("entre")).toBe(2);
    expect(quantosValores("e")).toBe("varios");
    expect(quantosValores("maior")).toBe(1);
    const c = { campo: "prazo" as const, operador: "entre" as const, valores: ["a", "b"] };
    expect(trocarOperador(c, "antes").valores).toEqual(["a"]);
    expect(trocarOperador(c, "hoje").valores).toEqual([]);
  });

  it("condição pela metade não vai para a consulta", () => {
    const meia = { campo: "status" as const, operador: "e" as const, valores: [] };
    const inteira = { campo: "prazo" as const, operador: "hoje" as const };
    expect(condicaoCompleta(meia)).toBe(false);
    expect(condicaoCompleta(inteira)).toBe(true);
    const config = { filtros: { ligacao: "e" as const, condicoes: [meia, inteira] } };
    expect(configDaConsulta(config).filtros?.condicoes).toEqual([inteira]);
  });
});

describe("config da visualização", () => {
  it("mudou ignora a ordem das chaves e os padrões do contrato", () => {
    const salva = { agruparPor: { tipo: "status" as const }, incluirFechadas: false };
    expect(mudouDe({ incluirFechadas: false, agruparPor: { tipo: "status" } }, salva)).toBe(false);
    expect(mudouDe({ ...salva, subtarefas: "recolhidas" }, salva)).toBe(false);
    expect(mudouDe({ ...salva, incluirFechadas: true }, salva)).toBe(true);
  });

  it("arrastar só na ordem manual", () => {
    expect(emOrdemManual({})).toBe(true);
    expect(emOrdemManual({ ordenarPor: [{ campo: "ordem", direcao: "asc" }] })).toBe(true);
    expect(emOrdemManual({ ordenarPor: [{ campo: "prazo", direcao: "asc" }] })).toBe(false);
  });
});

describe("Lista", () => {
  it("expandidas põe a subtarefa abaixo da pai, um nível para dentro", () => {
    const pai = tarefa(TAREFA, "Pai", A_FAZER);
    const filha = { ...tarefa(TAREFA_2, "Filha", A_FAZER), tarefaPaiId: TAREFA };
    const linhas = arrumarSubtarefas([filha, pai], "expandidas");
    expect(linhas.map((l) => [l.tarefa.descricao, l.nivel])).toEqual([
      ["Pai", 0],
      ["Filha", 1],
    ]);
    expect(arrumarSubtarefas([filha, pai], "como_linhas").map((l) => l.nivel)).toEqual([0, 0]);
  });

  it("traduz prioridade e prazo, que vêm sem rótulo", () => {
    const g = (chave: string, rotulo = "") => ({ chave, rotulo, total: 0, tarefas: [] });
    expect(rotuloDoGrupo(g("urgente"))).toBe("Urgente");
    expect(rotuloDoGrupo(g("atrasada"))).toBe("Atrasadas");
    expect(rotuloDoGrupo(g("x", "A fazer"))).toBe("A fazer");
  });

  it("fixas vêm primeiro, presas depois do nome", () => {
    const postas = porColunas([
      { campo: "prazo" },
      { campo: "status", fixa: true, largura: 100 },
      { campo: "tags", fixa: true },
    ]);
    expect(postas.map((c) => [c.coluna.campo, c.esquerda])).toEqual([
      ["status", 320],
      ["tags", 420],
      ["prazo", undefined],
    ]);
  });

  it("a célula do campo personalizado mostra a opção e a moeda no formato brasileiro", () => {
    const opcao = campo("lista_suspensa", {
      opcoes: [{ id: "o1", nome: "Cível", cor: "#6b7280" }],
    });
    const moeda = { ...campo("moeda"), id: "f0000000-0000-4000-8000-000000000002" };
    const nomes: Nomes = {
      status: new Map(),
      listas: new Map(),
      pessoas: new Map(),
      tipos: new Map(),
      campos: new Map([
        [opcao.id, opcao],
        [moeda.id, moeda],
      ]),
    };
    const t = {
      ...tarefa(TAREFA, "Uma", A_FAZER),
      campos: [
        { campoId: opcao.id, valor: "o1", calculado: false },
        { campoId: moeda.id, valor: 123456, calculado: false },
      ],
    };
    expect(textoDaColuna({ campo: "campo", campoId: opcao.id }, t, nomes)).toBe("Cível");
    expect(textoDaColuna({ campo: "campo", campoId: moeda.id }, t, nomes)).toMatch(
      /R\$\s1\.234,56/,
    );
    expect(textoDaColuna({ campo: "prioridade" }, t, nomes)).toBe("Média");
  });
});
