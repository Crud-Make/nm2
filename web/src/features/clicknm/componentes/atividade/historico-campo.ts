import type { CampoEmVigor } from "../../api/campos-valores";
import { formatarData } from "../../datas";
import { comoData, comoIds, comoLocal, comoNumero, formatarMoeda } from "../campos/valores";
import { dataHora } from "./formato";

// o histórico do campo personalizado grava "campo:<id>" e o valor cru do tipo; a tela traduz pelo campo da lista
export const PREFIXO_CAMPO = "campo:";

type Pessoa = (id: string) => string | undefined;

const NUMERO = new Intl.NumberFormat("pt-BR");
const plural = (n: number, um: string, varios: string) => (n === 1 ? `1 ${um}` : `${n} ${varios}`);

function opcao(campo: CampoEmVigor, id: string) {
  return campo.config.opcoes?.find((o) => o.id === id)?.nome ?? "(opção removida)";
}

function data(v: unknown) {
  const d = comoData(v);
  if (d === undefined) return "—";
  return d.comHora ? dataHora(d.data) : formatarData(d.data, false);
}

function relacao(v: unknown) {
  return Array.isArray(v) ? plural(v.length, "tarefa", "tarefas") : "—";
}

// cada tipo no formato brasileiro (rules/telas.md): moeda R$, data dd/mm/aaaa, Sim/Não, nomes no lugar de ids
function valorDoTipo(campo: CampoEmVigor, v: unknown, pessoa: Pessoa): string {
  const n = comoNumero(v);
  switch (campo.tipo) {
    case "moeda":
      return n === undefined ? "—" : formatarMoeda(n, campo.config.moeda ?? "BRL");
    case "numero":
      return n === undefined ? "—" : NUMERO.format(n);
    case "avaliacao":
      return `${n ?? 0} de ${campo.config.maximo ?? 5}`;
    case "progresso":
      return `${n ?? 0}%`;
    case "caixa":
      return v === true ? "Sim" : "Não";
    case "data":
      return data(v);
    case "lista_suspensa":
      return typeof v === "string" ? opcao(campo, v) : "—";
    case "etiquetas":
      return comoIds(v)
        .map((id) => opcao(campo, id))
        .join(", ");
    case "pessoas":
    case "votacao":
      return comoIds(v)
        .map((id) => pessoa(id) ?? "(removido)")
        .join(", ");
    case "arquivos":
      return plural(comoIds(v).length, "arquivo", "arquivos");
    case "relacao":
      return relacao(v);
    case "local":
      return comoLocal(v)?.endereco ?? "—";
  }
  return typeof v === "string" ? v : "—";
}

const vazio = (v: unknown) => v === undefined || v === null || (Array.isArray(v) && v.length === 0);

// "definiu o campo Fase como Recurso"; o campo que não está mais na lista (apagado) vira "(campo removido)"
export function acaoDoCampo(
  h: { campo: string; antes?: unknown; depois?: unknown },
  campo: CampoEmVigor | undefined,
  pessoa: Pessoa,
): string {
  if (campo === undefined) return "mudou o campo (campo removido)";
  const rotulo = `o campo ${campo.nome}`;
  if (campo.tipo === "texto_longo") return `mudou ${rotulo}`;
  if (campo.tipo === "votacao") {
    const antes = comoIds(h.antes).length;
    return comoIds(h.depois).length > antes
      ? `votou no campo ${campo.nome}`
      : `tirou o voto do campo ${campo.nome}`;
  }
  const texto = (v: unknown) => valorDoTipo(campo, v, pessoa);
  if (vazio(h.antes)) return `definiu ${rotulo} como ${texto(h.depois)}`;
  if (vazio(h.depois)) return `tirou ${rotulo} (era ${texto(h.antes)})`;
  return `mudou ${rotulo} de ${texto(h.antes)} para ${texto(h.depois)}`;
}
