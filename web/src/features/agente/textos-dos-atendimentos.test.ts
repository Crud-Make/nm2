import { describe, expect, it } from "vitest";

import { FERRAMENTAS_DO_TURNO } from "./ferramentas-do-turno.gerado";
import { fraseDoVeto, nomeDaFerramenta, nomeDoVeto } from "./textos-dos-atendimentos";

// códigos de verdade do servidor; quem acrescentar um lá acrescenta aqui e o texto de produto
// vetos: back/internal/agente/vetos.go e vetos_retorno.go (Veto*)
const VETOS = [
  "atendimento",
  "janela",
  "promessa_juridica",
  "termo_interno",
  "repeticao",
  "nega_automatico",
  "promessa_de_retorno",
];

describe("textos dos atendimentos", () => {
  it.each(VETOS)("o veto %s tem nome curto e frase de produto", (codigo) => {
    expect(nomeDoVeto(codigo)).not.toBe(codigo);
    expect(fraseDoVeto(codigo)).not.toBe(codigo);
  });

  it("CPF e processo aparecem em português (spec 027, cenário 8)", () => {
    expect(nomeDaFerramenta("confirmar_cpf")).toBe("Conferiu o CPF");
    expect(nomeDaFerramenta("consultar_processos")).toBe("Consultou o processo");
  });

  // gerado a partir do registro real do backend (spec 051, cenário 5): ferramenta nova sem rótulo falha
  // citando o próprio nome, em vez de uma lista fixa que não vê o que entrou lá.
  it("a lista gerada do Turno não está vazia (scripts/gera-ferramentas-do-turno.mjs rodou)", () => {
    expect(FERRAMENTAS_DO_TURNO.length).toBeGreaterThan(10);
  });

  it.each(FERRAMENTAS_DO_TURNO)("a ferramenta %s tem nome de produto", (nome) => {
    expect(nomeDaFerramenta(nome)).not.toBe(nome);
  });

  it("código novo sem texto aparece como veio, em vez de sumir", () => {
    expect(nomeDoVeto("veto_novo")).toBe("veto_novo");
    expect(fraseDoVeto("veto_novo")).toBe("veto_novo");
    expect(nomeDaFerramenta("ferramenta_nova")).toBe("ferramenta_nova");
  });
});
