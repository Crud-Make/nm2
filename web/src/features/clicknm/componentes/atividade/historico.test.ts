import { describe, expect, it } from "vitest";

import { A_FAZER, ANDAMENTO } from "../../teste/dados";
import { fraseDoHistorico, type Nomes } from "./historico";

const ANA = { id: "a0000000-0000-4000-8000-000000000001", nome: "Ana Exemplo" };
const BIA = "a0000000-0000-4000-8000-000000000002";
const STATUS: Record<string, string> = { [A_FAZER]: "A fazer", [ANDAMENTO]: "Em andamento" };
const nomes: Nomes = {
  pessoa: (id) => (id === BIA ? "Bia Exemplo" : undefined),
  status: (id) => STATUS[id],
  lista: () => undefined,
  tipo: () => undefined,
  tag: () => undefined,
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
});
