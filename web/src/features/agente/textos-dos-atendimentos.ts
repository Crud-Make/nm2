import type { FiltroDeResultado, Resultado } from "./api/atendimentos";

// resultado do turno (spec 024, cenários 2-4) na língua do escritório
export const RESULTADOS: Record<Resultado, string> = {
  respondeu: "Respondeu",
  passou: "Passou ao advogado",
  filtrado: "Filtrado",
  falhou: "Falhou",
  em_andamento: "Em andamento",
};

export const FILTROS_DE_RESULTADO: FiltroDeResultado[] = [
  "respondeu",
  "passou",
  "filtrado",
  "falhou",
];

// códigos do veto (api/internal/agente/vetos.go, spec 018 cenário 19): o nome curto vai na aba
// Atendimentos, a frase inteira no painel Testar
const VETOS: Record<string, { nome: string; frase: string }> = {
  atendimento: {
    nome: "fora do automático",
    frase: "A conversa não estava mais no atendimento automático.",
  },
  janela: { nome: "janela fechada", frase: "A janela de 24 horas do WhatsApp estava fechada." },
  promessa_juridica: {
    nome: "prometia resultado",
    frase: "Prometia resultado, prazo de processo ou honorário fora da tabela.",
  },
  termo_interno: {
    nome: "usou termo interno",
    frase: "Usava termo interno do sistema com o cliente.",
  },
  repeticao: { nome: "repetiu", frase: "Repetia uma mensagem já enviada na conversa." },
  nega_automatico: {
    nome: "negou ser automático",
    frase: "Dizia ser uma pessoa quando o cliente perguntou.",
  },
  promessa_de_retorno: {
    nome: "prometeu retorno sem agendar",
    frase: "Prometia voltar a falar com o cliente sem agendar o retorno.",
  },
};
export const nomeDoVeto = (codigo: string) => VETOS[codigo]?.nome ?? codigo;
export const fraseDoVeto = (codigo: string) => VETOS[codigo]?.frase ?? codigo;

// ferramentas do atendimento: todas as de ferramentasConhecidas (api/internal/agente/ferramentas.go:145)
const FERRAMENTAS: Record<string, string> = {
  responder_cliente: "Responder o cliente",
  passar_ao_humano: "Passar ao advogado",
  ler_horarios_livres: "Ler horários livres",
  marcar_reuniao: "Marcar reunião",
  consultar_conhecimento: "Consultar o material do escritório",
  buscar_legislacao: "Consultou a legislação",
  listar_respostas_rapidas: "Consultou as respostas rápidas",
  confirmar_cpf: "Conferiu o CPF",
  consultar_processos: "Consultou o processo",
  consultar_parcelas: "Consultou as parcelas",
  agendar_retorno: "Agendou o retorno",
  remarcar_retorno: "Remarcou o retorno",
  cancelar_retorno: "Cancelou o retorno",
  consultar_equipe: "Consultou a equipe",
  atualizar_consulta: "Atualizou a consulta",
  fechar_consulta: "Fechou a consulta",
  trocar_de_agente: "Passou a outro agente",
  consultar_proxima_audiencia: "Consultou a próxima audiência",
  marcar_item_preparo_audiencia: "Marcou item do preparo da audiência",
  gerar_link_agendamento: "Gerou o link de agendamento",
  cadastrar_candidato: "Cadastrou o candidato",
  agendar_entrevista: "Agendou a entrevista",
  convidar_para_entrevista: "Convidou para a entrevista",
};
export const nomeDaFerramenta = (nome: string) => FERRAMENTAS[nome] ?? nome;

const percentual = new Intl.NumberFormat("pt-BR", { style: "percent", maximumFractionDigits: 0 });
export const formatarParte = (parte: number, total: number) =>
  percentual.format(total === 0 ? 0 : parte / total);

// mensagem sem texto (áudio, imagem) aparece pelo tipo; os tipos são os da caixa (contrato, Mensagem.tipo)
const TIPOS: Record<string, string> = {
  audio: "Áudio",
  imagem: "Imagem",
  video: "Vídeo",
  documento: "Documento",
  figurinha: "Figurinha",
  localizacao: "Localização",
  story_resposta: "Resposta a um story",
  story_mencao: "Menção num story",
  apagada: "Mensagem apagada",
};
export const rotuloDoTipo = (tipo: string) => TIPOS[tipo] ?? "Mensagem que a tela não mostra";
