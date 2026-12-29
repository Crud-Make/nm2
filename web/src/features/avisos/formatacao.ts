import type { Aviso } from "./api/avisos";

export const nomeDoTipo: Record<Aviso["tipo"], string> = {
  conversa_aguardando: "Conversa aguardando",
  mensagem_presa: "Mensagem presa",
  conexao_caiu: "Conexão caiu",
  agenda_desconectada: "Agenda desconectada",
  template_reprovado: "Template reprovado",
  agente_falhou: "Atendimento automático falhou",
  agente_limite: "Limite do atendimento automático",
  webhook_pausado: "Aviso a outro sistema pausado",
  minuta_falhou: "Minuta não gerada",
  minuta_pronta: "Minuta pronta",
  roteiro_pronto: "Roteiro pronto para aprovar",
  automacao_falhando: "Automação falhando",
  ocr_indisponivel: "Leitor de PDF fora do ar",
  conhecimento_sem_chave: "Base de conhecimento sem chave",
  prazo_vencendo: "Prazo vencendo",
  processo_parado: "Processo parado",
  movimentacao_a_conferir: "Movimentação a conferir",
  falar_com_cliente: "Fale com o cliente",
  ligar_processo: "Ligar processo ao cliente",
  aviso_sem_template: "Aviso ao cliente sem template",
  consulta_equipe: "Consulta à equipe",
  proposta_do_agente: "Proposta do agente",
  tarefa_fatal: "Tarefa com prazo fatal",
  tarefa_urgente_parada: "Tarefa urgente parada",
  importacao_falhou: "Importação do ClickUp parou",
  sprint_fechou: "Sprint fechou com tarefas abertas",
  tarefa_mencao: "Menção num comentário",
  tarefa_comentario_atribuido: "Comentário atribuído",
  painel_mencao: "Menção no painel",
  aviso_caco: "Avisos do Caco",
  conhecimento_vencido: "Conhecimento vencido",
};

export const nomeDaGravidade: Record<Aviso["gravidade"], string> = {
  critico: "Crítico",
  atencao: "Atenção",
  informacao: "Informação",
};

// acima de 99 o sino mostra "99+"; zero, nada
export function numeroDoSino(abertos: number | undefined): string | undefined {
  if (abertos === undefined || abertos <= 0) return undefined;
  return abertos > 99 ? "99+" : String(abertos);
}

const MINUTO = 60_000;

export function haQuanto(iso: string, agora = Date.now()): string {
  const minutos = Math.max(0, Math.floor((agora - new Date(iso).getTime()) / MINUTO));
  if (minutos < 1) return "agora";
  if (minutos < 60) return `há ${minutos} min`;
  const horas = Math.floor(minutos / 60);
  if (horas < 24) return `há ${horas} h`;
  const dias = Math.floor(horas / 24);
  return dias === 1 ? "há 1 dia" : `há ${dias} dias`;
}
