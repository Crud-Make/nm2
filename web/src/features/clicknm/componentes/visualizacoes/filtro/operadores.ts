import type { Campo } from "../../../api/campos";
import type { CondicaoFiltro, DonoVisualizacao } from "../../../api/visualizacoes";

export type CampoDoFiltro = CondicaoFiltro["campo"];
export type Operador = CondicaoFiltro["operador"];

export const ROTULO_DO_OPERADOR: Record<Operador, string> = {
  e: "é",
  nao_e: "não é",
  contem: "contém",
  nao_contem: "não contém",
  vazio: "está vazio",
  nao_vazio: "não está vazio",
  antes: "antes de",
  depois: "depois de",
  entre: "entre",
  hoje: "é hoje",
  atrasada: "está atrasada",
  esta_semana: "é nesta semana",
  maior: "maior que",
  menor: "menor que",
};

export const ROTULO_DO_CAMPO: Record<Exclude<CampoDoFiltro, "campo">, string> = {
  status: "Status",
  grupo: "Grupo do status",
  responsavel: "Responsável",
  prioridade: "Prioridade",
  tag: "Tag",
  prazo: "Prazo",
  inicio: "Início",
  tipo: "Tipo",
  tipoId: "Tipo do escritório",
  criadaPor: "Criada por",
  tarefaPai: "Subtarefa",
  lista: "Lista",
};

const IGUAL: readonly Operador[] = ["e", "nao_e"];
const IGUAL_OU_VAZIO: readonly Operador[] = ["e", "nao_e", "vazio", "nao_vazio"];
const SO_VAZIO: readonly Operador[] = ["vazio", "nao_vazio"];
const TEXTO: readonly Operador[] = ["contem", "nao_contem", "vazio", "nao_vazio"];
const NUMERO: readonly Operador[] = ["e", "nao_e", "maior", "menor", "entre", "vazio", "nao_vazio"];
const DATA: readonly Operador[] = [
  "antes",
  "depois",
  "entre",
  "hoje",
  "atrasada",
  "esta_semana",
  "vazio",
  "nao_vazio",
];

// a mesma tabela da validação do back (clicknm_visualizacao_filtro.go); tarefa pai e relação só
// vazio/não vazio porque a tela não tem onde escolher a tarefa
const FIXOS: Record<Exclude<CampoDoFiltro, "campo">, readonly Operador[]> = {
  status: IGUAL,
  grupo: IGUAL,
  prioridade: IGUAL,
  tipo: IGUAL,
  criadaPor: IGUAL,
  lista: IGUAL,
  responsavel: IGUAL_OU_VAZIO,
  tag: IGUAL_OU_VAZIO,
  tipoId: IGUAL_OU_VAZIO,
  tarefaPai: SO_VAZIO,
  prazo: DATA,
  inicio: DATA.filter((o) => o !== "atrasada"),
};

const POR_TIPO: Record<Campo["tipo"], readonly Operador[]> = {
  texto: TEXTO,
  texto_longo: TEXTO,
  email: TEXTO,
  telefone: TEXTO,
  url: TEXTO,
  numero: NUMERO,
  moeda: NUMERO,
  avaliacao: NUMERO,
  progresso: NUMERO,
  data: DATA,
  lista_suspensa: IGUAL_OU_VAZIO,
  etiquetas: IGUAL_OU_VAZIO,
  pessoas: IGUAL_OU_VAZIO,
  relacao: SO_VAZIO,
  caixa: ["e"],
  arquivos: SO_VAZIO,
  local: SO_VAZIO,
  formula: [],
  votacao: [],
};

export function operadoresDoCampo(campo: Campo): readonly Operador[] {
  if (campo.tipo === "progresso" && (campo.config.modo ?? "manual") !== "manual") return [];
  return POR_TIPO[campo.tipo];
}

export function operadoresDe(c: Pick<CondicaoFiltro, "campo">, campo?: Campo) {
  if (c.campo !== "campo") return FIXOS[c.campo];
  return campo === undefined ? [] : operadoresDoCampo(campo);
}

// "lista" só vale fora da lista
const CAMPOS_FIXOS: readonly Exclude<CampoDoFiltro, "campo">[] = [
  "status",
  "grupo",
  "responsavel",
  "prioridade",
  "tag",
  "prazo",
  "inicio",
  "tipo",
  "tipoId",
  "criadaPor",
  "tarefaPai",
  "lista",
];

export function camposDoFiltro(dono: DonoVisualizacao) {
  return CAMPOS_FIXOS.filter((c) => c !== "lista" || dono.tipo !== "lista");
}

export type Quantos = 0 | 1 | 2 | "varios";

export function quantosValores(op: Operador): Quantos {
  if (["vazio", "nao_vazio", "hoje", "atrasada", "esta_semana"].includes(op)) return 0;
  if (op === "entre") return 2;
  return op === "e" || op === "nao_e" ? "varios" : 1;
}

// trocar o operador guarda só os valores que ainda cabem
export function trocarOperador(c: CondicaoFiltro, op: Operador): CondicaoFiltro {
  const quantos = quantosValores(op);
  const valores = c.valores ?? [];
  if (quantos === 0) return { ...c, operador: op, valores: [] };
  return {
    ...c,
    operador: op,
    valores: quantos === "varios" ? valores : valores.slice(0, quantos),
  };
}

// condição pela metade (sem valor onde precisa) não vai para a consulta: o back devolveria 422
export function condicaoCompleta(c: CondicaoFiltro) {
  const quantos = quantosValores(c.operador);
  const n = (c.valores ?? []).filter((v) => v !== "" && v !== null).length;
  if (quantos === 0) return true;
  if (quantos === "varios") return n >= 1;
  return n === quantos;
}
