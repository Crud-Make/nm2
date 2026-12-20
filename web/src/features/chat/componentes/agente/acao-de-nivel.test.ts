import { describe, expect, it } from "vitest";

import { ErroDaApi } from "@/api/erro";

import { ehDeNivel, lerAcaoDeNivel } from "./acao-de-nivel";
import { mensagemDoErro } from "./cartao-da-acao";

describe("acao de nível", () => {
  it("traduz a ação e os campos sem JSON cru", () => {
    const tipo = "controladoria.nivel.criar_pasta";
    expect(ehDeNivel(tipo)).toBe(true);
    expect(ehDeNivel("agenda.marcar_reuniao")).toBe(false);
    const r = lerAcaoDeNivel(tipo, 'Cria a pasta: {"clienteId":"c1","nome_pasta":"Ação","urgente":true}');
    expect(r.acao).toBe("Criar pasta");
    expect(r.campos).toEqual([
      { rotulo: "Cliente id", valor: "c1" },
      { rotulo: "Nome pasta", valor: "Ação" },
      { rotulo: "Urgente", valor: "Sim" },
    ]);
  });

  it("JSON cortado fica sem campos", () => {
    expect(lerAcaoDeNivel("x.nivel.propor_ajuste_do_manual", 'Ajusta: {"a":').campos).toEqual([]);
    expect(lerAcaoDeNivel("x.nivel.propor_ajuste_do_manual", "").acao).toBe("Ajuste do manual");
  });

  it("409 vira mensagem de conteúdo mudado ou de suspensão", () => {
    expect(mensagemDoErro(new ErroDaApi(409, "Caco suspenso", "aceitar"), true)).toBe(
      "Caco suspenso pela administração",
    );
    expect(mensagemDoErro(new ErroDaApi(409, "a proposta já foi decidida ou expirou", "aceitar"), true)).toBe(
      "O conteúdo mudou desde a proposta; peça de novo ao Caco",
    );
  });
});
