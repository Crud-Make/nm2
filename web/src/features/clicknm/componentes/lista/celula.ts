import type { Campo } from "../../api/campos";
import type { TarefaNaLista } from "../../api/tipos";
import type { ColunaVisualizacao } from "../../api/visualizacoes";
import { formatarData } from "../../datas";
import { formatarDuracao } from "../../tempo";
import { ROTULO_DA_PRIORIDADE, ROTULO_DO_TIPO } from "../../rotulos";
import {
  comoData,
  comoIds,
  comoLocal,
  comoNumero,
  comoTexto,
  formatarMoeda,
  formatarNumero,
} from "../campos/valores";

// nomes que a célula precisa e a tarefa só traz pelo id
export interface Nomes {
  status: ReadonlyMap<string, string>;
  listas: ReadonlyMap<string, string>;
  pessoas: ReadonlyMap<string, string>;
  tipos: ReadonlyMap<string, string>;
  campos: ReadonlyMap<string, Campo>;
}

export type CampoDaColuna = ColunaVisualizacao["campo"];

export const ROTULO_DA_COLUNA: Record<Exclude<CampoDaColuna, "campo">, string> = {
  status: "Status",
  responsaveis: "Responsáveis",
  prioridade: "Prioridade",
  prazo: "Prazo",
  inicio: "Início",
  tags: "Tags",
  tipo: "Tipo",
  estimativa: "Estimativa",
  pontos: "Pontos",
  subtarefas: "Subtarefas",
  checklist: "Checklist",
  lista: "Lista",
  criadaEm: "Criada em",
  atualizadaEm: "Atualizada em",
};

// estimativa, pontos, criadaEm e atualizadaEm chegaram na TarefaNaLista com a 055-D2
export const COLUNAS_FIXAS: readonly Exclude<CampoDaColuna, "campo">[] = [
  "status",
  "responsaveis",
  "prioridade",
  "prazo",
  "inicio",
  "tags",
  "tipo",
  "estimativa",
  "pontos",
  "subtarefas",
  "checklist",
  "lista",
  "criadaEm",
  "atualizadaEm",
];

export function rotuloDaColuna(c: ColunaVisualizacao, campos: ReadonlyMap<string, Campo>) {
  if (c.campo !== "campo") return ROTULO_DA_COLUNA[c.campo];
  return campos.get(c.campoId ?? "")?.nome ?? "Campo apagado";
}

const juntar = (nomes: readonly (string | undefined)[]) =>
  nomes.filter((n) => n !== undefined && n !== "").join(", ") || "—";

const contagem = (feitos: number, total: number) => (total === 0 ? "—" : `${feitos}/${total}`);

function textoDoTipo(t: TarefaNaLista, nomes: Nomes) {
  if (t.tipoId !== undefined) return nomes.tipos.get(t.tipoId) ?? "—";
  return t.tipo === undefined ? "—" : ROTULO_DO_TIPO[t.tipo];
}

const FIXAS: Record<Exclude<CampoDaColuna, "campo">, (t: TarefaNaLista, n: Nomes) => string> = {
  status: (t, n) => n.status.get(t.statusId) ?? "—",
  responsaveis: (t) => juntar((t.responsaveis ?? []).map((r) => r.nome)),
  prioridade: (t) => ROTULO_DA_PRIORIDADE[t.prioridade],
  prazo: (t) => formatarData(t.prazo, t.prazoComHora === true),
  inicio: (t) => formatarData(t.inicio, false),
  tags: (t) => juntar((t.tags ?? []).map((x) => x.nome)),
  tipo: textoDoTipo,
  estimativa: (t) => (t.estimativaMin === undefined ? "—" : formatarDuracao(t.estimativaMin * 60)),
  pontos: (t) => (t.pontos === undefined ? "—" : t.pontos.toLocaleString("pt-BR")),
  subtarefas: (t) => contagem(t.subtarefas?.fechadas ?? 0, t.subtarefas?.total ?? 0),
  checklist: (t) => contagem(t.checklist?.feitos ?? 0, t.checklist?.total ?? 0),
  lista: (t, n) => n.listas.get(t.listaId ?? "") ?? "—",
  criadaEm: (t) => formatarData(t.criadaEm, true),
  atualizadaEm: (t) => formatarData(t.atualizadaEm, true),
};

// texto da célula da Lista (e do campo no cartão do Quadro), no formato brasileiro
export function textoDaColuna(c: ColunaVisualizacao, t: TarefaNaLista, nomes: Nomes): string {
  if (c.campo !== "campo") return FIXAS[c.campo](t, nomes);
  const campo = nomes.campos.get(c.campoId ?? "");
  const valor = t.campos?.find((v) => v.campoId === c.campoId)?.valor;
  if (campo === undefined || valor === undefined || valor === null) return "—";
  return textoDoCampo(campo, valor, nomes);
}

function nomesDasOpcoes(campo: Campo, ids: readonly string[]) {
  const opcoes = campo.config.opcoes ?? [];
  return juntar(ids.map((id) => opcoes.find((o) => o.id === id)?.nome));
}

function numerico(campo: Campo, valor: unknown): string | undefined {
  const n = comoNumero(valor);
  if (n === undefined) return undefined;
  if (campo.tipo === "moeda") return formatarMoeda(n, campo.config.moeda ?? "BRL");
  if (campo.tipo === "avaliacao") return `${n} de ${campo.config.maximo ?? 5}`;
  if (campo.tipo === "progresso") return `${n}%`;
  return formatarNumero(n, campo.config.casas ?? (campo.tipo === "formula" ? 2 : 0));
}

const quantos = (n: number, um: string, varios: string) => (n === 1 ? `1 ${um}` : `${n} ${varios}`);

function textoDoCampo(campo: Campo, valor: unknown, nomes: Nomes): string {
  const ids = comoIds(valor);
  switch (campo.tipo) {
    case "lista_suspensa":
      return nomesDasOpcoes(campo, [comoTexto(valor)]);
    case "etiquetas":
      return nomesDasOpcoes(campo, ids);
    case "pessoas":
      return juntar(ids.map((id) => nomes.pessoas.get(id)));
    case "caixa":
      return valor === true ? "Sim" : "Não";
    case "data": {
      const d = comoData(valor);
      return d === undefined ? "—" : formatarData(d.data, d.comHora);
    }
    case "local":
      return comoLocal(valor)?.endereco ?? "—";
    case "arquivos":
      return quantos(ids.length, "anexo", "anexos");
    case "relacao":
      return Array.isArray(valor) ? quantos(valor.length, "tarefa", "tarefas") : "—";
    case "votacao":
      return quantos(ids.length, "voto", "votos");
    default:
      return numerico(campo, valor) ?? (comoTexto(valor) || "—");
  }
}
