import type { Tarefa } from "../api/abas";
import type { AudienciaDaPasta } from "../api/agenda";
import type { Anexo } from "../api/anexos";
import type { BaremaDaPasta } from "../api/barema";

export const primeiraLinha = (texto: string) => texto.split("\n")[0] ?? texto;
const aberta = (t: Tarefa) => t.status !== "concluida";

// mesma regra do NM ONE (ClientePastaPage.tsx:154-158): documentação antes, depois a tarefa
export function proximaProvidencia(barema: BaremaDaPasta, tarefas: Tarefa[]) {
  const pendentes = barema.total - barema.recebidos;
  if (barema.total === 0) return "Atribuir o barema de documentos";
  if (pendentes > 0)
    return `Completar documentação — ${pendentes} pendência(s)`;
  const tarefa = tarefas.find(aberta);
  return tarefa
    ? primeiraLinha(tarefa.descricao)
    : "Nenhuma pendência no momento";
}

export function faltando(barema: BaremaDaPasta) {
  const rotulos = barema.itens
    .filter((i) => i.status === "pendente")
    .map((i) => i.rotulo);
  return rotulos.slice(0, 3).join(", ") + (rotulos.length > 3 ? "…" : "");
}

export interface Evento {
  id: string;
  data: string;
  texto: string;
}

// os 8 mais novos de anexos, tarefas e documentos conferidos (ClientePastaPage.tsx:146-152)
export function historico(
  anexos: Anexo[],
  tarefas: Tarefa[],
  barema: BaremaDaPasta,
): Evento[] {
  return [
    ...anexos.map((a) => ({
      id: `a-${a.id}`,
      data: a.criadoEm,
      texto: `Documento anexado: ${a.nome}`,
    })),
    ...tarefas.map((t) => ({
      id: `t-${t.id}`,
      data: t.criadaEm,
      texto: `Tarefa criada: ${primeiraLinha(t.descricao)}`,
    })),
    ...barema.itens
      .filter((i) => i.status === "recebido")
      .map((i) => ({
        id: `b-${i.id}`,
        data: i.atualizadoEm,
        texto: `Documento conferido: ${i.rotulo}`,
      })),
  ]
    .sort((a, b) => b.data.localeCompare(a.data))
    .slice(0, 8);
}

export interface Compromisso {
  id: string;
  data: string;
  texto: string;
  urgente: boolean;
}

// audiências futuras e tarefas em aberto com prazo, o mais próximo primeiro (ClientePastaPage.tsx:280-298)
export function compromissos(
  tarefas: Tarefa[],
  audiencias: AudienciaDaPasta[],
): Compromisso[] {
  return [
    ...audiencias.map((a) => ({
      id: `a-${a.id}`,
      data: a.dataHora,
      texto: `Audiência${a.numeroProcesso ? ` — ${a.numeroProcesso}` : ""}`,
      urgente: false,
    })),
    ...tarefas
      .filter(
        (t): t is Tarefa & { prazo: string } =>
          aberta(t) && t.prazo !== undefined,
      )
      .map((t) => ({
        id: `t-${t.id}`,
        data: t.prazo,
        texto: primeiraLinha(t.descricao),
        urgente: t.fatal,
      })),
  ]
    .sort((a, b) => a.data.localeCompare(b.data))
    .slice(0, 5);
}
