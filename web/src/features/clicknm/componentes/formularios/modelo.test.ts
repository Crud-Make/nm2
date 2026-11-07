import { describe, expect, it } from "vitest";

import type { CampoEmVigor, TipoCampo } from "../../api/campos";
import { LISTA } from "../../teste/dados";
import { destinosPossiveis } from "./modelo";

// exemplos com cara de exemplo, só para os testes
function campo(tipo: TipoCampo, n: number): CampoEmVigor {
  return {
    id: `c3000000-0000-4000-8000-00000000000${n}`,
    nome: `Campo ${tipo}`,
    tipo,
    config: {},
    obrigatorio: false,
    dono: { tipo: "lista", id: LISTA },
    origem: "lista",
  };
}

const campos = [campo("texto", 1), campo("email", 2), campo("url", 3), campo("telefone", 4)];
const nomes = (tipo: Parameters<typeof destinosPossiveis>[0]) =>
  destinosPossiveis(tipo, campos)
    .filter((d) => d.valor.startsWith("campo:"))
    .map((d) => d.rotulo);

describe("destinosPossiveis", () => {
  it("texto curto não vai para E-mail nem URL, que quem responde não consegue cumprir", () => {
    expect(nomes("texto_curto")).toEqual(["Campo: Campo texto", "Campo: Campo telefone"]);
  });

  it("a pergunta e-mail continua indo para o campo E-mail", () => {
    expect(nomes("email")).toContain("Campo: Campo email");
  });
});
