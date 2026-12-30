import type { Historico } from "../../api/atividade";
import type { CampoEmVigor } from "../../api/campos-valores";
import { dataHora, soData } from "./formato";
import { acaoDoCampo, PREFIXO_CAMPO } from "./historico-campo";

// o histórico grava ids (o nome muda, o histórico não); a tela resolve com o que já tem
export interface Nomes {
  pessoa: (id: string) => string | undefined;
  status: (id: string) => string | undefined;
  lista: (id: string) => string | undefined;
  tipo: (id: string) => string | undefined;
  tag: (id: string) => string | undefined;
  campo: (id: string) => CampoEmVigor | undefined;
}

const ROTULO: Record<string, string> = {
  descricao: "o nome",
  descricaoRica: "a descrição",
  statusId: "o status",
  status: "o andamento",
  listaId: "a lista",
  tarefaPaiId: "a tarefa de cima",
  tipoId: "o tipo",
  tipo: "o tipo",
  prioridade: "a prioridade",
  prazo: "o prazo",
  inicio: "a data de início",
  prazoComHora: "a hora do prazo",
  arquivadaEm: "o arquivamento",
  responsaveis: "os responsáveis",
  observadores: "os observadores",
  tags: "as tags",
  estimativaMin: "a estimativa",
  duracaoMin: "a duração",
  pontos: "os pontos",
  recorrencia: "a recorrência",
  precisaAjuda: "o pedido de ajuda",
  contatoId: "o cliente",
  linkReuniao: "o link da reunião",
};

const PALAVRA: Record<string, string> = {
  normal: "Normal",
  importante: "Importante",
  urgente: "Urgente",
  pendente: "Pendente",
  em_andamento: "Em andamento",
  concluida: "Concluída",
  tarefa: "Tarefa",
  ligacao: "Ligação",
  reuniao: "Reunião",
  compromisso: "Compromisso",
  audiencia: "Audiência",
  marco: "Marco",
  resposta_formulario: "Resposta de formulário",
};

// campos que guardam id: quem resolve o nome de cada um
const RESOLVE: Record<string, Exclude<keyof Nomes, "campo">> = {
  statusId: "status",
  listaId: "lista",
  tipoId: "tipo",
  responsaveis: "pessoa",
  observadores: "pessoa",
  tags: "tag",
};

const ISO = /^\d{4}-\d{2}-\d{2}(T|$)/;
const SEM_VALOR = new Set(["descricaoRica", "recorrencia", "tarefaPaiId", "contatoId"]);
const ID = /^[0-9a-f-]{36}$/;

// a passagem do ClickUp traz o nome do status que a lista não tem mais, não o id (spec 102, cenário 14)
const semNome = (campo: string, v: string) =>
  campo === "statusId" && !ID.test(v) ? v : "(removido)";

function texto(campo: string, v: unknown, nomes: Nomes): string {
  if (v === undefined || v === null) return "vazio";
  if (Array.isArray(v))
    return v.length === 0 ? "ninguém" : v.map((i) => texto(campo, i, nomes)).join(", ");
  if (typeof v === "boolean") return v ? "sim" : "não";
  if (typeof v === "number") return campo.endsWith("Min") ? `${v} min` : String(v);
  if (typeof v === "object" && "semAcesso" in v) return "(sem acesso)";
  if (typeof v !== "string") return "—";
  const quem = RESOLVE[campo];
  if (quem !== undefined) return nomes[quem](v) ?? semNome(campo, v);
  if (ISO.test(v)) return v.includes("T") ? dataHora(v) : soData(v);
  return PALAVRA[v] ?? v;
}

function nomeDaOutra(v: unknown): string {
  if (typeof v === "object" && v !== null && "descricao" in v && typeof v.descricao === "string") {
    return `"${v.descricao}"`;
  }
  return "outra tarefa";
}

// dependência e relação: o back grava {id, descricao} da outra tarefa; a de espaço privado que a pessoa não vê vem
// {semAcesso: true}, sem nome, e vira "outra tarefa"
function ligacao(campo: string, h: Historico): string | undefined {
  const ligou = h.depois !== undefined && h.depois !== null;
  const outra = nomeDaOutra(ligou ? h.depois : h.antes);
  if (campo === "esperaPor")
    return ligou ? `marcou que esta tarefa espera por ${outra}` : `tirou a espera por ${outra}`;
  if (campo === "bloqueia")
    return ligou ? `marcou que esta tarefa bloqueia ${outra}` : `tirou o bloqueio de ${outra}`;
  if (campo === "relacionadas")
    return ligou ? `relacionou esta tarefa a ${outra}` : `desfez a relação com ${outra}`;
  return undefined;
}

const vazio = (v: unknown) => v === undefined || v === null || (Array.isArray(v) && v.length === 0);

function acao(h: Historico, nomes: Nomes): string {
  if (h.campo.startsWith(PREFIXO_CAMPO)) {
    return acaoDoCampo(h, nomes.campo(h.campo.slice(PREFIXO_CAMPO.length)), nomes.pessoa);
  }
  const daLigacao = ligacao(h.campo, h);
  if (daLigacao !== undefined) return daLigacao;
  const rotulo = ROTULO[h.campo] ?? `o campo ${h.campo}`;
  if (SEM_VALOR.has(h.campo)) return `mudou ${rotulo}`;
  if (vazio(h.antes)) return `definiu ${rotulo} como ${texto(h.campo, h.depois, nomes)}`;
  if (vazio(h.depois)) return `tirou ${rotulo} (era ${texto(h.campo, h.antes, nomes)})`;
  return `mudou ${rotulo} de ${texto(h.campo, h.antes, nomes)} para ${texto(h.campo, h.depois, nomes)}`;
}

const POR_FONTE: Record<Historico["fonte"], string> = {
  pessoa: "Alguém da equipe",
  agente: "O atendimento automático",
  automacao: "Uma automação",
  sistema: "O sistema",
};

// "Ana mudou o status de A fazer para Em andamento"
export function fraseDoHistorico(h: Historico, nomes: Nomes): string {
  const quem = h.autor?.nome ?? POR_FONTE[h.fonte];
  return `${quem} ${acao(h, nomes)}`;
}
