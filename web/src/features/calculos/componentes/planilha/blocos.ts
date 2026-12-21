import type { CampoDoCalculo } from "../../api/planilha";
import { agruparCampos, type Peca } from "./agrupar";
import { visivel, type Valores } from "./valores";

/*
 * Pedido que liga um bloco (trabalhista.md §1.2): o campo que liga (marcar "Horas extras", ou uma
 * opção) e, logo embaixo e recuados, os campos do mesmo grupo cuja condição aponta para ele.
 * Os dependentes só aparecem quando a condição vale; um dependente pode ligar outro bloco.
 */
export type ItemDoGrupo = Peca | { tipo: "bloco"; ligador: CampoDoCalculo; dentro: ItemDoGrupo[] };

function dependentesDe(chave: string, todos: CampoDoCalculo[]): CampoDoCalculo[] {
  return todos.filter((c) => c.condicao?.campo === chave);
}

function montar(nivel: CampoDoCalculo[], todos: CampoDoCalculo[], valores: Valores): ItemDoGrupo[] {
  return agruparCampos(nivel.filter((c) => visivel(c, valores))).map((peca) => {
    if (peca.tipo !== "campo") return peca;
    const dependentes = dependentesDe(peca.campo.chave, todos);
    if (dependentes.length === 0) return peca;
    return { tipo: "bloco", ligador: peca.campo, dentro: montar(dependentes, todos, valores) };
  });
}

export function itensDoGrupo(campos: CampoDoCalculo[], valores: Valores): ItemDoGrupo[] {
  const chaves = new Set(campos.map((c) => c.chave));
  const soltos = campos.filter((c) => c.condicao === undefined || !chaves.has(c.condicao.campo));
  return montar(soltos, campos, valores);
}

export function chaveDoItem(item: ItemDoGrupo): string {
  if (item.tipo === "bloco") return `bloco-${item.ligador.chave}`;
  return item.tipo === "campo" ? item.campo.chave : item.campos.map((c) => c.chave).join("-");
}
