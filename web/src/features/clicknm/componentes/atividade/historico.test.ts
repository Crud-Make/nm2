import { describe, expect, it } from "vitest";

import type { CampoEmVigor, TipoCampo } from "../../api/campos-valores";
import { A_FAZER, ANDAMENTO } from "../../teste/dados";
import { fraseDoHistorico, type Nomes } from "./historico";

const ANA = { id: "a0000000-0000-4000-8000-000000000001", nome: "Ana Exemplo" };
const BIA = "a0000000-0000-4000-8000-000000000002";
const STATUS: Record<string, string> = { [A_FAZER]: "A fazer", [ANDAMENTO]: "Em andamento" };
const OPCAO = "c0000000-0000-4000-8000-0000000000a1";
const novoCampo = (id: string, nome: string, tipo: TipoCampo, config = {}): CampoEmVigor => ({
  id,
  nome,
  tipo,
  config,
  obrigatorio: false,
  dono: { tipo: "escritorio" },
  origem: "adicionado",
});
const CAMPOS: Record<string, CampoEmVigor> = {
  fase: novoCampo("fase", "Fase", "lista_suspensa", {
    opcoes: [{ id: OPCAO, nome: "Recurso", cor: "#112233" }],
  }),
  valor: novoCampo("valor", "Valor da causa", "moeda", { moeda: "BRL" }),
  audiencia: novoCampo("audiencia", "Audiência", "data"),
  urgente: novoCampo("urgente", "Urgente", "caixa"),
  socios: novoCampo("socios", "Sócios", "pessoas", { varias: true }),
  ligadas: novoCampo("ligadas", "Ligadas", "relacao"),
  apoio: novoCampo("apoio", "Apoio", "votacao"),
};
const nomes: Nomes = {
  pessoa: (id) => (id === BIA ? "Bia Exemplo" : undefined),
  status: (id) => STATUS[id],
  lista: () => undefined,
  tipo: () => undefined,
  tag: () => undefined,
  campo: (id) => CAMPOS[id],
};

const linha = (campo: string, antes: unknown, depois: unknown, extra = {}) => ({
  id: "h1",
  campo,
  antes,
  depois,
  autor: ANA,
  fonte: "pessoa" as const,
  em: "2026-11-05T13:00:00Z",
  ...extra,
});

describe("fraseDoHistorico", () => {
  it("status pelo nome da lista", () => {
    expect(fraseDoHistorico(linha("statusId", A_FAZER, ANDAMENTO), nomes)).toBe(
      "Ana Exemplo mudou o status de A fazer para Em andamento",
    );
  });

  it("id que não acha vira (removido); pessoas viram nomes", () => {
    expect(fraseDoHistorico(linha("listaId", "x", "y"), nomes)).toBe(
      "Ana Exemplo mudou a lista de (removido) para (removido)",
    );
    expect(fraseDoHistorico(linha("responsaveis", [], [BIA]), nomes)).toBe(
      "Ana Exemplo definiu os responsáveis como Bia Exemplo",
    );
  });

  it("status que a lista não tem mais: o do ClickUp vem com o nome (spec 102, cenário 14)", () => {
    const semAutor = { autor: undefined };
    expect(fraseDoHistorico(linha("statusId", "Aguardando INSS", A_FAZER, semAutor), nomes)).toBe(
      "Alguém da equipe mudou o status de Aguardando INSS para A fazer",
    );
    expect(fraseDoHistorico(linha("statusId", BIA, A_FAZER), nomes)).toBe(
      "Ana Exemplo mudou o status de (removido) para A fazer",
    );
  });

  it("lista e tarefa de espaço privado sem acesso não mostram nome", () => {
    expect(fraseDoHistorico(linha("listaId", { semAcesso: true }, "y"), nomes)).toBe(
      "Ana Exemplo mudou a lista de (sem acesso) para (removido)",
    );
    expect(fraseDoHistorico(linha("esperaPor", undefined, { semAcesso: true }), nomes)).toBe(
      "Ana Exemplo marcou que esta tarefa espera por outra tarefa",
    );
  });

  it("prazo no formato brasileiro e campo tirado", () => {
    expect(fraseDoHistorico(linha("prazo", undefined, "2026-11-10T20:00:00Z"), nomes)).toBe(
      "Ana Exemplo definiu o prazo como 10/11/2026 17:00",
    );
    expect(fraseDoHistorico(linha("prioridade", "urgente", undefined), nomes)).toBe(
      "Ana Exemplo tirou a prioridade (era Urgente)",
    );
  });

  it("dependência, descrição e fonte sem autor", () => {
    const outra = { id: "t2", descricao: "Juntar procuração" };
    expect(fraseDoHistorico(linha("esperaPor", undefined, outra), nomes)).toBe(
      'Ana Exemplo marcou que esta tarefa espera por "Juntar procuração"',
    );
    const semAutor = linha("descricaoRica", {}, {}, { autor: undefined, fonte: "agente" });
    expect(fraseDoHistorico(semAutor, nomes)).toBe("O atendimento automático mudou a descrição");
  });

  it("campo personalizado pelo nome, com o valor traduzido pelo tipo", () => {
    const frase = (id: string, antes: unknown, depois: unknown) =>
      fraseDoHistorico(linha(`campo:${id}`, antes, depois), nomes);
    expect(frase("fase", null, OPCAO)).toBe("Ana Exemplo definiu o campo Fase como Recurso");
    expect(frase("fase", "outra", OPCAO)).toBe(
      "Ana Exemplo mudou o campo Fase de (opção removida) para Recurso",
    );
    expect(frase("valor", 150000, 123456)).toBe(
      "Ana Exemplo mudou o campo Valor da causa de R$\u00a01.500,00 para R$\u00a01.234,56",
    );
    expect(frase("audiencia", null, { data: "2026-11-10T00:00:00-03:00", comHora: false })).toBe(
      "Ana Exemplo definiu o campo Audiência como 10/11/2026",
    );
    expect(frase("audiencia", null, { data: "2026-11-10T20:00:00Z", comHora: true })).toBe(
      "Ana Exemplo definiu o campo Audiência como 10/11/2026 17:00",
    );
    expect(frase("urgente", false, true)).toBe("Ana Exemplo mudou o campo Urgente de Não para Sim");
    expect(frase("socios", null, [BIA])).toBe(
      "Ana Exemplo definiu o campo Sócios como Bia Exemplo",
    );
    expect(frase("ligadas", null, ["t1", { semAcesso: true }])).toBe(
      "Ana Exemplo definiu o campo Ligadas como 2 tarefas",
    );
    expect(frase("apoio", null, [BIA])).toBe("Ana Exemplo votou no campo Apoio");
    expect(frase("apoio", [BIA], null)).toBe("Ana Exemplo tirou o voto do campo Apoio");
  });

  it("campo apagado vira (campo removido), sem o id", () => {
    const id = "d0000000-0000-4000-8000-000000000001";
    const frase = fraseDoHistorico(linha(`campo:${id}`, "a", "b"), nomes);
    expect(frase).toBe("Ana Exemplo mudou o campo (campo removido)");
    expect(frase).not.toContain(id);
  });
});
