import { describe, expect, it } from "vitest";

import { fraseDoVeto, nomeDaFerramenta, nomeDoVeto } from "./textos-dos-atendimentos";

// códigos de verdade do servidor; quem acrescentar um lá acrescenta aqui e o texto de produto
// vetos: api/internal/agente/vetos.go e vetos_retorno.go (Veto*)
const VETOS = [
  "atendimento",
  "janela",
  "promessa_juridica",
  "termo_interno",
  "repeticao",
  "nega_automatico",
  "promessa_de_retorno",
];
// ferramentas: api/internal/agente/ferramentas.go e conhecimento.go (ferramenta*)
const FERRAMENTAS = [
  "responder_cliente",
  "passar_ao_humano",
  "ler_horarios_livres",
  "marcar_reuniao",
  "consultar_conhecimento",
  "confirmar_cpf",
  "consultar_processos",
  "agendar_retorno",
  "remarcar_retorno",
  "cancelar_retorno",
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

  it.each(FERRAMENTAS)("a ferramenta %s tem nome de produto", (nome) => {
    expect(nomeDaFerramenta(nome)).not.toBe(nome);
  });

  it("código novo sem texto aparece como veio, em vez de sumir", () => {
    expect(nomeDoVeto("veto_novo")).toBe("veto_novo");
    expect(fraseDoVeto("veto_novo")).toBe("veto_novo");
    expect(nomeDaFerramenta("ferramenta_nova")).toBe("ferramenta_nova");
  });
});
