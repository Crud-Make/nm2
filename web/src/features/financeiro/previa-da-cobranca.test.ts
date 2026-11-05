import { describe, expect, it } from "vitest";

import { previaDaCobranca } from "./previa-da-cobranca";

const dados = {
  escritorioNome: "NM",
  pixTipo: "CNPJ",
  pixChave: "123",
  pixFavorecido: "",
  pixBanco: "BB",
};

describe("prévia da cobrança", () => {
  it("troca os marcadores do escritório e mostra o campo do cliente", () => {
    expect(previaDaCobranca("Olá {nome}, aqui é {escritorio}", dados)).toBe(
      "Olá [nome do cliente], aqui é NM",
    );
  });
  it("tira a linha com marcador sem dado", () => {
    expect(
      previaDaCobranca("{pix_tipo}: {pix_chave}\nFavorecido: {favorecido}\n{banco}", dados),
    ).toBe("CNPJ: 123\nBB");
  });
});
